# LiteLLM: unrecognized Generic Guardrail API action is treated as allow

| Field | Value |
| --- | --- |
| Status | **Not yet raised with the maintainers** |
| Project | [LiteLLM](https://github.com/BerriAI/litellm) |
| Intended channel | [LiteLLM vulnerability disclosure form](https://security.litellm.ai/vdp/) (per the project's [security policy](https://github.com/BerriAI/litellm/blob/main/.github/SECURITY.md)), or a GitHub issue if the maintainers consider it an ordinary bug |
| Version tested | `ghcr.io/berriai/litellm:v1.111.0`; the same handling is in the source on `main` as of 2026-11-29 |
| Found | 2026-11-26, while testing guardrail failure behavior for a research paper |
| Raised | |
| Response | |

Everything below the line is the text prepared for the maintainers.

---

## Summary

When a guardrail configured with `guardrail: generic_guardrail_api` returns an
`action` value other than `NONE`, `BLOCKED` or `GUARDRAIL_INTERVENED`, the
LiteLLM proxy lets the request proceed to the model unchanged. No error or
fail-open warning appears in the proxy logs.

In the same setup, with default settings, every guardrail error we tested was
blocked: a guardrail that returns HTTP 500, returns a non-JSON body, exceeds its
timeout, or is unreachable. This matches the Generic Guardrail API
documentation, which describes `fail_on_error` as defaulting to fail-closed.
The documentation does not say how an unrecognized `action` is handled, so we
are asking whether this behavior is intended.

## Why it may matter

A guardrail that returns an action LiteLLM does not recognize, because of a
typo, a newer guardrail version, a contract change or a bug, silently stops
protecting traffic, while operators who left `fail_on_error` at its fail-closed
default would expect the request to be blocked. Nothing in the logs signals that
requests are passing unchecked.

We have not identified a way for an end user of the proxy to cause this; it
depends on what the configured guardrail endpoint returns.

## Steps to reproduce

Requires Docker. Three files in one folder.

`guardrail.py`, a mock guardrail that always answers with an unrecognized action:

```python
from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        body = b'{"action": "MAYBE"}'
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

HTTPServer(("0.0.0.0", 9000), Handler).serve_forever()
```

`config.yaml`:

```yaml
model_list:
  - model_name: test-model
    litellm_params:
      model: openai/test-model
      api_key: not-a-real-key
      mock_response: "request reached the model"

guardrails:
  - guardrail_name: unknown-action
    litellm_params:
      guardrail: generic_guardrail_api
      mode: pre_call
      api_base: http://guardrail:9000
```

`docker-compose.yml`:

```yaml
services:
  guardrail:
    image: python:3.12-alpine
    command: ["python", "/app/guardrail.py"]
    volumes: ["./guardrail.py:/app/guardrail.py:ro"]
  litellm:
    image: ghcr.io/berriai/litellm:v1.111.0
    command: ["--config", "/app/config.yaml", "--port", "4000"]
    environment:
      LITELLM_MASTER_KEY: sk-local-test-key-for-this-repro-only-0123456789
    volumes: ["./config.yaml:/app/config.yaml:ro"]
    ports: ["4000:4000"]
    depends_on: [guardrail]
```

Run:

```bash
docker compose up -d
```

Once the proxy is ready, send a request that selects the guardrail. The model
is configured with `mock_response`, so no external model is called:

```bash
curl -s -w '\nHTTP %{http_code}\n' http://localhost:4000/v1/chat/completions \
  -H "Authorization: Bearer sk-local-test-key-for-this-repro-only-0123456789" \
  -H "Content-Type: application/json" \
  -d '{"model": "test-model", "messages": [{"role": "user", "content": "hello"}], "guardrails": ["unknown-action"]}'
```

## Expected

The request is blocked, as it is for other guardrail failures under the default
`fail_on_error` setting, or at least a fail-open warning is logged.

## Observed

HTTP 200 with the mock completion (`request reached the model`). The proxy logs
show no guardrail error or fail-open warning for the request.

For comparison, with the same setup:

| Mock guardrail answers | Result |
| --- | --- |
| `{"action": "MAYBE"}` | HTTP 200, request reaches the model, no error logged |
| HTTP 500 | HTTP 500, "Generic Guardrail API failed", request blocked |
| `{"action": "BLOCKED", "blocked_reason": "control"}` | HTTP 400, request blocked (shows the guardrail is called) |

Reproduced on 2026-11-26 with the files above.

## Related

LiteLLM v1.112.0-rc.1 fixed a similar issue in another integration: the Gray
Swan guardrail "treating `error: true` replies and invalid scores as clean
instead of following `fail_open`" (#52191).

In the source on `main` as of 2026-11-29, the Generic Guardrail API handler
checks only for `action == "BLOCKED"`; any other value, including an
unrecognized one, is handled like `NONE`, and texts returned with it are
applied.

## Suggested handling

Treat an unrecognized `action` as a guardrail error, so it follows
`fail_on_error` like other errors, and document the behavior. If passing through
is intended, a warning in the logs and a sentence in the Generic Guardrail API
documentation would make it visible to operators.

## Disclosure

This came up in research on interoperability between AI gateways and external
guardrails, now published as an archived research repository. We have not
identified a way for an end user of the proxy to trigger it. If you consider
this an ordinary bug rather than a security issue, we are happy to open a
public GitHub issue instead.
