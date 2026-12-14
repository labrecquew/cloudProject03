package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const defaultModel = "qwen2.5-0.5b-instruct-q4_k_m"

const planInstructions = `Translate the user's news question into a search plan. Never answer with headlines.
Return one JSON object with status, topic, days, limit, and intent.
Use status "ok", copy the news topic, and use intent "search" or "favorites".
Days count UTC calendar days including today: today = 1, last two days = 2, past week = 7.
If the user gives only a topic, search for that topic with 1 day and 5 articles. Use these defaults for omitted values. Days must be 1-30 and limit must be 1-20.
Use favorites intent for favorite, top, or best stories.
For missing topics, explicit dates, unsupported ranges or unrelated requests return {"status":"clarify","topic":"","days":1,"limit":5,"intent":"search"}.
Examples:
"Robotics" -> {"status":"ok","topic":"robotics","days":1,"limit":5,"intent":"search"}
"Two robotics articles from the last two days" -> {"status":"ok","topic":"robotics","days":2,"limit":2,"intent":"search"}
"Three favorite space exploration stories today" -> {"status":"ok","topic":"space exploration","days":1,"limit":3,"intent":"favorites"}`

const planSchema = `{"type":"object","properties":{"status":{"enum":["ok","clarify"]},"topic":{"type":"string"},"days":{"type":"integer","minimum":1,"maximum":30},"limit":{"type":"integer","minimum":1,"maximum":20},"intent":{"enum":["search","favorites"]}},"required":["status","topic","days","limit","intent"],"additionalProperties":false}`

var explicitFavorites = regexp.MustCompile(`(?i)\b(?:your\s+(?:\w+\s+){0,3}favou?rites?|favou?rite(?:\s+\w+){0,4}\s+(?:news|articles|stories|headlines))\b`)

type SearchPlan struct {
	SearchRequest
	Intent string
}

type modelPlanner struct {
	endpoint string
	model    string
	client   *http.Client
}

func newModelPlanner(baseURL, model string) (modelPlanner, error) {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8081"
	}
	if model == "" {
		model = defaultModel
	}
	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme != "http" || base.User != nil || base.RawQuery != "" || base.ForceQuery ||
		base.Fragment != "" || (base.Path != "" && base.Path != "/") {
		return modelPlanner{}, fmt.Errorf("MODEL_URL must be a local HTTP base URL such as http://127.0.0.1:8081")
	}
	host := base.Hostname()
	if host != "localhost" && host != "model" && !net.ParseIP(host).IsLoopback() {
		return modelPlanner{}, fmt.Errorf("MODEL_URL must use loopback or the Kubernetes model service")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return modelPlanner{
		endpoint: base.JoinPath("v1/chat/completions").String(),
		model:    model,
		client: &http.Client{
			Transport:     transport,
			Timeout:       45 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

type modelMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (p modelPlanner) interpret(ctx context.Context, prompt string, now time.Time) (SearchPlan, error) {
	answer, err := p.complete(ctx, planInstructions, prompt, planSchema)
	if err != nil {
		return SearchPlan{}, err
	}
	plan, err := decodePlan(answer, now)
	if err != nil {
		return SearchPlan{}, err
	}
	// Preserve an explicit favorites request when the model copies a search example.
	if explicitFavorites.MatchString(prompt) {
		plan.Intent = "favorites"
	}
	return plan, nil
}

func (p modelPlanner) complete(ctx context.Context, instructions, input, schema string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":           p.model,
		"messages":        []modelMessage{{Role: "system", Content: instructions}, {Role: "user", Content: input}},
		"temperature":     0,
		"max_tokens":      192,
		"response_format": map[string]any{"type": "json_object", "schema": json.RawMessage(schema)},
	})
	if err != nil {
		return "", fmt.Errorf("encode model request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create model request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call local model: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("local model returned HTTP %d", resp.StatusCode)
	}
	var answer struct {
		Choices []struct {
			Message modelMessage `json:"message"`
			Finish  string       `json:"finish_reason"`
		} `json:"choices"`
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 64<<10))
	if err := decoder.Decode(&answer); err != nil {
		return "", fmt.Errorf("decode model response: %w", err)
	}
	if len(answer.Choices) != 1 || answer.Choices[0].Finish != "stop" {
		return "", fmt.Errorf("expected one complete model answer")
	}
	return answer.Choices[0].Message.Content, nil
}

func decodePlan(raw string, now time.Time) (SearchPlan, error) {
	var fields struct {
		Status string  `json:"status"`
		Topic  *string `json:"topic"`
		Days   *int    `json:"days"`
		Limit  *int    `json:"limit"`
		Intent *string `json:"intent"`
	}
	if err := decodeObject(raw, &fields); err != nil {
		return SearchPlan{}, fmt.Errorf("invalid model plan: %w", err)
	}
	if fields.Topic == nil || fields.Days == nil || fields.Limit == nil || fields.Intent == nil {
		return SearchPlan{}, fmt.Errorf("model plan is missing required fields")
	}
	if fields.Status == "clarify" {
		return SearchPlan{}, fmt.Errorf("ask for a specific news topic, a recent window up to 30 days, and up to 20 articles")
	}
	topic := strings.Join(strings.Fields(*fields.Topic), " ")
	if fields.Status != "ok" || topic == "" || len(topic) > 500 ||
		*fields.Days < 1 || *fields.Days > 30 || *fields.Limit < 1 || *fields.Limit > 20 ||
		(*fields.Intent != "search" && *fields.Intent != "favorites") {
		return SearchPlan{}, fmt.Errorf("model returned an invalid topic, window, count, or intent")
	}
	request, err := newSearchRequest(topic, *fields.Days, *fields.Limit, now)
	return SearchPlan{SearchRequest: request, Intent: *fields.Intent}, err
}

// Decode one structured object and reject unknown or repeated keys.
func decodeObject(raw string, target any) error {
	check := json.NewDecoder(strings.NewReader(raw))
	start, err := check.Token()
	if err != nil || start != json.Delim('{') {
		return fmt.Errorf("expected one JSON object")
	}
	keys := make(map[string]bool)
	for check.More() {
		key, err := check.Token()
		if err != nil {
			return err
		}
		name := strings.ToLower(key.(string))
		if keys[name] {
			return fmt.Errorf("duplicate field %q", key)
		}
		keys[name] = true
		if err := check.Decode(new(json.RawMessage)); err != nil {
			return err
		}
	}
	if _, err := check.Token(); err != nil {
		return err
	}
	if _, err := check.Token(); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON object")
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
