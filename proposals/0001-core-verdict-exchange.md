# GEP-0001: Core verdict exchange (v0.1)

| Field | Value |
| --- | --- |
| Status | withdrawn |
| Authors | @arnavmaiti |
| Created | 2026-11-29 |
| Spec version | 0.1 (draft) |
| Supersedes | n/a |

> **Withdrawn (November 2026).** The protocol work stopped because the
> [OWASP Agent Control Standard](https://github.com/GenAI-Security-Project/agent-control-standard)
> covers the same exchange. This proposal is kept for the record.

## Summary

Defines the v0.1 core of the Guardrail Interop Protocol (GIP): a discovery
document a guardrail publishes, a check request an enforcer sends, and a
verdict the guardrail returns, with machine-readable JSON Schemas in
[`spec/schema/v0.1/`](../spec/schema/v0.1/). It turns the whitepaper's
protocol sketch (section 7) into precise, testable requirements.

This proposal is provisional and was written before the whitepaper received
outside review. Every decision below may change in response to that review.

## Motivation

The whitepaper's survey and tests show that platforms and gateways each define
their own guardrail call, with different verdicts, deadlines, authentication
and failure behavior, and that gateways tested let traffic through on verdicts
they do not recognize (whitepaper sections 3 to 5). Section 6 derives eleven
design principles (P1 to P11); this proposal applies them.

### Goals

- A request and verdict any enforcer and guardrail can implement from the
  schemas alone.
- Deadline and failure behavior carried in every request.
- Unknown or invalid verdicts treated as failures.
- Agent tool calls and tool results as first-class request types.

### Non-goals

- Detection logic, categories, scores or policy language (P1).
- Streaming checks, multimodal content beyond images, per-tool-call verdicts,
  and composing several guardrails. These are open questions (whitepaper
  section 8) or later extensions.
- Transport bindings other than HTTPS with JSON bodies.

## Design

The key words MUST, MUST NOT, SHOULD and MAY are used as described in RFC 2119.

### D1. Messages and versions

1. Every check request and verdict MUST carry `"gip": "0.1"`.
2. A verdict MUST echo the request's `id`.
3. The schemas are closed: a v0.1 message MUST NOT contain properties the v0.1
   schema does not define, except inside `ext` (D7). Receivers detect newer
   messages by the `gip` value.

### D2. Discovery

1. A guardrail MUST serve a discovery document at `/.well-known/gip` that
   validates against `discovery.schema.json`.
2. The `endpoint` MUST use HTTPS.
3. An enforcer MUST NOT send a phase, auth profile or extension the discovery
   document does not list, and MUST send at least the context scope given in
   `context.needs` or not route checks to that guardrail.

### D3. Check request

1. A request MUST validate against `check-request.schema.json`.
2. `deadline_ms` MUST state how long the enforcer will wait, from when it sends
   the request (P3).
3. `on_failure` MUST state what the enforcer will do with no valid verdict:
   `block`, `proceed`, or `proceed_unchecked` (P4).
4. `messages` MUST use the normalized message format. Adapters translate
   platform formats into it (P7).
5. A `tool_call` request MUST include `tool_calls`, a `tool_result` request
   MUST include `tool_results`, and other phases MUST NOT include either (P6).
6. Every tool call MUST carry `provider`. An absent or null `origin` means
   unknown, not safe.
7. `enforcer.can_modify` MUST state whether the enforcer can apply a modify
   verdict.

### D4. Verdict

1. A guardrail MUST answer with HTTP 200 and a body that validates against
   `verdict.schema.json`, including when it denies.
2. Core decisions are `allow`, `deny` and `modify` (P2).
3. `modifications` MUST be present with `modify` and MUST NOT be present
   otherwise. Each modification replaces one whole message, identified by its
   index in the request's `messages`.
4. A decision outside the core MUST be declared in `extensions_used`.
5. `reason.user` MUST be safe to show a person. `reason.agent` is for an agent
   to act on. `evidence` is opaque, and enforcers MUST NOT make decisions
   depend on it (P9).
6. A guardrail SHOULD answer before `deadline_ms` with a deliberate verdict
   rather than let the enforcer time out.

### D5. Failures

An enforcer MUST treat each of the following as a failure and act exactly as
its request's `on_failure` said (P5):

1. no response before `deadline_ms`;
2. any HTTP status other than 200, or a body that does not validate;
3. an `id` that does not match the request;
4. a decision it does not recognize, or an extension in `extensions_used` it
   did not offer in `enforcer.extensions`;
5. a `modify` verdict when it sent `can_modify: false`, or a modification whose
   message index is out of range.

With `proceed_unchecked`, the enforcer MUST record the request as unchecked in
a form operators can see.

### D6. Authentication

Deployments choose one profile from discovery: `standard-webhooks` (HMAC
request signing; `webhook-id` equals the request `id`),
`oauth2-client-credentials` (bearer token), or `mtls`. The wire details follow
those specifications (P10).

### D7. Extensions

1. An extension has a versioned name such as `ask_user/0.1`.
2. An enforcer offers extensions in `enforcer.extensions`; a guardrail lists the
   ones it supports in discovery and declares the ones a verdict relies on in
   `extensions_used`.
3. Request fields an extension adds go under `ext`, keyed by extension name.
4. `ask_user/0.1` adds the decision `ask_user` ("safe, but a person must
   approve") for `tool_call` requests.

## What the schemas cannot check

JSON Schema validates one message at a time. Rules that compare a verdict with
its request (D2.3, D4.6, D5.3, D5.4, D5.5) and timing rules are enforced by
implementations and tested by the conformance kit, not by the schemas.

## Compatibility

v0.1 is the first version. Because the schemas are closed (D1.3), a v0.1
receiver rejects a message from a later version as invalid, which under D5 is a
failure handled by `on_failure`, never an allow.

## Security and privacy

- Requests carry user content and tool arguments. Enforcers SHOULD send the
  least context the guardrail's `context.needs` allows (P8).
- `subject` values are claims, not proof of identity.
- Closed schemas plus D5 mean a malformed or unexpected verdict can never be
  read as an allow.
- Retention and processing location are open (whitepaper section 8, B4).

## Conformance

- Schema validity: [`spec/examples/v0.1/`](../spec/examples/v0.1/) holds valid
  and invalid examples checked in CI by [`spec/tools`](../spec/tools/), together
  with every JSON example in whitepaper section 7.
- Behavior: the failure rules in D5 map to the whitepaper's section 5 test
  cases; the conformance kit will run them against any implementation.

## Alternatives considered

- **Open schemas that ignore unknown fields.** Easier to evolve, but an unknown
  field in a verdict could change its meaning without being noticed. Rejected
  for the core; `ext` gives extensions a defined place instead.
- **Addressed edits instead of whole-message replacement.** More precise for
  redaction, but harder for every enforcer to apply. Left open (whitepaper
  section 8, A3).
- **`ask_user` in the core.** Two surveyed designs have it, but enforcers
  without a person in the loop cannot honor it. Kept as an extension (section
  8, B1).

## Open questions

All questions in whitepaper section 8 remain open. This proposal is expected
to change once the whitepaper has outside review.
