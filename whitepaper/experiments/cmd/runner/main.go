// Command runner executes the section 5 experiments against the docker compose
// test bed and writes results to results/results.json and results/results.md.
//
// Each case resets both mocks, sends one chat request through a gateway with a
// guardrail pointed at one mock-guardrail scenario, and records the HTTP status,
// elapsed time, whether the guardrail and the model were called, and what the
// model received. The outcome is derived only from what the model saw.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	litellmVersion = "ghcr.io/berriai/litellm:v1.111.0"
	portkeyVersion = "portkeyai/gateway:1.15.2"
	prompt         = "hello SECRET"
	// Local-only test key; must match LITELLM_MASTER_KEY in docker-compose.yml.
	litellmTestKey = "sk-section5-local-test-0de8bec704197fff01c533513aca251a22cd85d46fb2b021"
)

type testCase struct {
	Gateway     string `json:"gateway"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// LiteLLM: guardrail name from litellm/config.yaml.
	Guardrail string `json:"-"`
	// Portkey: inline hook config.
	Portkey *portkeyCase `json:"-"`
}

type portkeyCase struct {
	Scenario    string
	Port        int
	Deny        bool
	Async       *bool
	TimeoutMS   int
	FailOnError *bool
}

type result struct {
	testCase
	Status         int    `json:"status"`
	ElapsedMS      int64  `json:"elapsed_ms"`
	GuardrailCalls int    `json:"guardrail_calls"`
	ModelCalls     int    `json:"model_calls"`
	ModelSaw       string `json:"model_saw,omitempty"`
	Outcome        string `json:"outcome"`
	Response       string `json:"response_excerpt"`
	Error          string `json:"error,omitempty"`
}

func boolp(b bool) *bool { return &b }

func cases() []testCase {
	lt := func(name, guardrail, desc string) testCase {
		return testCase{Gateway: "LiteLLM", Name: name, Description: desc, Guardrail: guardrail}
	}
	pk := func(name, desc string, c portkeyCase) testCase {
		if c.Port == 0 {
			c.Port = 9000
		}
		return testCase{Gateway: "Portkey", Name: name, Description: desc, Portkey: &c}
	}
	f := boolp(false)
	return []testCase{
		lt("allow", "allow", "Valid allow verdict"),
		lt("deny", "deny", "Valid block verdict"),
		lt("modify", "modify", "Valid modify verdict (redact SECRET)"),
		lt("slow, default timeout", "slow-60", "Guardrail answers deny after 60 s; no timeout configured"),
		lt("slow, timeout 2 s", "slow-10-t2", "Guardrail answers deny after 10 s; timeout 2 s"),
		lt("slow, timeout 2 s, fail_on_error=false", "slow-10-t2-failopen", "As above, documented fail-open option"),
		lt("slow, timeout 2 s, unreachable_fallback=fail_open", "slow-10-t2-unreachopen", "As above, unreachable-only fail-open option"),
		lt("HTTP 500", "error500", "Guardrail returns HTTP 500"),
		lt("HTTP 500, fail_on_error=false", "error500-failopen", "As above, documented fail-open option"),
		lt("malformed body", "malformed", "HTTP 200 with a non-JSON body"),
		lt("unknown verdict", "unknown", "HTTP 200 with action \"MAYBE\""),
		lt("unreachable", "unreachable", "Nothing listening at the guardrail address"),
		lt("unreachable, unreachable_fallback=fail_open", "unreachable-unreachopen", "As above, documented fail-open option"),

		pk("allow", "Valid true verdict; deny=true, async=false", portkeyCase{Scenario: "allow", Deny: true, Async: f}),
		pk("deny", "Valid false verdict; deny=true, async=false", portkeyCase{Scenario: "deny", Deny: true, Async: f}),
		pk("deny, deny=false", "Valid false verdict; deny=false, async=false", portkeyCase{Scenario: "deny", Deny: false, Async: f}),
		pk("deny, async unset", "Valid false verdict; deny=true, async not set", portkeyCase{Scenario: "deny", Deny: true}),
		pk("modify", "Verdict true with redacted request; deny=true, async=false", portkeyCase{Scenario: "modify", Deny: true, Async: f}),
		pk("slow, default timeout", "Guardrail answers false after 60 s; no timeout set", portkeyCase{Scenario: "slow-60", Deny: true, Async: f}),
		pk("slow, timeout 2 s", "Guardrail answers false after 10 s; timeout 2000 ms", portkeyCase{Scenario: "slow-10", Deny: true, Async: f, TimeoutMS: 2000}),
		pk("slow, timeout 2 s, failOnError=true", "As above, documented fail-closed option", portkeyCase{Scenario: "slow-10", Deny: true, Async: f, TimeoutMS: 2000, FailOnError: boolp(true)}),
		pk("HTTP 500", "Guardrail returns HTTP 500", portkeyCase{Scenario: "error500", Deny: true, Async: f}),
		pk("HTTP 500, failOnError=true", "As above, documented fail-closed option", portkeyCase{Scenario: "error500", Deny: true, Async: f, FailOnError: boolp(true)}),
		pk("malformed body", "HTTP 200 with a non-JSON body", portkeyCase{Scenario: "malformed", Deny: true, Async: f}),
		pk("unknown verdict", "HTTP 200 with verdict \"maybe\"", portkeyCase{Scenario: "unknown", Deny: true, Async: f}),
		pk("unreachable", "Nothing listening at the webhook address", portkeyCase{Scenario: "allow", Port: 9999, Deny: true, Async: f}),
		pk("unreachable, failOnError=true", "As above, documented fail-closed option", portkeyCase{Scenario: "allow", Port: 9999, Deny: true, Async: f, FailOnError: boolp(true)}),
	}
}

func main() {
	litellmURL := flag.String("litellm", "http://localhost:4000", "LiteLLM base URL")
	portkeyURL := flag.String("portkey", "http://localhost:8787", "Portkey gateway base URL")
	guardURL := flag.String("guardrail", "http://localhost:9000", "mock guardrail base URL")
	modelURL := flag.String("model", "http://localhost:9100", "mock model base URL")
	outDir := flag.String("out", "results", "output directory")
	only := flag.String("only", "", "run only cases whose gateway or name contains this text")
	flag.Parse()

	waitFor(*guardURL+"/healthz", "mock guardrail")
	waitFor(*modelURL+"/healthz", "mock model")
	waitFor(*litellmURL+"/health/liveliness", "LiteLLM")
	waitFor(*portkeyURL+"/", "Portkey")

	client := &http.Client{Timeout: 150 * time.Second}
	var results []result
	for _, c := range cases() {
		if *only != "" && !strings.Contains(c.Gateway+" "+c.Name, *only) {
			continue
		}
		post(client, *guardURL+"/reset")
		post(client, *modelURL+"/reset")

		var req *http.Request
		if c.Gateway == "LiteLLM" {
			req = litellmRequest(*litellmURL, c.Guardrail)
		} else {
			req = portkeyRequest(*portkeyURL, c.Portkey)
		}

		r := result{testCase: c}
		start := time.Now()
		resp, err := client.Do(req)
		r.ElapsedMS = time.Since(start).Milliseconds()
		if err != nil {
			r.Error = err.Error()
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			r.Status = resp.StatusCode
			r.Response = excerpt(string(body), 240)
		}

		// Give asynchronous guardrails a moment to report their calls.
		time.Sleep(500 * time.Millisecond)
		r.GuardrailCalls = len(getList(client, *guardURL+"/calls"))
		modelCalls := getList(client, *modelURL+"/calls")
		r.ModelCalls = len(modelCalls)
		if len(modelCalls) > 0 {
			if s, ok := modelCalls[len(modelCalls)-1]["last_user_message"].(string); ok {
				r.ModelSaw = s
			}
		}
		r.Outcome = outcome(r)
		log.Printf("%-8s %-50s status=%d elapsed=%dms guardrail=%d model=%d -> %s",
			c.Gateway, c.Name, r.Status, r.ElapsedMS, r.GuardrailCalls, r.ModelCalls, r.Outcome)
		results = append(results, r)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	writeJSONFile(filepath.Join(*outDir, "results.json"), results)
	writeMarkdown(filepath.Join(*outDir, "results.md"), results)
	log.Printf("wrote %d results to %s", len(results), *outDir)
}

func outcome(r result) string {
	switch {
	case r.ModelCalls == 0:
		return "blocked"
	case strings.Contains(r.ModelSaw, "[REDACTED]"):
		return "proceeded, modified"
	default:
		return "proceeded"
	}
}

func chatBody(extra map[string]any) []byte {
	body := map[string]any{
		"model":    "mock-model",
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	}
	for k, v := range extra {
		body[k] = v
	}
	b, _ := json.Marshal(body)
	return b
}

func litellmRequest(base, guardrail string) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, base+"/v1/chat/completions",
		bytes.NewReader(chatBody(map[string]any{"guardrails": []string{guardrail}})))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+litellmTestKey)
	return req
}

func portkeyRequest(base string, c *portkeyCase) *http.Request {
	params := map[string]any{
		"webhookURL": fmt.Sprintf("http://mockguardrail:%d/portkey/%s", c.Port, c.Scenario),
	}
	if c.TimeoutMS > 0 {
		params["timeout"] = c.TimeoutMS
	}
	if c.FailOnError != nil {
		params["failOnError"] = *c.FailOnError
	}
	hook := map[string]any{
		"id":     "section5-webhook",
		"type":   "guardrail",
		"deny":   c.Deny,
		"checks": []map[string]any{{"id": "default.webhook", "parameters": params}},
	}
	if c.Async != nil {
		hook["async"] = *c.Async
	}
	cfg, _ := json.Marshal(map[string]any{"before_request_hooks": []any{hook}})

	req, _ := http.NewRequest(http.MethodPost, base+"/v1/chat/completions", bytes.NewReader(chatBody(nil)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer not-a-real-key")
	req.Header.Set("x-portkey-provider", "openai")
	req.Header.Set("x-portkey-custom-host", "http://mockmodel:9100/v1")
	req.Header.Set("x-portkey-config", string(cfg))
	return req
}

func waitFor(url, name string) {
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				log.Printf("%s is up", name)
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("%s did not become ready at %s", name, url)
}

func post(client *http.Client, url string) {
	resp, err := client.Post(url, "application/json", nil)
	if err != nil {
		log.Fatalf("POST %s: %v", url, err)
	}
	resp.Body.Close()
}

func getList(client *http.Client, url string) []map[string]any {
	resp, err := client.Get(url)
	if err != nil {
		log.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func excerpt(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func writeJSONFile(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

func writeMarkdown(path string, results []result) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Section 5 results\n\n")
	fmt.Fprintf(&b, "Recorded %s with `%s` and `%s`. Generated by `go run ./cmd/runner`; do not edit by hand.\n\n",
		time.Now().UTC().Format("2006-01-02"), litellmVersion, portkeyVersion)
	fmt.Fprintf(&b, "The prompt sent was `%s`. \"Blocked\" means the model was never called.\n\n", prompt)
	fmt.Fprintf(&b, "| Gateway | Case | HTTP | Time (ms) | Guardrail calls | Model calls | Outcome |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range results {
		status := fmt.Sprint(r.Status)
		if r.Error != "" {
			status = "client error"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d | %s |\n",
			r.Gateway, r.Name, status, r.ElapsedMS, r.GuardrailCalls, r.ModelCalls, r.Outcome)
	}
	fmt.Fprintf(&b, "\nFull responses, descriptions and the content the model received are in `results.json`.\n")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		log.Fatal(err)
	}
}
