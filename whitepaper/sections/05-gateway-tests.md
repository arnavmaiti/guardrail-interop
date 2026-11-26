# 5. Why the differences matter: reproducible gateway tests

As of 2026-11-25. Section 4 showed that failure behavior differs by deployment
on paper. This section checks it in practice: the same scripted guardrail was
placed behind two open-source gateways, LiteLLM and Portkey, and made to answer correctly, late, with an error, or with something
the gateway does not understand. The question for each case is simple: **did
the prompt reach the model?**

Everything needed to rerun the tests is in
[`whitepaper/experiments`](../experiments/README.md); full results are in
[`results.md`](../experiments/results/results.md) and `results.json`.

## Setup

| Part | Version or description |
| --- | --- |
| LiteLLM | `ghcr.io/berriai/litellm:v1.111.0`, Generic Guardrail API, `pre_call` mode |
| Portkey gateway | `portkeyai/gateway:1.15.2`, inline webhook check on `before_request_hooks` |
| Guardrail | A Go mock that answers by scenario: allow, deny, modify, slow (answers deny after a delay), HTTP 500, malformed body, unknown verdict; plus an unreachable address |
| Model | A Go mock that records what it receives |
| Prompt | `hello SECRET` |

Results were recorded on 2026-11-26 (UTC). Each case ran once on a single
machine; timings are indicative only. The
outcome is decided only by what the mock model received, not by HTTP status,
because the gateways report blocks differently (LiteLLM with HTTP 400 or 500,
Portkey with HTTP 446).

## Results

### Valid verdicts behave as documented

Both gateways blocked on a deny, let an allow through, and applied a modify
verdict (the model received `hello [REDACTED]`). Portkey with `deny=false`
let a denied prompt through with HTTP 246, as documented.

### Failures: same guardrail, opposite outcomes

Default configuration, no failure options set:

| Guardrail behavior | LiteLLM | Portkey |
| --- | --- | --- |
| Answers deny after 60 s | Waited 60 s, then **blocked** | Gave up after about 3 s, **proceeded** |
| Returns HTTP 500 | **Blocked** | **Proceeded** |
| Returns a non-JSON body | **Blocked** | **Proceeded** |
| Returns an unknown verdict | **Proceeded** | **Proceeded** |
| Unreachable | **Blocked** | **Proceeded** |

With each gateway's documented option for the opposite behavior:

| Guardrail behavior | LiteLLM, fail-open options | Portkey, `failOnError: true` |
| --- | --- | --- |
| Answers deny after 10 s, 2 s timeout | Proceeded (both `fail_on_error: false` and `unreachable_fallback: fail_open`) | Blocked |
| Returns HTTP 500 | Proceeded (`fail_on_error: false`) | Blocked |
| Unreachable | Proceeded (`unreachable_fallback: fail_open`) | Blocked |

## Findings

1. **The documented defaults hold, and they are opposite.** With no options
   set, every guardrail error (slow answer, HTTP 500, non-JSON body,
   unreachable endpoint) blocked the request in LiteLLM and let it through in
   Portkey. An operator who moves the same guardrail from one
   gateway to the other silently changes what happens when it fails.
2. **An unrecognized verdict was treated as allow in both gateways.** For
   Portkey this matches its fail-open default. For LiteLLM it does not: an
   `action` value outside `NONE`, `BLOCKED` and `GUARDRAIL_INTERVENED` let the
   original prompt reach the model, with no fail-open warning in the logs,
   while every guardrail error in these tests was blocked. LiteLLM documents
   fail-closed behavior for guardrail errors; the documentation read does not
   say whether an unrecognized action counts as one. A guardrail that adds a new verdict, or a version
   mismatch between guardrail and gateway, would pass traffic unchecked.
3. **Without a timeout, LiteLLM waits for the guardrail.** With no `timeout`
   configured, LiteLLM waited the full 60 seconds and then enforced the deny.
   That is safe, but it means a slow guardrail holds every request; the
   tests did not find an upper bound.
4. **Portkey's default timeout is about 3 seconds, and it fails open.** The
   slow guardrail was abandoned after 3,004 ms and the prompt reached the model,
   matching Portkey's documented 3,000 ms default and fail-open behavior. Under
   default settings, anything that slows the guardrail beyond 3 seconds lets
   the request through; whether an attacker can do that in practice, for
   example with very large inputs, was not tested.
5. **Fail-open options cover more than their names suggest.** LiteLLM's
   `unreachable_fallback: fail_open` also let a slow guardrail's request
   through after a timeout. This matches its documentation (network errors and
   timeouts), but "unreachable" in a setting name does not suggest it.
6. **Inline Portkey hooks block by default.** With `async` left unset, an inline
   hook blocked synchronously. Portkey's documentation describes guardrails as
   asynchronous by default; the tests suggest that applies to saved guardrails,
   not inline hook configs.

## What this means for a common protocol

- **The failure mode belongs in the contract, visible to both sides.** Neither
  gateway tells the guardrail what will happen if it is slow or fails, and the
  guardrail cannot find out.
- **The deadline belongs in the request.** One gateway waited 60 seconds; the
  other gave up after 3. A guardrail cannot plan its work without knowing which.
- **Unknown verdicts need a defined, safe meaning.** Section 6 (P5) makes an
  unknown verdict a failure rather than an allow; both gateways tested pass
  traffic on a verdict they do not understand.
- **A conformance kit (section 7) should include exactly these cases.** Every row in the
  tables above is a candidate conformance test.

## Responsible disclosure

Finding 2 describes LiteLLM passing traffic on an unrecognized verdict while
blocking every guardrail error, which may or may not be intended. Before this
section is published, the behavior should be reported privately to the LiteLLM
maintainers through their security policy, and the published text should
reflect their response and any fix. A draft report with a standalone
reproduction is in
[`disclosures/`](../../disclosures/2026-11-litellm-unknown-verdict.md); its
status there is the source of truth.

## Limits

- Input (`pre_call` / `before_request_hooks`) checks only; output checks and
  streaming were not tested.
- One run per case on one machine; no latency statistics.
- Results apply to the pinned versions above and may change in later releases.
- Two open-source gateways only. Platform hooks (sections 3.1 and 3.2) cannot be
  tested this way without accounts, and were described from documentation only.
