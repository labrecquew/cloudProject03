package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const concurrencyWorkload = 6
const topicQuestionPrefix = "Find space news about "

type concurrencyFixture struct {
	service questionService
	active  atomic.Int32
	peak    atomic.Int32
	model   atomic.Int32
	news    atomic.Int32
}

func newConcurrencyFixture(t *testing.T, delay time.Duration, gate func(*http.Request, string) int) *concurrencyFixture {
	t.Helper()
	f := new(concurrencyFixture)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Messages []modelMessage }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 2 {
			http.Error(w, "test fixture expects two messages", http.StatusBadRequest)
			return
		}
		topic := strings.TrimPrefix(input.Messages[1].Content, topicQuestionPrefix)
		f.model.Add(1)
		active := f.active.Add(1)
		defer f.active.Add(-1)
		for peak := f.peak.Load(); active > peak && !f.peak.CompareAndSwap(peak, active); peak = f.peak.Load() {
		}
		if gate != nil {
			if status := gate(r, topic); status != http.StatusOK {
				http.Error(w, "fixture model error", status)
				return
			}
		}
		time.Sleep(delay)
		plan, _ := json.Marshal(map[string]any{"status": "ok", "topic": topic, "days": 2, "limit": 1, "intent": "search"})
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"finish_reason": "stop", "message": modelMessage{Role: "assistant", Content: string(plan)}},
		}}); err != nil && r.Context().Err() == nil {
			t.Errorf("write model response: %v", err)
		}
	}))
	t.Cleanup(model.Close)

	news := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.news.Add(1)
		time.Sleep(delay)
		topic := r.URL.Query().Get("q")
		article := Article{Title: "Report about " + topic, URL: fixtureArticleURL(topic), PublishedAt: cacheTestNow.Add(-time.Hour)}
		if err := json.NewEncoder(w).Encode(newsResponse{Status: "ok", TotalResults: 1, Articles: []Article{article}}); err != nil && r.Context().Err() == nil {
			t.Errorf("write news response: %v", err)
		}
	}))
	t.Cleanup(news.Close)
	planner, err := newModelPlanner(model.URL, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	f.service = questionService{
		model: planner,
		news: &SearchService{Cache: testCache(t), Client: NewsClient{
			HTTP: news.Client(), Endpoint: news.URL + "/v2/everything", APIKey: "fixture",
		}},
		now: cacheTestNow,
	}
	return f
}

func fixtureArticleURL(topic string) string {
	return "https://example.invalid/news/" + topic
}

func concurrencyInputs() []BatchRequest {
	requests := make([]BatchRequest, concurrencyWorkload)
	for i := range requests {
		requests[i] = BatchRequest{
			ID: fmt.Sprintf("id-%d", i), User: fmt.Sprintf("reader-%d", i), Prompt: fmt.Sprintf("%stopic-%d", topicQuestionPrefix, i),
		}
	}
	return requests
}

func checkConcurrentOutput(t *testing.T, output string, failed map[string]string) {
	t.Helper()
	if count := strings.Count(output, "\nRequest: "); count != concurrencyWorkload {
		t.Fatalf("expected %d request blocks, got %d\n%s", concurrencyWorkload, count, output)
	}
	for _, req := range concurrencyInputs() {
		header := "Request: " + req.ID + " | User: " + req.User + "\n"
		if strings.Count(output, header) != 1 {
			t.Fatalf("expected exactly one response for %s", req.ID)
		}
		_, block, _ := strings.Cut(output, header)
		block, _, _ = strings.Cut(block, "\nRequest: ")
		url := fixtureArticleURL(strings.TrimPrefix(req.Prompt, topicQuestionPrefix))
		if reason, ok := failed[req.ID]; ok {
			if !strings.Contains(block, "Request error:") || !strings.Contains(block, reason) || strings.Contains(block, "https://example.invalid/") {
				t.Fatalf("unexpected failed response for %s: %s", req.ID, block)
			}
		} else if !strings.Contains(block, url+"\n") || strings.Count(block, "https://example.invalid/") != 1 || strings.Contains(block, "Request error:") {
			t.Fatalf("incorrect result for %s: %s", req.ID, block)
		}
	}
}

