package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const robotPlan = `{"status":"ok","topic":"robotics","days":2,"limit":2,"intent":"search"}`

func TestModelPlanAndNaturalLanguageCLI(t *testing.T) {
	question := "Give me two robotics articles from the last two days"
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]json.RawMessage
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" ||
			json.NewDecoder(r.Body).Decode(&request) != nil {
			t.Error("expected a local chat completion with a JSON body")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var messages []modelMessage
		if json.Unmarshal(request["messages"], &messages) != nil || len(messages) != 2 ||
			messages[1] != (modelMessage{"user", question}) || request["response_format"] == nil ||
			request["tools"] != nil || string(request["model"]) != `"`+modelName+`"` {
			t.Error("request did not preserve the question and schema or included tools")
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": modelMessage{"assistant", robotPlan}, "finish_reason": "stop",
		}}})
	}))
	defer mock.Close()
	m, err := newLocalModel(mock.URL)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 0, 2, 0, 0, time.UTC)
	req, intent, err := m.interpret(context.Background(), question, now)
	wantStart := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	if err != nil || req.Query != "robotics" || req.Days != 2 || req.Limit != 2 ||
		!req.From.Equal(wantStart) || !req.To.Equal(now) || intent != "search" {
		t.Fatalf("unexpected interpretation: %+v, %q, %v", req, intent, err)
	}
	t.Setenv("MODEL_URL", mock.URL)
	var out bytes.Buffer
	if err := runWithInput([]string{"-ask", question, "-plan"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Topic: robotics\nDays: 2 | Maximum articles: 2") {
		t.Fatal(out.String())
	}
}

func TestRejectInvalidModelPlans(t *testing.T) {
	for _, raw := range []string{
		"null",
		robotPlan + "{}",
		strings.Replace(robotPlan, `"days":2`, `"days":2.5`, 1),
		strings.Replace(robotPlan, `"limit":2`, `"limit":21`, 1),
		strings.Replace(robotPlan, `"topic":"robotics"`, `"topic":null`, 1),
		strings.Replace(robotPlan, `"intent":"search"`, `"intent":"search","url":"https://example.org"`, 1),
		`{"status":"clarify","topic":"","days":0,"limit":0,"intent":""}`,
	} {
		if _, _, err := decodePlan(raw, cacheTestNow); err == nil {
			t.Errorf("accepted invalid plan: %s", raw)
		}
	}
}

func TestExplicitDateAndWeekInterpretation(t *testing.T) {
	model, err := newLocalModel("")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := model.interpret(context.Background(), "robotics published on July 2, 2018", cacheTestNow); err == nil ||
		!strings.Contains(err.Error(), "explicit dates") {
		t.Fatalf("expected rejected historical date before model access, got %v", err)
	}
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message":       modelMessage{"assistant", strings.Replace(robotPlan, `"search"`, `"favorites"`, 1)},
			"finish_reason": "stop",
		}}})
	}))
	defer mock.Close()
	model, err = newLocalModel(mock.URL)
	if err != nil {
		t.Fatal(err)
	}
	req, intent, err := model.interpret(context.Background(), "Two robotics articles from the past week", cacheTestNow)
	if err != nil || req.Days != 7 || req.Limit != 2 || intent != "search" {
		t.Fatalf("unexpected plan: %+v, %s, %v", req, intent, err)
	}
}

func TestModelConnectionStaysLocal(t *testing.T) {
	for _, address := range []string{"https://example.org", "http://example.org", "http://model.example.org", "http://127.0.0.1/other"} {
		if _, err := newLocalModel(address); err == nil {
			t.Errorf("accepted model address %s", address)
		}
	}
	var visited bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visited = true
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	m, err := newLocalModel(redirect.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.interpret(context.Background(), "robotics", cacheTestNow); err == nil || visited {
		t.Fatal("expected HTTP redirect to be rejected")
	}
}
