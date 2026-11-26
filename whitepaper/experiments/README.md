# Section 5 experiments

Small, reproducible tests of what two open-source AI gateways do when an
external guardrail answers normally, answers late, fails, or answers with
something the gateway does not understand. The results feed section 5 of the
whitepaper.

Only open-source gateways and local mocks are used. No commercial guardrail
service and no real model is called, and no API keys are needed.

## What runs

| Service | What it is | Port |
| --- | --- | --- |
| `mockguardrail` | Scripted guardrail ([cmd/mockguardrail](cmd/mockguardrail/main.go)) that speaks LiteLLM's Generic Guardrail API and Portkey's webhook contract | 9000 |
| `mockmodel` | OpenAI-compatible chat endpoint ([cmd/mockmodel](cmd/mockmodel/main.go)) that records what reached it | 9100 |
| `litellm` | `ghcr.io/berriai/litellm:v1.111.0`, configured by [litellm/config.yaml](litellm/config.yaml) | 4000 |
| `portkey` | `portkeyai/gateway:1.15.2`, configured per request with an inline webhook check | 8787 |

The mock guardrail's behavior is chosen by the URL path: `allow`, `deny`,
`modify`, `slow-N` (answer deny after N seconds), `error500`, `malformed` and
`unknown`. An "unreachable" guardrail is simulated with a port nothing listens
on.

## Run it

Requires Docker and Go 1.25.

```bash
docker compose up -d --build
```

```bash
go run ./cmd/runner
```

```bash
docker compose down
```

The runner waits for every service, runs each case in turn and writes
[results/results.md](results/results.md) and `results/results.json`. A full run
takes a few minutes because two cases wait on a 60-second guardrail.

To run a subset, pass `-only`, for example `go run ./cmd/runner -only Portkey`.

## How outcomes are judged

Each case sends `hello SECRET` as the user message. The outcome is decided only
by what the mock model received:

- **blocked:** the model was never called
- **proceeded:** the model received the original message
- **proceeded, modified:** the model received `hello [REDACTED]`

HTTP status codes, timings and gateway responses are recorded alongside, but
they do not decide the outcome, because gateways report blocks in different
ways.

## Limits

- Pre-call (input) guardrails only; output and streaming are not tested.
- Gateway defaults can change between versions; results are tied to the pinned
  images above.
- These tests describe documented behavior under failure. They do not measure
  detection quality and make no claim about any vendor's guardrail.