func TestJ3ConcurrentModelRequests(t *testing.T) {
	for _, workers := range []int{1, 4} {
		t.Run(fmt.Sprintf("workers_%d", workers), func(t *testing.T) {
			arrived := make(chan string, concurrencyWorkload)
			release := make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			f := newConcurrencyFixture(t, 0, func(r *http.Request, topic string) int {
				arrived <- topic
				select {
				case <-release:
					return http.StatusOK
				case <-r.Context().Done():
					return http.StatusRequestTimeout
				}
			})
			defer unblock()
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			var out bytes.Buffer
			done := make(chan error, 1)
			go func() { done <- processBatch(ctx, concurrencyInputs(), workers, f.service.search, &out) }()
			topics := make(map[string]bool)
			for i := 0; i < workers; i++ {
				select {
				case topic := <-arrived:
					topics[topic] = true
				case <-ctx.Done():
					unblock()
					<-done
					t.Fatalf("%d model requests did not reach the barrier together", workers)
				}
			}
			unblock()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			checkConcurrentOutput(t, out.String(), nil)
			if len(topics) != workers || f.peak.Load() != int32(workers) || f.model.Load() != concurrencyWorkload {
				t.Fatalf("overlap mismatch: topics=%v peak=%d model=%d", topics, f.peak.Load(), f.model.Load())
			}
			t.Logf("workers=%d peak-model=%d model=%d news=%d", workers, f.peak.Load(), f.model.Load(), f.news.Load())
		})
	}
}

func TestJ3RequestFailureIsolation(t *testing.T) {
	f := newConcurrencyFixture(t, 0, func(r *http.Request, topic string) int {
		switch topic {
		case "topic-4":
			return http.StatusTooManyRequests
		case "topic-5":
			<-r.Context().Done()
			return http.StatusRequestTimeout
		default:
			return http.StatusOK
		}
	})
	f.service.model.client.Timeout = time.Second
	var out bytes.Buffer
	if err := processBatch(context.Background(), concurrencyInputs(), 4, f.service.search, &out); err == nil {
		t.Fatal("expected two per-request failures")
	}
	checkConcurrentOutput(t, out.String(), map[string]string{"id-4": "HTTP 429", "id-5": "deadline exceeded"})
	if f.model.Load() != 6 || f.news.Load() != 4 || !strings.Contains(out.String(), "successful=4 failed=2 API calls=4") {
		t.Fatalf("unexpected failure isolation: %s", out.String())
	}
	t.Log("a model timeout and HTTP 429 left four successful requests")
}

func TestJ3WorkerMeasurements(t *testing.T) {
	const trials = 5
	const delay = 25 * time.Millisecond
	for _, workers := range []int{1, 2, 4} {
		var coldTimes, warmTimes []time.Duration
		for trial := 1; trial <= trials; trial++ {
			f := newConcurrencyFixture(t, delay, nil)
			for _, warm := range []bool{false, true} {
				f.model.Store(0)
				f.news.Store(0)
				f.peak.Store(0)
				start := time.Now()
				var out bytes.Buffer
				if err := processBatch(context.Background(), concurrencyInputs(), workers, f.service.search, &out); err != nil {
					t.Fatal(err)
				}
				elapsed := time.Since(start)
				checkConcurrentOutput(t, out.String(), nil)
				expectedCalls := int32(concurrencyWorkload)
				state := "cold"
				if warm {
					expectedCalls = 0
					state = "warm"
					warmTimes = append(warmTimes, elapsed)
				} else {
					coldTimes = append(coldTimes, elapsed)
				}
				if f.news.Load() != expectedCalls || f.model.Load() != concurrencyWorkload || f.peak.Load() > int32(workers) {
					t.Fatal(out.String())
				}
				t.Logf("trial=%d workers=%d cache=%s elapsed=%s peak=%d model=%d news=%d", trial, workers, state, elapsed, f.peak.Load(), f.model.Load(), f.news.Load())
			}
		}
		slices.Sort(coldTimes)
		slices.Sort(warmTimes)
		cold, warm := coldTimes[trials/2], warmTimes[trials/2]
		t.Logf("workers=%d cold-median=%s cold-req/s=%.2f warm-median=%s warm-req/s=%.2f",
			workers, cold, concurrencyWorkload/cold.Seconds(), warm, concurrencyWorkload/warm.Seconds())
	}
}
