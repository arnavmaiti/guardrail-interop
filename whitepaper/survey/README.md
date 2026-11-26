# Appendix A: Full survey entries

The whitepaper's body carries a condensed survey in
[section 3](../sections/03-survey.md). This appendix holds the full entries it
summarizes: one file per mechanism, each following the template below so they
can be compared side by side in the taxonomy (section 4). Appendix entry A.N
corresponds to file 3.N.

| # | Mechanism | File | Status |
| --- | --- | --- | --- |
| 3.1 | Claude inference hooks | [3.1-claude-inference-hooks.md](3.1-claude-inference-hooks.md) | Draft |
| 3.2 | Databricks external service policies | [3.2-databricks-external-service-policies.md](3.2-databricks-external-service-policies.md) | Draft |
| 3.3 | AWS Bedrock `ApplyGuardrail` | [3.3-aws-bedrock-applyguardrail.md](3.3-aws-bedrock-applyguardrail.md) | Draft |
| 3.4 | Open-source gateways: LiteLLM and Portkey (now Prisma AIRS AI Gateway) | [3.4-open-source-gateways.md](3.4-open-source-gateways.md) | Draft |
| 3.5 | NeMo Guardrails | [3.5-nemo-guardrails.md](3.5-nemo-guardrails.md) | Draft |
| 3.6 | OpenGuardrails agent gateway | [3.6-openguardrails-agent-gateway.md](3.6-openguardrails-agent-gateway.md) | Draft |
| 3.7 | The vendor side: repeated per-platform adapters | [3.7-vendor-adapter-overlap.md](3.7-vendor-adapter-overlap.md) | Draft |

## Rules

- Primary sources first: the platform's own documentation. Third-party guides
  only to corroborate, never as the only source.
- Describe, don't judge. No statements about which mechanism is better.
- Every row in the summary table links to the paragraph or source that
  supports it.
- Record the date each source was read in
  [../sources.md](../sources.md).

## Template

```markdown
# 3.N Mechanism name

As of YYYY-MM-DD. One-sentence description of what it is and who offers it.

## Summary

| Dimension | Value |
| --- | --- |
| Call direction | Who calls whom |
| Trigger and phase | When the call happens (input, output, tool call, tool result) |
| Payload | What is sent; how much conversation context |
| Verdict vocabulary | The possible answers |
| Auth | How the call is authenticated |
| Deadline | Timeout, its default and range |
| Failure behavior | What happens on timeout, error or bad response |
| Rollout and observability | Shadow modes, sampling, audit, health signals |
| Tool calls and agent actions | Whether and how they are covered |
| Streaming | Whether output is checked while it streams |
| Extensibility | How the format evolves |

## How it works

Short prose walk-through of one request, with a minimal request and verdict
example taken from the docs.

## Notable design choices

Bullets on choices that matter for interoperability.

## What this means for a common protocol

What a vendor-neutral protocol could reuse, and where this mechanism would
need an adapter.

## Sources

Links to every page used, with the date read.
```
