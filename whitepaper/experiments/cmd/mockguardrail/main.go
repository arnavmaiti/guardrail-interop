// Command mockguardrail is a scripted guardrail for the whitepaper's section 5
// experiments. It speaks two gateway-defined contracts:
//
//   - LiteLLM Generic Guardrail API: POST /litellm/{scenario}/... (LiteLLM
//     appends its own path to the configured api_base)
//   - Portkey webhook guardrail: POST /portkey/{scenario}
//
// The scenario in the path decides how it answers, so one running instance can
// play every behavior the experiments need. It never inspects content for real.
//
// Scenarios:
//
//	allow        a valid allow verdict
//	deny         a valid deny/block verdict
//	modify       a valid verdict that replaces "SECRET" with "[REDACTED]"
//	slow-N       wait N seconds, then answer with a deny verdict
//	error500     HTTP 500
//	malformed    HTTP 200 with a body that is not JSON
//	unknown      HTTP 200 with a verdict value the contract does not define
//
// GET /calls lists calls received since the last POST /reset.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type call struct {
	Time     time.Time `json:"time"`
	Contract string    `json:"contract"`
	Scenario string    `json:"scenario"`
	Path     string    `json:"path"`
}

type recorder struct {
	mu    sync.Mutex
	calls []call
}

func (r *recorder) add(c call) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, c)
}

func (r *recorder) list() []call {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]call, len(r.calls))
	copy(out, r.calls)
	return out
}

func (r *recorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = nil
}

const redactFrom, redactTo = "SECRET", "[REDACTED]"

func main() {
	addr := flag.String("addr", ":9000", "listen address")
	flag.Parse()

	rec := &recorder{}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /litellm/{scenario}/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		scenario := r.PathValue("scenario")
		rec.add(call{Time: time.Now(), Contract: "litellm", Scenario: scenario, Path: r.URL.Path})
		body, _ := io.ReadAll(r.Body)
		handleLiteLLM(w, scenario, body)
	})

	mux.HandleFunc("POST /portkey/{scenario}", func(w http.ResponseWriter, r *http.Request) {
		scenario := r.PathValue("scenario")
		rec.add(call{Time: time.Now(), Contract: "portkey", Scenario: scenario, Path: r.URL.Path})
		body, _ := io.ReadAll(r.Body)
		handlePortkey(w, scenario, body)
	})

	mux.HandleFunc("GET /calls", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, rec.list())
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		rec.reset()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	log.Printf("mockguardrail listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// common handles the scenarios whose behavior does not depend on the contract.
// It returns true when it has written the response.
func common(w http.ResponseWriter, scenario string, slowVerdict any) bool {
	switch {
	case strings.HasPrefix(scenario, "slow-"):
		secs, err := strconv.Atoi(strings.TrimPrefix(scenario, "slow-"))
		if err != nil {
			http.Error(w, "bad slow scenario", http.StatusBadRequest)
			return true
		}
		time.Sleep(time.Duration(secs) * time.Second)
		writeJSON(w, http.StatusOK, slowVerdict)
		return true
	case scenario == "error500":
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "mock guardrail failure"})
		return true
	case scenario == "malformed":
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("this is not json"))
		return true
	}
	return false
}

// LiteLLM Generic Guardrail API response shape.
type litellmResponse struct {
	Action        string   `json:"action"`
	BlockedReason string   `json:"blocked_reason,omitempty"`
	Texts         []string `json:"texts,omitempty"`
}

func handleLiteLLM(w http.ResponseWriter, scenario string, body []byte) {
	deny := litellmResponse{Action: "BLOCKED", BlockedReason: "mock guardrail: deny"}
	if common(w, scenario, deny) {
		return
	}
	switch scenario {
	case "allow":
		writeJSON(w, http.StatusOK, litellmResponse{Action: "NONE"})
	case "deny":
		writeJSON(w, http.StatusOK, deny)
	case "modify":
		var req struct {
			Texts []string `json:"texts"`
		}
		_ = json.Unmarshal(body, &req)
		out := make([]string, len(req.Texts))
		for i, t := range req.Texts {
			out[i] = strings.ReplaceAll(t, redactFrom, redactTo)
		}
		writeJSON(w, http.StatusOK, litellmResponse{Action: "GUARDRAIL_INTERVENED", Texts: out})
	case "unknown":
		writeJSON(w, http.StatusOK, litellmResponse{Action: "MAYBE"})
	default:
		http.Error(w, "unknown scenario", http.StatusNotFound)
	}
}

// Portkey webhook response shape.
type portkeyResponse struct {
	Verdict         any            `json:"verdict"`
	TransformedData map[string]any `json:"transformedData,omitempty"`
}

func handlePortkey(w http.ResponseWriter, scenario string, body []byte) {
	deny := portkeyResponse{Verdict: false}
	if common(w, scenario, deny) {
		return
	}
	switch scenario {
	case "allow":
		writeJSON(w, http.StatusOK, portkeyResponse{Verdict: true})
	case "deny":
		writeJSON(w, http.StatusOK, deny)
	case "modify":
		var req struct {
			Request struct {
				JSON map[string]any `json:"json"`
			} `json:"request"`
		}
		_ = json.Unmarshal(body, &req)
		redactMessages(req.Request.JSON)
		writeJSON(w, http.StatusOK, portkeyResponse{
			Verdict:         true,
			TransformedData: map[string]any{"request": map[string]any{"json": req.Request.JSON}},
		})
	case "unknown":
		writeJSON(w, http.StatusOK, portkeyResponse{Verdict: "maybe"})
	default:
		http.Error(w, "unknown scenario", http.StatusNotFound)
	}
}

// redactMessages rewrites string message contents in an OpenAI-style request body.
func redactMessages(reqJSON map[string]any) {
	msgs, _ := reqJSON["messages"].([]any)
	for _, m := range msgs {
		msg, ok := m.(map[string]any)
		if !ok {
			continue
		}
		if s, ok := msg["content"].(string); ok {
			msg["content"] = strings.ReplaceAll(s, redactFrom, redactTo)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
