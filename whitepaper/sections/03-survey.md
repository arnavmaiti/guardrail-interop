# 3. Survey of current integration mechanisms

As of 2026-11-26. This section summarizes seven mechanisms through which a
platform, gateway or framework calls an external guardrail, and then counts how
often the same guardrail vendors are integrated again and again. Each mechanism
was described from its own primary documentation; the full entries, with
summary tables, request and verdict examples and every source, are in
Appendix A ([`whitepaper/survey/`](../survey/README.md)).

## 3.1 Claude inference hooks

Anthropic's Claude Enterprise sends each governed prompt, and optionally each
tool call, to an organization's own guardrail and holds the request until it
answers `allow` or `deny`. Requests carry the full conversation as the user
sees it and are signed with the Standard Webhooks scheme. The administrator sets
a timeout of 1 to 10,000 ms (default 5,000 ms) and chooses whether failures
block or proceed; the default is to proceed. A failure is never treated as a
verdict, and sustained failures trip an organization-wide circuit breaker. Tool
calls carry explicit provenance: who runs the tool and whether its origin is
verified. There is no modify verdict and no check of the final model output.
(Appendix A.1)

## 3.2 Databricks external service policies

Databricks Unity Gateway sends governed model and MCP traffic to a vendor's
endpoint before and after the call, using OAuth 2.0 client credentials. Model
bodies are forwarded in whichever of ten API formats the caller used, without
conversion. Verdicts are `ALLOW`, `DENY`, or `ASK` to hold an MCP tool call for
user approval. The deadline is fixed at 5 seconds and enforcement always fails
closed: any error, timeout or unrecognized answer denies the call. Output can be
checked as partial snapshots while it streams. (Appendix A.2)

## 3.3 AWS Bedrock ApplyGuardrail

Bedrock's `ApplyGuardrail` is the other side of the exchange: an application or
gateway calls AWS's guardrail service with text or image blocks labeled input
or output, and enforces the answer itself. The response says whether the
guardrail intervened and, when it masked content, returns the rewritten text,
the first mechanism surveyed with a real modify result. Deadline, failure
behavior and enforcement are entirely the caller's. There are no message roles,
conversation history or tool calls. (Appendix A.3)

## 3.4 Open-source gateways: LiteLLM and Portkey

Both gateways ship many vendor-specific guardrail plug-ins and also define their
own generic contract so any guardrail can plug in without gateway code changes.
LiteLLM's Generic Guardrail API sends normalized text, images, tool calls and
messages, accepts three verdicts including modify, and fails closed by default
with documented options to fail open. Portkey (now Prisma AIRS AI Gateway)
sends the raw request to a webhook, accepts a boolean verdict and an optional
replacement body, and by default fails open after 3 seconds; its saved
guardrails run asynchronously and do not deny unless configured to. LiteLLM's
API is the closest prior art to the protocol proposed here, but it is scoped to
one gateway. (Appendix A.4)

## 3.5 NVIDIA NeMo Guardrails

NeMo Guardrails is a framework rather than a wire contract. It orchestrates
input, output, dialog, retrieval and tool rails in the application, and lists
25 third-party guardrails as separate modules, each choosing its own timeout and
failure behavior (one documented default: fail open with a 30-second timeout).
Its `RailOutcome` (allow, block or transform, with a reason and structured
metadata) is close to the verdict core proposed in section 7. Its hooks server
checks coding-agent tool calls, with a separate endpoint and format for each
agent. (Appendix A.5)

## 3.6 OpenGuardrails agent gateway

OpenGuardrails is an open-source local gateway that judges agent tool calls in
model replies: local rules decide first, and a guardrail model judges what the
rules cannot. Its verdicts are allow, deny (unsafe, with a reason the agent can
act on) and "your decision" (safe, but the person must approve). It fails closed
once a model is connected and otherwise logs undecided actions as unjudged. The
project dropped per-agent plugins because a plugin "sees only what its harness
shows it". Its model API is not yet public. (Appendix A.6)

## 3.7 The vendor side

Four public catalogs (LiteLLM, Portkey, NeMo Guardrails and TrueFoundry AI
Gateway) were compared for vendors listed as their own integration. **25
vendors appear in two or more catalogs, accounting for 64 separate
integrations**: 2 vendors appear in all four, 10 in three and 13 in two. With one
shared protocol and one adapter per catalog, those 64 integrations would become
29 implementations. Each catalog also names its failure options differently,
and two do not apply output checks to streamed responses. The method, its
limits and the vendor-by-catalog table are in Appendix A.7.

## Summary

| Mechanism | Role | Verdicts | Default on failure |
| --- | --- | --- | --- |
| Claude inference hooks | Platform calling a guardrail | allow, deny | Proceed |
| Databricks external policies | Platform calling a guardrail | ALLOW, DENY, ASK | Block (fixed) |
| Bedrock ApplyGuardrail | Guardrail being called | NONE, GUARDRAIL_INTERVENED (+ masked text) | Caller decides |
| LiteLLM Generic Guardrail API | Gateway calling a guardrail | NONE, BLOCKED, GUARDRAIL_INTERVENED | Block |
| Portkey webhook guardrail | Gateway calling a guardrail | true/false (+ replacement) | Proceed |
| NeMo Guardrails | Framework with per-vendor modules | allow, block, transform | Per integration |
| OpenGuardrails | Inline agent gateway | allow, deny, your decision | Block with a model connected |

Section 4 compares these mechanisms dimension by dimension.
