# 8. Open design questions

As of 2026-11-26. The sketch in section 7 takes positions only where sections 3
to 6 give clear evidence. This section lists what remains open, for reviewers
from platforms, gateways, guardrail vendors and security teams. Each question
gives the evidence, the realistic options and, where the sketch already leans
one way, that lean, so reviewers can challenge it.

## A. Positions the sketch takes, to be tested

### A1. Who chooses the failure mode?

**Evidence.** Today the choice belongs to a platform admin (Claude), nobody
(Databricks, fixed fail-closed), the gateway operator (LiteLLM, Portkey), an
integration author (NeMo) or the caller (Bedrock) (section 4.7).

**Options.** (a) The enforcer declares it per request and the guardrail only
sees it; (b) the guardrail can ask for fail-closed, and the enforcer may refuse
and record the refusal; (c) a policy agreed out of band.

**Sketch leans to (a)**, because the enforcer bears the availability risk. Open
point: should a guardrail be able to say "do not route to me unless you fail
closed"?

### A2. How much context, and who decides?

**Evidence.** Full transcript (Claude), last message (Portkey), bare blocks
(Bedrock), whatever the caller sent (Databricks) (section 4.4). Large bodies are
themselves a failure path (section 3.1).

**Options.** Latest turn by default with a discovery-declared need for more;
always full history; a sliding window by size.

**Sketch leans to** an explicit `context` field plus `context.needs` in
discovery. Open point: should a guardrail be able to ask for more context on a
single request, at the cost of a second round trip within the deadline?

### A3. What does "modify" address?

**Evidence.** LiteLLM returns replacement texts aligned with what it sent, or
whole rewritten messages; Portkey returns a whole replacement body; Bedrock
returns masked text; NeMo targets the user message, bot message or retrieved
chunks (sections 3.3 to 3.5).

**Options.** Whole-message replacement; addressed edits (message, block,
character span); redaction spans only.

**Sketch leans to** whole-message replacement for v0.1, as the simplest thing
every modify-capable enforcer can apply, with `enforcer.can_modify` declaring
support. Open point: is span-level redaction needed in the core for PII?

### A4. Reasons for agents, not only people

**Evidence.** OpenGuardrails tells the agent what was refused and what it may do
instead (section 3.6); Claude shows `deny_reason` to the end user (section 3.1).

**Sketch leans to** separate `reason.user` and `reason.agent` fields. Open point:
should the agent reason be structured (for example, a suggested safe
alternative call) rather than free text?

## B. Questions the sketch does not settle

### B1. Is "ask the user" a core verdict?

**Evidence.** Two independent designs have it, both for tool calls: Databricks'
`ASK` and OpenGuardrails' "your decision" (section 4.3). Enforcers without a
person in the loop (batch jobs, APIs) cannot honor it.

**Options.** Core verdict for `tool_call` only; extension (the sketch's current
placement); not in the protocol.

### B2. One verdict per request, or per tool call?

**Evidence.** Claude takes one verdict for all tool calls in a response
(section 3.1); Databricks evaluates each MCP call separately (section 3.2).

**Options.** One verdict per request; an optional per-call verdict list as an
extension; split requests to one tool call each.

### B3. Streaming output

**Evidence.** No surveyed mechanism enforces on streamed output the way it does
on complete output: snapshot checks (Databricks), informational only (Portkey),
transforms skipped (NeMo), streams excluded by configuration (LiteLLM)
(section 4.8).

**Options.** Chunked checks with a hold-back window; check only on completion
and retract; leave to an extension once one design proves itself.

### B4. Privacy obligations

**Evidence.** Checks carry raw prompts, tool arguments and results (sections
3.1, 3.2); Databricks warns that caller tags can contain sensitive identifiers;
OpenGuardrails masks secrets before they leave the machine (section 3.6).

**Options.** Discovery declares retention and processing location; requests can
mark fields as already redacted; the protocol stays silent and leaves this to
contracts.

### B5. Several guardrails on one request

**Evidence.** Databricks orders policies by rank, and a deny at a lower rank can
skip later ones (section 3.2); Portkey runs checks in parallel or in sequence
([Portkey guardrails docs](https://portkey.ai/docs/product/guardrails));
LiteLLM keeps execution order stable so the same guardrail wins between a block
and a mask over the same content
([LiteLLM guardrails quick start](https://docs.litellm.ai/docs/proxy/guardrails/quick_start)).

**Options.** Out of scope (each check is independent); a defined combination
rule (any deny wins, then modifies in order); an aggregator role in the
protocol.

### B6. Compatibility with existing generic APIs

**Evidence.** LiteLLM's Generic Guardrail API is the closest prior art
(section 3.4), and Databricks' external policy API has a large installed base
(section 3.2).

**Options.** Make GIP's core a superset that maps to each without loss; accept
some loss and document it; ask their maintainers to co-design.

### B7. Trust in discovery and identity

**Evidence.** Claude marks tool origins it has not verified (section 3.1);
Databricks notes that caller tags are claims, not proof (section 3.2). The
sketch's `subject` and discovery document have the same weakness.

**Options.** Signed discovery documents; identity assertions with a standard
token format; treat both as untrusted hints, as today.

## How to respond

Each question will become a GitHub issue labeled `kind/question` when the
repository opens, so reviewers can answer in one place, with evidence. Answers
that change the protocol become proposals under the project's proposal process.
