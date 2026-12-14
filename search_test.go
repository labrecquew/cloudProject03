package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestQuestionSearchCoversFavoritesAndCacheReuse(t *testing.T) {
	const firstURL = "https://example.com/robotics-one"
	const secondURL = "https://example.com/robotics-two"
	const thirdURL = "https://example.com/robotics-three"

	resetTime := cacheTestNow
	newsCalls := atomic.Int32{}
	news := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := newsCalls.Add(1)
		q := r.URL.Query()
		if r.URL.Path != "/v2/everything" || q.Get("q") != "robotics" || q.Get("sortBy") != "publishedAt" ||
			q.Get("page") != "1" || r.Header.Get("X-Api-Key") != "fixture-key" {
			t.Errorf("unexpected NewsAPI request: %s", r.URL)
		}
		wantPlan, _ := newSearchRequest("robotics", 2, 1, resetTime)
		if q.Get("from") != wantPlan.From.Format(time.RFC3339) || q.Get("to") != wantPlan.To.Format(time.RFC3339) {
			t.Errorf("unexpected NewsAPI window: %s", r.URL)
		}
		pageSize, err := strconv.Atoi(q.Get("pageSize"))
		if err != nil || (call == 1 && pageSize != 1) || (call == 2 && pageSize != 5) {
			t.Errorf("unexpected NewsAPI page size on call %d: %q", call, q.Get("pageSize"))
		}
		articles := []Article{
			{URL: firstURL, Title: "Robotics story one", PublishedAt: resetTime.Add(-time.Hour)},
			{URL: secondURL, Title: "Robotics story two", PublishedAt: resetTime.Add(-2 * time.Hour)},
			{URL: thirdURL, Title: "Robotics story three", PublishedAt: resetTime.Add(-3 * time.Hour)},
		}
		_ = json.NewEncoder(w).Encode(newsResponse{Status: "ok", TotalResults: len(articles), Articles: articles[:min(max(pageSize, 0), len(articles))]})
	}))
	defer news.Close()

	rankingCalls := atomic.Int32{}
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Messages []modelMessage }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 2 {
			http.Error(w, "invalid test request", http.StatusBadRequest)
			return
		}
		var answer string
		switch input.Messages[0].Content {
		case planInstructions:
			if strings.Contains(input.Messages[1].Content, "favorite") {
				answer = `{"status":"ok","topic":"robotics","days":2,"limit":2,"intent":"favorites"}`
			} else {
				answer = `{"status":"ok","topic":"robotics","days":2,"limit":1,"intent":"search"}`
			}
		case rankingInstructions:
			if rankingCalls.Add(1) == 3 {
				answer = `{"ids":[2,2]}`
			} else {
				answer = `{"ids":[2,1]}`
			}
			payload := input.Messages[1].Content
			if !strings.Contains(payload, "Robotics story three") || strings.Contains(payload, "https://") || strings.Contains(payload, "fixture-key") {
				t.Errorf("unexpected ranking candidates: %s", payload)
			}
		default:
			t.Error("unknown model instructions")
			http.Error(w, "unknown test request", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"finish_reason": "stop", "message": modelMessage{Role: "assistant", Content: answer}},
		}})
	}))
	defer model.Close()

	planner, err := newModelPlanner(model.URL, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	service := questionService{
		model: planner,
		news: &SearchService{Cache: testCache(t), Client: NewsClient{
			HTTP: news.Client(), Endpoint: news.URL + "/v2/everything", APIKey: "fixture-key",
		}},
		now: resetTime,
	}
	const ordinary = "Give me one robotics article from the last two days"
	const favorites = "What are your two favorite robotics stories from the last two days?"
	for _, test := range []struct {
		name, question, source string
		apiCalls               int
		want                   []string
	}{
		{"ordinary cold", ordinary, "API", 1, []string{firstURL}},
		{"favorites expands pool", favorites, "API", 1, []string{secondURL, firstURL}},
		{"favorites warm", favorites, "Database", 0, []string{secondURL, firstURL}},
		{"ordinary warm", ordinary, "Database", 0, []string{firstURL}},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan, result, err := service.search(context.Background(), test.question)
			if err != nil {
				t.Fatal(err)
			}
			var urls []string
			for _, article := range result.Articles {
				urls = append(urls, article.URL)
			}
			if plan.Limit != len(test.want) || result.Source != test.source || result.APICalls != test.apiCalls || !slices.Equal(urls, test.want) {
				t.Fatalf("plan=%+v result=%+v URLs=%v", plan, result, urls)
			}
		})
	}
	_, result, err := service.search(context.Background(), favorites)
	if err == nil || !strings.Contains(err.Error(), "repeated article ID") || len(result.Articles) != 0 || result.APICalls != 0 {
		t.Fatalf("invalid ranking should fail without articles or a NewsAPI call: result=%+v err=%v", result, err)
	}
	if newsCalls.Load() != 2 || rankingCalls.Load() != 3 {
		t.Fatalf("news calls=%d model ranking calls=%d", newsCalls.Load(), rankingCalls.Load())
	}
}
