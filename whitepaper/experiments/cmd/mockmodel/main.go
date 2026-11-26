// Command mockmodel is a minimal OpenAI-compatible chat completions endpoint
// for the section 5 experiments. It records the last user message of every
// call, so the runner can tell whether a request reached the model and what
// content it carried. It never calls a real model.
//
// GET /calls lists calls received since the last POST /reset.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"sync"
	"time"
)

type call struct {
	Time        time.Time `json:"time"`
	LastUserMsg string    `json:"last_user_message"`
}

type recorder struct {
	mu    sync.Mutex
	calls []call
}

func main() {
	addr := flag.String("addr", ":9100", "listen address")
	flag.Parse()

	rec := &recorder{}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		last := ""
		for _, m := range req.Messages {
			if m.Role == "user" {
				if s, ok := m.Content.(string); ok {
					last = s
				}
			}
		}
		rec.mu.Lock()
		rec.calls = append(rec.calls, call{Time: time.Now(), LastUserMsg: last})
		rec.mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"id":      "chatcmpl-mock",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   req.Model,
			"choices": []map[string]any{{
				"index":         0,
				"message":       map[string]string{"role": "assistant", "content": "mock model reply"},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 1, "completion_tokens": 3, "total_tokens": 4},
		})
	})

	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"object": "list",
			"data":   []map[string]string{{"id": "mock-model", "object": "model"}},
		})
	})

	mux.HandleFunc("GET /calls", func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		out := make([]call, len(rec.calls))
		copy(out, rec.calls)
		rec.mu.Unlock()
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.calls = nil
		rec.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	log.Printf("mockmodel listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
