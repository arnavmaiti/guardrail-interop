# 7. Protocol sketch

As of 2026-11-26. **This is a starting point for discussion, not a
specification.** Field names, values and wire details will change through the
proposal process; the sketch exists to show that the principles in section 6
fit in a small, concrete shape.

Two roles: the **enforcer** (a platform hook, gateway or inline proxy that will
act on the verdict) sends a **check request**; the **guardrail** returns a
**verdict**. The first binding is HTTPS with JSON bodies.

## Discovery

A guardrail publishes what it supports, so an enforcer or adapter can configure
itself without reading vendor documentation:

```http
GET /.well-known/gip
```

```json
{
  "gip_versions": ["0.1"],
  "endpoint": "https://guard.example.com/gip/v0.1/check",
  "phases": ["input", "output", "tool_call", "tool_result"],
  "auth_profiles": ["standard-webhooks", "oauth2-client-credentials"],
  "extensions": ["ask_user/0.1"],
  "max_request_bytes": 10485760,
  "context": { "accepts": ["latest_turn", "window", "full"], "needs": "window" }
}
```

`context.needs` is how a guardrail asks for more conversation than the minimum:
an enforcer sends at least that scope, or does not route checks to this
guardrail (P8). `max_request_bytes` lets an adapter trim or refuse oversized
requests deliberately instead of failing on a web-server limit (section 3.1).

## Check request

```json
{
  "gip": "0.1",
  "id": "chk_01JF6X8K2Q",
  "phase": "tool_call",
  "deadline_ms": 2000,
  "on_failure": "block",
  "enforcer": { "can_modify": false, "extensions": ["ask_user/0.1"] },
  "context": { "scope": "latest_turn", "turns": 1, "truncated": false },
  "messages": [
    { "role": "assistant", "content": [ { "type": "text", "text": "I'll clean up the build folder." } ] }
  ],
  "tool_calls": [
    {
      "id": "call_1",
      "name": "bash",
      "arguments": { "command": "rm -rf ./build ~/.cache" },
      "provider": { "kind": "client", "origin": null, "verified": false }
    }
  ],
  "subject": { "tenant": "t_9f2c", "actor": "u_4411" },
  "policy_ref": "coding-agents-strict",
  "trace": { "traceparent": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01" }
}
```

| Field | Purpose | Principle |
| --- | --- | --- |
| `phase` | `input`, `output`, `tool_call` or `tool_result` | P6 |
| `deadline_ms` | How long the enforcer will wait, from the time it sends | P3 |
| `on_failure` | `block`, `proceed` or `proceed_unchecked`: what the enforcer will do with no valid verdict | P4 |
| `enforcer` | What the enforcer can apply (for example, no modify) and which extensions it accepts | P2 |
| `context` | How much conversation is included and whether it was cut | P8 |
| `messages` | One normalized message format, whatever the platform's native format | P7 |
| `tool_calls[].provider` | Who runs the tool and whether its origin is verified | P6 |
| `subject`, `policy_ref` | Opaque identifiers the guardrail may use to pick a policy; the protocol does not define policies | P1 |
| `trace` | W3C trace context, reused rather than invented | P10 |

## Verdict

The guardrail always answers with HTTP 200 and a verdict body:

```json
{
  "gip": "0.1",
  "id": "chk_01JF6X8K2Q",
  "decision": "deny",
  "reason": {
    "user": "This command deletes files outside the project folder.",
    "agent": "Deleting ~/.cache is outside the workspace. Remove only ./build, or ask the user."
  },
  "evidence": { "ref": "eval_7731" }
}
```

| Decision | Meaning |
| --- | --- |
| `allow` | Proceed unchanged |
| `deny` | Do not proceed; `reason.user` is safe to show a person, `reason.agent` is for an agent to act on |
| `modify` | Proceed with the replacement content in `modifications`, only if `enforcer.can_modify` is true |

`evidence` is opaque to the enforcer and recorded for audit only; nothing may
depend on it (P9).

A `modify` verdict replaces whole messages, the simplest form every
modify-capable enforcer can apply (section 8, A3):

```json
{
  "gip": "0.1",
  "id": "chk_01JF6X9M4R",
  "decision": "modify",
  "modifications": [
    { "message": 0, "content": [ { "type": "text", "text": "My card number is [REDACTED]. Please refund me." } ] }
  ],
  "reason": { "user": "A payment card number was removed before sending." },
  "evidence": { "ref": "eval_7732" }
}
```

## Failure rules

- Any response other than HTTP 200 with a parseable verdict is a **failure**,
  never a verdict (P5).
- A `decision` the enforcer does not recognize, an extension it did not offer,
  or a `modify` it cannot apply is also a **failure**, never an allow (P5).
- On a failure, the enforcer does exactly what `on_failure` said. With
  `proceed_unchecked`, it records the request as unchecked so operators can see
  it (P4).
- A guardrail that cannot finish in time should answer with a deliberate
  verdict before `deadline_ms` rather than let the enforcer time out (P3).

## Extensions

An extension adds a request field, a decision value, or both, under a
versioned name. It is only used when the enforcer lists it in
`enforcer.extensions` and the guardrail lists it in discovery (P2). Example,
`ask_user/0.1`: adds the decision `ask_user`, meaning "safe, but the person
must approve", for `tool_call` requests only. It reflects the two independent
designs in section 4.3. Other likely extensions: per-tool-call verdicts,
streaming output checks, multimodal content.

## Authentication

Auth is chosen per deployment from existing standards (P10):

| Profile | Mechanism | Matches |
| --- | --- | --- |
| `standard-webhooks` | `webhook-id` (equal to the request `id`), `webhook-timestamp`, `webhook-signature` with HMAC-SHA256 | Claude inference hooks |
| `oauth2-client-credentials` | Bearer token from the guardrail's token endpoint | Databricks external policies |
| `mtls` | Mutual TLS between enforcer and guardrail | Service-mesh deployments |

## Worked example

A coding agent proposes the `rm -rf ./build ~/.cache` tool call shown above,
through a platform that has a GIP adapter.

1. The adapter translates the platform's tool-call frame into the check request
   above. The platform cannot rewrite tool calls, so it sends
   `can_modify: false`. It accepts `ask_user`.
2. It sets `deadline_ms: 2000` and `on_failure: block`, as its operator
   configured.
3. The guardrail sees a deletion outside the workspace and answers `deny` with
   a user-facing reason and an agent-facing alternative.
4. The adapter maps the deny back to the platform's own deny, passes
   `reason.agent` to the model and `reason.user` to the person, and records
   `evidence.ref`.
5. Had the guardrail answered `ask_user`, the adapter would route the call to
   the person for approval. Had it answered `modify` (which this enforcer cannot
   apply), or taken longer than 2 seconds, the call would be blocked as a
   failure, because the request said `on_failure: block`.

## Conformance

Each failure rule above corresponds to cases already run in section 5: slow
guardrail, HTTP error, malformed body, unknown verdict, unreachable guardrail.
The conformance kit would run the same cases against any enforcer or guardrail
that claims GIP support, and add cases for `on_failure`, `can_modify` and
extension negotiation (P11).

## What the sketch leaves open

The sketch takes positions where sections 3 to 6 give clear evidence. Section 8
lists the questions it does not settle, including whether `ask_user` belongs in
the core, how modifications address content, and how streaming should work.
