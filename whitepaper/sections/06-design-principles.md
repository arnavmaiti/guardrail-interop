# 6. Design principles for an interoperable verdict protocol

As of 2026-11-26. Sections 3 to 5 show what a shared protocol has to fix. This
section turns those findings into design principles. Each principle states the
rule, the evidence behind it, and what it rules out. The principles are
deliberately few: a protocol that tries to settle everything will not be
adopted by anyone.

The principles apply to any party that **enforces** a verdict (a platform hook,
a gateway, an inline proxy) and any party that **decides** one (a guardrail),
regardless of which side starts the call (section 4.1).

## P1. Standardize the call, not the decision

**Rule.** The protocol defines how a request for a verdict is made and how the
verdict comes back. It says nothing about how a guardrail decides.

**Evidence.** Every surveyed mechanism already separates the two: the platform
or gateway owns enforcement and the guardrail owns detection (sections 3.1 to
3.6). The 64 duplicated integrations in section 3.7 are all about the call; none
exists because vendors disagree about how a call should look *after* a decision
is made.

**Rules out.** Detection categories, scoring scales, policy languages and
benchmark claims in the core.

## P2. A small core that already exists, and explicit extensions

**Rule.** The core verdicts are those every party already understands: allow,
deny with a reason, and modify. Everything else is a named, versioned
extension that both sides must agree to use.

**Evidence.** Allow and deny appear in all seven mechanisms, a reason with a
deny in six, and modify in five (section 4.3). Other outcomes appear in only
two: "ask the user" (Databricks, OpenGuardrails).

**Rules out.** A large verdict vocabulary in v0.1, and any verdict a party may
receive without having agreed to it.

## P3. The deadline travels with the request

**Rule.** Every request carries the time the enforcer will wait, so the
guardrail can plan its work and give up deliberately instead of being cut off.

**Evidence.** Deadlines range from Portkey's 3-second default to a 30-second
default in one NeMo integration, with Claude (configurable, default 5 seconds)
and Databricks (fixed at 5 seconds) between, and are set by different parties
(section 4.6). With no timeout configured, LiteLLM waited the full 60 seconds a
test guardrail took (section 5). In no surveyed mechanism is the deadline
visible to the guardrail.

**Rules out.** Deadlines that exist only in enforcer configuration.

## P4. Failure handling is declared, not implied

**Rule.** The enforcer states in each request what it will do if no valid
verdict arrives in time: block, proceed, or proceed and record the request as
unchecked. The guardrail can see this choice, and operators can audit it.

**Evidence.** With default settings, every guardrail error blocked the request
in LiteLLM and let it through in Portkey (section 5). Across the survey, two
mechanisms fail open by default, two fail closed, one fails closed only when
configured with a model, one leaves it to each integration and one to the
caller (section 4.7), each with its own vocabulary. OpenGuardrails' practice of
logging unjudged actions as unjudged (section 3.6) shows a third option that
is neither silent pass nor block.

**Rules out.** Failure modes that can only be learned by reading one gateway's
documentation, and silent fail-open.

## P5. A failure is never a verdict, and an unknown verdict is never an allow

**Rule.** Errors, timeouts and unparseable answers are failures, handled under
P4; they are never treated as allow or deny. A verdict the enforcer does not
recognize is also a failure, never an allow.

**Evidence.** Claude and Databricks both refuse to turn an HTTP error into a
verdict (sections 3.1, 3.2). But they disagree on unknown content: Claude tells
guardrails to allow an unknown event type, Databricks to deny an unknown format
(section 4.9). In practice, both gateways tested let a request through on a
verdict they did not recognize, and for LiteLLM this contradicts its documented
fail-closed default (section 5, finding 2).

**Rules out.** Default-allow for anything the enforcer does not understand.

## P6. Agent actions are first-class

**Rule.** Tool calls and their results are core request types, not an
afterthought, and each tool call carries where the tool runs and who provides
it.

