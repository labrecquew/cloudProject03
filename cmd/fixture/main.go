// Command fixture serves deterministic model and news responses for Kubernetes smoke tests.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("POST /v1/chat/completions", model)
	mux.HandleFunc("GET /v2/everything", news)
	address := os.Getenv("FIXTURE_ADDR")
	if address == "" {
		address = ":8081"
	}
	s := http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}

func model(w http.ResponseWriter, r *http.Request) {
	var request struct{ Messages []struct{ Content string } }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&request); err != nil || len(request.Messages) != 2 {
		http.Error(w, "expected two model messages", http.StatusBadRequest)
		return
	}

	var value any
	if strings.HasPrefix(request.Messages[0].Content, "Rank supplied news headlines") {
		value = map[string]any{"ids": []int{1}}
	} else {
		question := strings.ToLower(request.Messages[1].Content)
		for _, topic := range []string{"robotics", "offshore wind", "space exploration", "solar energy", "battery storage", "rail transport"} {
			if strings.Contains(question, topic) {
				intent := "search"
				if strings.Contains(question, "favorite") {
					intent = "favorites"
				}
				value = map[string]any{"status": "ok", "topic": topic, "days": 7, "limit": 2, "intent": intent}
				break
			}
		}
	}
	if value == nil {
		http.Error(w, "unknown fixture question", http.StatusBadRequest)
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "encode fixture completion", http.StatusInternalServerError)
		return
	}
	reply(w, map[string]any{"choices": []any{map[string]any{
		"finish_reason": "stop",
		"message":       map[string]string{"role": "assistant", "content": string(body)},
	}}})
}

func news(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("q")
	end, err := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
	if topic == "" || err != nil {
		http.Error(w, "expected a fixture topic and valid end time", http.StatusBadRequest)
		return
	}
	log.Printf("fixture news search %q", topic)
	reply(w, map[string]any{"status": "ok", "totalResults": 1, "articles": []any{map[string]any{
		"title": "Fixture article about " + topic, "source": map[string]string{"name": "Fixture News"},
		"url": "https://example.invalid/" + strings.ReplaceAll(topic, " ", "-"), "publishedAt": end.Add(-time.Hour),
	}}})
}

func reply(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write fixture response: %v", err)
	}
}
