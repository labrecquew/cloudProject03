package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBuildSearchPlanFromModel(t *testing.T) {
	const question = "Give me two favorite robotics stories from the last two days"
	type modelInput struct {
		Model    string
		Messages []modelMessage
	}
	received := make(chan modelInput, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Method != http.MethodPost {
			t.Errorf("unexpected model request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var seen modelInput
		if err := json.NewDecoder(r.Body).Decode(&seen); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- seen
		response := `{"status":"ok","topic":"  robotics  ","days":2,"limit":2,"intent":"favorites"}`
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"finish_reason": "stop", "message": modelMessage{Role: "assistant", Content: response}},
		}})
	}))
	defer server.Close()

	t.Setenv("MODEL_URL", server.URL)
	t.Setenv("MODEL_ID", "fixture-model")
	var out bytes.Buffer
	if err := runWithInput([]string{"-ask", question, "-plan"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	seen := <-received
	if seen.Model != "fixture-model" || len(seen.Messages) != 2 ||
		seen.Messages[0] != (modelMessage{Role: "system", Content: planInstructions}) ||
		seen.Messages[1] != (modelMessage{Role: "user", Content: question}) {
		t.Fatalf("wrong model request: %+v", seen)
	}
	for _, want := range []string{"Topic: robotics", "Days: 2 | Maximum articles: 2", "Intent: favorites"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in %s", want, out.String())
		}
	}
}

func TestPlanValidatesUTCWindowAndModelFields(t *testing.T) {
	now := time.Date(2026, time.December, 12, 0, 1, 0, 0, time.UTC)
	valid := `{"status":"ok","topic":"  offshore    wind ","days":2,"limit":5,"intent":"search"}`
	plan, err := decodePlan(valid, now)
	if err != nil || plan.Query != "offshore wind" || plan.From.Format(time.RFC3339) != "2026-12-11T00:00:00Z" || !plan.To.Equal(now) {
		t.Fatalf("unexpected plan: %+v, %v", plan, err)
	}
	cases := []string{
		"null",
		"[]",
		valid + " {}",
		strings.Replace(valid, `"days":2`, `"days":31`, 1),
		strings.Replace(valid, `"limit":5`, `"limit":21`, 1),
		strings.Replace(valid, `"limit":5`, `"limit":2.5`, 1),
		strings.Replace(valid, `"limit":5`, `"limit":5,"limit":10`, 1),
		strings.Replace(valid, `"limit":5`, `"limit":5,"url":"http://example.invalid"`, 1),
		strings.Replace(valid, `,"limit":5`, "", 1),
		strings.Replace(valid, `"search"`, `"unknown"`, 1),
		`{"status":"clarify","topic":"","days":0,"limit":0,"intent":""}`,
	}
	for _, raw := range cases {
		if _, err := decodePlan(raw, now); err == nil {
			t.Errorf("accepted invalid model output %s", raw)
		}
	}
}