**Evidence.** Five of seven mechanisms already check tool calls (section 4.2).
Claude's `tool_info` separates who runs a tool from what it is called, and marks
origins Anthropic has not verified (section 3.1). The two "ask the user"
designs both arose for tool calls (section 4.3). OpenGuardrails' whole product is
tool-call decisions (section 3.6).

**Rules out.** A chat-only core that tool calls are bolted onto later.

## P7. Normalize content once, at the edge

**Rule.** Requests carry content in one documented message format. Adapters
translate each platform's native format into it once; guardrails parse one
format.

**Evidence.** Databricks forwards model bodies in any of 10 API formats, so each
vendor must parse all of them (section 3.2). LiteLLM already normalizes content
for its own generic API, and Portkey forwards raw bodies (section 3.4). A
vendor supporting both Claude and Databricks parses eleven payload formats for
one decision.

**Rules out.** Passing raw provider bodies as the only representation.

## P8. Context is explicit and minimal by default

**Rule.** The request says how much conversation it carries (latest turn, a
window, or full history) and the guardrail can ask for more. The enforcer sends
the least that the agreed policy needs.

**Evidence.** What a guardrail receives ranges from a full transcript to bare
content blocks, and it cannot tell which it received (section 4.4). Large bodies are also a failure path: Claude's
own docs warn that common web-server limits reject large transcripts, which
under fail-open lets them through unchecked (section 3.1).

**Rules out.** Implicit context, and full history as the only option.

## P9. Separate the decision from its presentation

**Rule.** A verdict carries a decision, a reason for the person or agent, and
opaque evidence for audit, as separate fields. How a block is shown is the
enforcer's choice.

**Evidence.** NeMo's `RailOutcome` keeps refusal text and exception types out of
the decision (section 3.5). Claude separates a user-facing `deny_reason` from an
opaque `reference_id` for audit joins (section 3.1). Bedrock separates its
enforceable `action` from detailed `assessments` (section 3.3).

**Rules out.** Verdicts that are only a human-readable string, and evidence
fields the decision depends on.

## P10. Reuse existing standards for everything that is not the verdict

**Rule.** Signing, credentials, async delivery, telemetry and tool descriptions
come from existing standards. The protocol defines only the verdict exchange.

**Evidence.** Claude already signs requests with Standard Webhooks; Databricks
uses OAuth 2.0 client credentials (section 4.5). Nobody surveyed needed a new
signing or telemetry scheme; they needed agreement on the verdict.

**Rules out.** New cryptography, new delivery semantics, new telemetry formats.

## P11. Every MUST has a test

**Rule.** Each normative requirement ships with a conformance test that anyone
can run against an enforcer or a guardrail.

**Evidence.** Section 5's 27 cases are already conformance tests in all but name:
each checks a behavior from outside, against what the documentation says. Most
confirmed the documentation, but three of the six findings in section 5 (the
unknown verdict, LiteLLM's long wait with no timeout set, Portkey's blocking
inline hooks) were behaviors the documentation read did not describe.

**Rules out.** Requirements that cannot be checked from outside.

## Summary

| Principle | Main evidence |
| --- | --- |
| P1 Standardize the call, not the decision | 64 duplicated integrations (3.7) |
| P2 Small core, explicit extensions | Allow/deny in 7 of 7, reason in 6, modify in 5 (4.3) |
| P3 Deadline travels with the request | 3 s to 30 s defaults, never visible (4.6, 5) |
| P4 Failure handling is declared | Opposite defaults in practice (5) |
| P5 Failure is never a verdict; unknown is never allow | Unknown verdicts passed in both gateways (5) |
| P6 Agent actions are first-class | 5 of 7 check tool calls (4.2) |
| P7 Normalize content once | 10 native formats at one platform (3.2) |
| P8 Explicit, minimal context | Full transcript vs last message vs bare blocks (4.4) |
| P9 Decision separate from presentation | RailOutcome, deny_reason vs reference_id (3.5, 3.1) |
| P10 Reuse existing standards | Standard Webhooks, OAuth already in use (4.5) |
| P11 Every MUST has a test | Section 5 cases double as conformance tests |
