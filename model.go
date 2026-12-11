package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const modelName = "qwen2.5-0.5b-instruct-q4_k_m"
const defaultModelURL = "http://127.0.0.1:8081"

type localModel struct {
	endpoint string
	client   *http.Client
}

func newLocalModel(address string) (localModel, error) {
	if address == "" {
		address = defaultModelURL
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return localModel{}, errors.New("MODEL_URL must be a local HTTP base URL")
	}
	host := u.Hostname()
	if host != "localhost" && host != "model" && !net.ParseIP(host).IsLoopback() {
		return localModel{}, errors.New("MODEL_URL must point to loopback or the cluster-local model Service")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return localModel{
		endpoint: strings.TrimRight(address, "/") + "/v1/chat/completions",
		client: &http.Client{
			Transport: transport,
			Timeout:   45 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

type modelMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (m localModel) complete(ctx context.Context, instructions, input string, schema json.RawMessage) (string, error) {
	body := struct {
		Model          string         `json:"model"`
		Messages       []modelMessage `json:"messages"`
		Temperature    int            `json:"temperature"`
		MaxTokens      int            `json:"max_tokens"`
		ResponseFormat struct {
			Type   string          `json:"type"`
			Schema json.RawMessage `json:"schema"`
		} `json:"response_format"`
	}{
		Model: modelName, Messages: []modelMessage{{"system", instructions}, {"user", input}},
		MaxTokens: 192,
	}
	body.ResponseFormat.Type, body.ResponseFormat.Schema = "json_object", schema
	data, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("encode model request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("create model request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("local model request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("local model returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		Choices []struct {
			Message      modelMessage `json:"message"`
			FinishReason string       `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result); err != nil {
		return "", fmt.Errorf("decode model response: %w", err)
	}
	if len(result.Choices) != 1 || result.Choices[0].FinishReason != "stop" {
		return "", errors.New("local model did not return one complete answer")
	}
	return result.Choices[0].Message.Content, nil
}

const planPrompt = `Convert the user input to JSON news search parameters. Copy the specific topic from the question.
Output status "ok", topic, days, limit, and intent ("search" or "favorites").
Only change the default days (1) when the question gives a window. The last week means 7 days.
Only change the default limit (5) when the question gives an article count.
Days must be 1 to 30 and limit 1 to 20. Use "favorites" for favorite, best, or top stories.
Reject questions without a specific news topic and historical dates. For example:
"What is my favorite?" -> {"status":"clarify","topic":"","days":0,"limit":0,"intent":""}
"Two robotics articles from the last two days" -> {"status":"ok","topic":"robotics","days":2,"limit":2,"intent":"search"}
"Three favorite space exploration stories today" -> {"status":"ok","topic":"space exploration","days":1,"limit":3,"intent":"favorites"}
"Robotics" -> {"status":"ok","topic":"robotics","days":1,"limit":5,"intent":"search"}`

var planSchema = json.RawMessage(`{"type":"object","properties":{"status":{"enum":["ok","clarify"]},"topic":{"type":"string"},"days":{"type":"integer"},"limit":{"type":"integer"},"intent":{"enum":["search","favorites",""]}},"required":["status","topic","days","limit","intent"],"additionalProperties":false}`)

var explicitDate = regexp.MustCompile(`(?i)\b(?:\d{4}-\d{1,2}-\d{1,2}|\d{1,2}/\d{1,2}/\d{2,4}|(?:january|february|march|april|may|june|july|august|september|october|november|december)\s+\d{1,2}(?:st|nd|rd|th)?|\d{1,2}\s+(?:january|february|march|april|may|june|july|august|september|october|november|december))\b`)
var favoriteWords = regexp.MustCompile(`(?i)\b(?:favou?rites?|best|top)\b`)
var weekWindow = regexp.MustCompile(`(?i)\b(?:last|past|previous) (?:one |1 )?week\b`)

func (m localModel) interpret(ctx context.Context, question string, now time.Time) (SearchRequest, string, error) {
	if explicitDate.MatchString(question) {
		return SearchRequest{}, "", errors.New("explicit dates are unsupported; ask for a recent window ending today")
	}
	raw, err := m.complete(ctx, planPrompt, question, planSchema)
	if err != nil {
		return SearchRequest{}, "", err
	}
	req, intent, err := decodePlan(raw, now)
	if err != nil {
		return SearchRequest{}, "", err
	}
	// The small model occasionally copies the example intent or defaults to
	// today despite an explicit week. Honor these common phrases in Go.
	intent = "search"
	if favoriteWords.MatchString(question) {
		intent = "favorites"
	}
	if weekWindow.MatchString(question) {
		req, err = newSearchRequest(req.Query, 7, req.Limit, now)
	}
	return req, intent, err
}

func decodePlan(raw string, now time.Time) (SearchRequest, string, error) {
	var plan struct {
		Status string  `json:"status"`
		Topic  *string `json:"topic"`
		Days   *int    `json:"days"`
		Limit  *int    `json:"limit"`
		Intent *string `json:"intent"`
	}
	if err := decodeObject(raw, &plan); err != nil {
		return SearchRequest{}, "", fmt.Errorf("invalid model search plan: %w", err)
	}
	if plan.Topic == nil || plan.Days == nil || plan.Limit == nil || plan.Intent == nil {
		return SearchRequest{}, "", errors.New("model search plan is missing required fields")
	}
	if plan.Status == "clarify" {
		return SearchRequest{}, "", errors.New("include a news topic, a recent window ending today (1–30 days), and up to 20 articles")
	}
	topic := strings.Join(strings.Fields(*plan.Topic), " ")
	switch strings.ToLower(topic) {
	case "news", "articles", "stories", "headlines", "favorite", "favorites", "my favorite":
		return SearchRequest{}, "", errors.New("include a specific news topic")
	}
	if plan.Status != "ok" || topic == "" || len(topic) > 500 ||
		*plan.Days < 1 || *plan.Days > 30 || *plan.Limit < 1 || *plan.Limit > 20 ||
		(*plan.Intent != "search" && *plan.Intent != "favorites") {
		return SearchRequest{}, "", errors.New("model returned an invalid topic, window, count, or intent")
	}
	req, err := newSearchRequest(topic, *plan.Days, *plan.Limit, now)
	return req, *plan.Intent, err
}

func decodeObject(raw string, target any) error {
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one JSON object")
	}
	return nil
}
