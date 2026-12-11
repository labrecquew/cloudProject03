package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fixtureNews(t *testing.T, now time.Time) (NewsClient, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v2/everything" || r.Header.Get("X-Api-Key") != "fixture" || r.URL.Query().Get("q") != "robotics" {
			t.Error("unexpected NewsAPI request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		values := r.URL.Query()
		size, _ := strconv.Atoi(values.Get("pageSize"))
		from, err := time.Parse(time.RFC3339, values.Get("from"))
		if err != nil || size < 1 {
			t.Error("invalid fixture window or page size")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		articles := make([]Article, 0, size)
		for id := 1; id <= size; id++ {
			published := now.Add(-time.Duration(id) * time.Minute)
			if id > 5 {
				published = now.Add(-24*time.Hour - time.Duration(id)*time.Minute)
			}
			if published.Before(from) {
				continue
			}
			article := Article{
				Title:       fmt.Sprintf("Robotics advances in laboratory %d", id),
				Description: "Researchers presented a new robotic sensor.",
				URL:         fmt.Sprintf("https://example.test/robotics/%d", id),
				PublishedAt: published,
			}
			article.Source.Name = "Fixture News"
			articles = append(articles, article)
		}
		json.NewEncoder(w).Encode(newsResponse{Status: "ok", TotalResults: len(articles), Articles: articles})
	}))
	t.Cleanup(server.Close)
	return NewsClient{HTTP: server.Client(), Endpoint: server.URL + "/v2/everything", APIKey: "fixture"}, &calls
}

func TestQuestionSearchAndFavorites(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	news, calls := fixtureNews(t, now)
	var modelCalls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelCalls.Add(1)
		var body struct {
			Messages []modelMessage
			Tools    json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) != 2 || len(body.Tools) != 0 {
			t.Error("model got malformed input or tools")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		instructions, input := body.Messages[0].Content, body.Messages[1].Content
		var answer string
		switch instructions {
		case planPrompt:
			days, count := 1, 2
			if strings.Contains(input, "last two days") {
				days = 2
			}
			if strings.Contains(input, "seven") {
				count = 7
			}
			answer = fmt.Sprintf(`{"status":"ok","topic":"robotics","days":%d,"limit":%d,"intent":"search"}`, days, count)
		case favoritePrompt:
			if strings.Contains(input, "https://") || !strings.Contains(input, `"count":2`) ||
				!strings.Contains(input, `"id":5`) || strings.Contains(input, `"id":6`) {
				t.Errorf("unexpected favorites candidate set: %s", input)
			}
			answer = `{"ids":[4,1]}`
		default:
			t.Error("unexpected model instructions")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": modelMessage{"assistant", answer}, "finish_reason": "stop",
		}}})
	}))
	defer mock.Close()
	model, err := newLocalModel(mock.URL)
	if err != nil {
		t.Fatal(err)
	}
	service := questionService{model, &SearchService{Cache: testCache(t), Client: news}, now}
	const search = "Give me two robotics articles from today"
	const favorites = "Give me two favorite robotics articles from today"
	const expanded = "Give me two favorite robotics articles from the last two days"
	const larger = "Give me seven robotics articles from the last two days"
	for _, step := range []struct {
		prompt  string
		source  string
		api     int
		count   int
		firstID int
	}{
		{search, "API", 1, 2, 1},
		{search, "Database", 0, 2, 1},
		{favorites, "API", 1, 2, 4},
		{favorites, "Database", 0, 2, 4},
		{expanded, "API", 1, 2, 4},
		{expanded, "Database", 0, 2, 4},
		{larger, "API", 1, 7, 1},
		{larger, "Database", 0, 7, 1},
	} {
		req, result, err := service.search(context.Background(), step.prompt)
		if err != nil || result.Source != step.source || result.APICalls != step.api || len(result.Articles) != step.count {
			t.Fatalf("%s: req=%+v source=%s calls=%d results=%d err=%v", step.prompt, req, result.Source, result.APICalls, len(result.Articles), err)
		}
		if result.Articles[0].URL != fmt.Sprintf("https://example.test/robotics/%d", step.firstID) {
			t.Fatalf("result lost its original article link: %+v", result.Articles[0])
		}
		if step.firstID == 4 && (result.Selection != "Model-ranked by relevance" || result.Articles[1].URL != "https://example.test/robotics/1") {
			t.Fatalf("favorites lost the model's ordering or article links: %+v", result)
		}
		t.Logf("input=%q source=%s news_calls=%d returned=%d first=%s", step.prompt, result.Source, result.APICalls, len(result.Articles), result.Articles[0].URL)
	}
	if calls.Load() != 4 || modelCalls.Load() != 12 {
		t.Fatalf("expected four NewsAPI and 12 model calls, got %d and %d", calls.Load(), modelCalls.Load())
	}
	t.Logf("total fixture NewsAPI calls=%d model calls=%d", calls.Load(), modelCalls.Load())
}

func TestRejectInvalidFavoriteIDs(t *testing.T) {
	articles := []Article{{URL: "https://example.test/1"}, {URL: "https://example.test/2"}}
	for _, raw := range []string{
		`{"ids":[1,1]}`, `{"ids":[3]}`, `{"ids":[0]}`, `{"ids":[]}`, `{"ids":null}`,
		`{"ids":[1,2,2]}`, `{"ids":[1],"url":"https://example.test/fabricated"}`, `{"ids":[1]}{}`,
	} {
		if _, err := decodeFavorites(raw, articles, 2); err == nil {
			t.Errorf("accepted invalid favorites response: %s", raw)
		}
	}
}

func TestOfflineModelFavorites(t *testing.T) {
	if os.Getenv("PROJECT3_LIVE_MODEL_TEST") != "1" {
		t.Skip("set PROJECT3_LIVE_MODEL_TEST=1 with the local model running")
	}
	model, err := newLocalModel(os.Getenv("MODEL_URL"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	news, calls := fixtureNews(t, now)
	service := questionService{model, &SearchService{Cache: testCache(t), Client: news}, now}
	const prompt = "Give me two favorite robotics articles from today"
	for _, source := range []string{"API", "Database"} {
		req, result, err := service.search(context.Background(), prompt)
		if err != nil || req.Query != "robotics" || req.Limit != 2 || req.Days != 1 ||
			result.Source != source || len(result.Articles) != 2 || result.Selection != "Model-ranked by relevance" {
			t.Fatalf("expected two favorites from %s: %+v %+v %v", source, req, result, err)
		}
		t.Logf("Qwen: input=%q source=%s news_calls=%d selected=%s, %s", prompt, result.Source, result.APICalls, result.Articles[0].URL, result.Articles[1].URL)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected one fixture NewsAPI call, got %d", calls.Load())
	}
}
