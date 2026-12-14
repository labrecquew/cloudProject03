package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestJ3LiveModelWithFixtureNews(t *testing.T) {
	if os.Getenv("PROJECT3_LIVE_MODEL_TEST") != "1" {
		t.Skip("set PROJECT3_LIVE_MODEL_TEST=1 with llama.cpp running")
	}
	const question = "What are your two favorite robotics stories from the last two days?"
	planner, err := newModelPlanner(os.Getenv("MODEL_URL"), os.Getenv("MODEL_ID"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("model: %s", planner.model)
	planCases := []struct {
		prompt, topic, intent string
		days, limit           int
	}{
		{"Give me two robotics articles from the last two days.", "robotics", "search", 2, 2},
		{"What are three favorite space exploration stories from today?", "space exploration", "favorites", 1, 3},
		{"Offshore wind", "offshore wind", "search", 1, 5},
		{"Agriculture", "agriculture", "search", 1, 5},
		{"Renewable energy", "renewable energy", "search", 1, 5},
	}
	for _, test := range planCases {
		t.Run(test.prompt, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			plan, err := planner.interpret(ctx, test.prompt, cacheTestNow)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("topic=%q days=%d limit=%d intent=%s", plan.Query, plan.Days, plan.Limit, plan.Intent)
			if !strings.EqualFold(plan.Query, test.topic) || plan.Days != test.days || plan.Limit != test.limit || plan.Intent != test.intent {
				t.Fatalf("unexpected plan: %+v", plan)
			}
		})
	}

	fixtureArticles := []Article{
		{Title: "Robotics lab tests assistive robotic arms", URL: fixtureArticleURL("arms"), PublishedAt: cacheTestNow.Add(-time.Hour)},
		{Title: "Researchers release a robot navigation benchmark", URL: fixtureArticleURL("navigation"), PublishedAt: cacheTestNow.Add(-2 * time.Hour)},
		{Title: "Regional business event announces its schedule", URL: fixtureArticleURL("event"), PublishedAt: cacheTestNow.Add(-3 * time.Hour)},
	}
	known := make(map[string]bool, len(fixtureArticles))
	for _, article := range fixtureArticles {
		known[article.URL] = true
	}
	news := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "robotics" {
			t.Errorf("unexpected fixture query: %s", r.URL)
		}
		_ = json.NewEncoder(w).Encode(newsResponse{Status: "ok", TotalResults: len(fixtureArticles), Articles: fixtureArticles})
	}))
	defer news.Close()
	service := questionService{
		model: planner,
		news: &SearchService{Cache: testCache(t), Client: NewsClient{
			HTTP: news.Client(), Endpoint: news.URL, APIKey: "fixture",
		}},
		now: cacheTestNow,
	}
	for _, wantSource := range []string{"API", "Database"} {
		plan, result, err := service.search(context.Background(), question)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Intent != "favorites" || result.Source != wantSource || len(result.Articles) != 2 {
			t.Fatalf("invalid favorites response: plan=%+v result=%+v", plan, result)
		}
		first, second := result.Articles[0].URL, result.Articles[1].URL
		if !known[first] || !known[second] || first == second {
			t.Fatalf("expected two distinct fixture articles, got %q and %q", first, second)
		}
		wantCalls := 1
		if wantSource == "Database" {
			wantCalls = 0
		}
		if result.APICalls != wantCalls {
			t.Fatalf("expected %d upstream requests, got %d", wantCalls, result.APICalls)
		}
		t.Logf("news fixture source=%s API calls=%d articles=%s,%s", result.Source, result.APICalls, first, second)
	}
}
