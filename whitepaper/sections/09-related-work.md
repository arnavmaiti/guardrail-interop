# 9. Related work

As of 2026-11-26. Related work falls into four groups: guardrail frameworks and
models, guardrail APIs defined by individual platforms and gateways, adjacent
protocols, and security standards work. When this paper was drafted
(2026-11-26), we found none that defined a vendor-neutral contract for an
enforcer to request a verdict from an external guardrail. A recheck on
2026-11-29 found two that we had missed, described in section 9.5; the most
complete of them, the OWASP Agent Control Standard, covers much of what this
paper proposes.

## 9.1 Guardrail frameworks and models

These decide *what* is allowed. They are potential guardrails behind a shared
protocol, not alternatives to it.

- **[Guardrails AI](https://github.com/guardrails-ai/guardrails)** is an
  Apache-2.0 Python framework whose input and output "Guards" detect and
  mitigate risks, built from validators in a public
  [Hub](https://guardrailsai.com/hub). It can run as a standalone server with a
  REST API, but its documentation does not define a request and verdict schema
  for other platforms to call.
- **[LLM Guard](https://github.com/protectai/llm-guard)** by Protect AI
  provides input and output scanners for prompt injection, data leakage and
  harmful language, and can be deployed as an API. Its repository is archived
  and its README states it is no longer maintained.
- **[Llama Guard 4](https://huggingface.co/meta-llama/Llama-Guard-4-12B)** is a
  Meta safety classifier model for prompts and responses, in text and images,
  that outputs "safe" or "unsafe" plus violated hazard categories, including
  one for code interpreter abuse. It is a model with an output convention, not
  a protocol.
- **[LlamaFirewall](https://github.com/meta-llama/PurpleLlama/tree/main/LlamaFirewall)**
  is a Meta Python library for chat and agent workflows, combining scanners for
  prompt injection, agent goal hijacking and unsafe generated code. Its scans
  return a decision, a reason and a score in-process; no network protocol is
  documented.
- **NeMo Guardrails** (section 3.5) orchestrates checks in-process and wraps 25
  third-party guardrails as per-vendor modules. Its `RailOutcome` verdict model
  is close to the core proposed here.
- **OpenGuardrails** (section 3.6) combines local rules and a guardrail model in
  an inline agent gateway; its model API is not yet published.

## 9.2 Guardrail APIs defined by one platform or gateway

These are the closest prior art. Each solves the integration problem for one
product, which is how the N×M problem arises.

- **Databricks' external service policy API** (section 3.2) defines a full
  request and verdict contract, including `ASK` for tool calls, for Databricks
  Unity Gateway only.
- **LiteLLM's Generic Guardrail API** (section 3.4) defines normalized content,
  three verdicts and explicit failure settings, for LiteLLM only.
- **Portkey's webhook guardrail** (section 3.4) defines a boolean verdict and
  replacement body, for Portkey only.
- **Claude inference hooks** (section 3.1) define prompt and tool-call frames
  with Standard Webhooks signing, for Claude Enterprise only.
- **AWS Bedrock's `ApplyGuardrail`** (section 3.3) is the API of one guardrail
  service rather than a contract for any guardrail.

## 9.3 Adjacent protocols

These define parts of the exchange and are reused rather than replaced.

- **[Standard Webhooks](https://raw.githubusercontent.com/standard-webhooks/standard-webhooks/main/spec/standard-webhooks.md)**
  defines webhook signing and delivery. Claude inference hooks already use its
  signing scheme for verdict requests (section 3.1). It does not define a
  verdict, and its retry semantics fit asynchronous delivery rather than a
  blocking check.
- **[Envoy external processing](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/ext_proc_filter)**
  (`ext_proc`) lets an external service examine and modify the headers and
  bodies of HTTP requests and responses over a bidirectional gRPC stream, or
  return a new response. It is the closest existing protocol in shape, and a
  natural transport binding, but it works on raw HTTP and has no notion of
  prompts, tool calls or verdicts.
- **The [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)**
  defines how tools are listed and called. It says there should always be a
  human in the loop able to deny tool invocations and that clients should
  confirm sensitive operations, but it does not mandate an interaction model
  or define a message for asking an external party for a verdict. Its
  2026-07-28 revision keeps this wording.
- **[OpenTelemetry semantic conventions for generative AI](https://github.com/open-telemetry/semantic-conventions-genai)**
  cover spans, metrics and events for GenAI clients and MCP. Guardrail spans
  and events are not part of them yet but have been proposed
  ([issue #427](https://github.com/open-telemetry/semantic-conventions-genai/issues/427)).

## 9.4 Security standards work

- **The [OWASP GenAI Security Project](https://genai.owasp.org/)**, which grew
  out of the OWASP Top 10 for LLM Applications, publishes risk lists and guidance,
  including a Top 10 for agentic applications. It also hosts the Agent Control
  Standard (section 9.5).
- **[CoSAI](https://www.coalitionforsecureai.org/cosai-year-2-the-future-of-agentic-security/)**
  works on agent identity, model signing, MCP security and incident response,
  and **[MOSAIC](https://www.sans.org/press/announcements/global-ai-security-standard-organizations-gather-mosaic-reduce-fragmentation)**
  coordinates terminology across AI security frameworks. Neither has published work on a guardrail
  verdict contract that we found.

## 9.5 Found after drafting

These were found when the sources were rechecked on 2026-11-29, after the rest
of the paper was written.

- **The [OWASP Agent Control Standard (ACS)](https://github.com/GenAI-Security-Project/agent-control-standard)**
  is an Apache-2.0 wire specification, at release v0.1.5 (2026-11-20), in which
  a "Guardian" returns `allow`, `deny`, `modify`, `ask` or `defer` on
  agent hooks including user messages, tool-call requests and results, and
  agent responses. It negotiates a decision timeout at a handshake, defines an
  `on_decision_failure` posture with every decision failure audited, and has
  recorded a decision to make deny the default posture. It covers most of the
  core this paper proposes (sections 6 and 7), and is the reason work on that
  proposal stopped.
- **[AADP](https://www.ietf.org/archive/id/draft-saha-aadp-03.html)**
  (draft-saha-aadp-03, an individual Internet-Draft dated 2026-09-23) defines a
  JSON contract between a policy decision point and a policy enforcement point
  for individual agent actions, with verdicts including `permit`, `deny` and
  `propose`, an `execute_within` deadline that voids a permit, fail-closed
  recommended and fail-open not allowed as a default.

The same recheck also surfaced several platforms with their own guardrail or
hook contracts that the survey did not cover, among them Microsoft Copilot
Studio's external threat detection webhook, GitHub Copilot, Cursor and Gemini
CLI hooks, Kong AI Gateway's custom guardrail plugin and Vertex AI's Model Armor
integration. They were not surveyed for this paper.

## Summary

| Work | Kind | Defines a vendor-neutral verdict contract? |
| --- | --- | --- |
| Guardrails AI, LLM Guard, Llama Guard 4, LlamaFirewall, NeMo Guardrails, OpenGuardrails | Frameworks and models | No: they decide, they do not standardize the call |
| Databricks, LiteLLM, Portkey, Claude, Bedrock APIs | Product-specific APIs | No: each is scoped to one product |
| Envoy `ext_proc` | HTTP processing protocol | Partly: neutral, but HTTP-level with no AI verdict semantics |
| Standard Webhooks, MCP, OpenTelemetry GenAI | Adjacent standards | No: they cover signing, tools and telemetry |
| OWASP GenAI guidance, CoSAI, MOSAIC | Guidance and coordination | No |
| OWASP Agent Control Standard | Agent hook wire specification | Yes, for agent hooks including messages and tool calls (9.5) |
| AADP (IETF individual draft) | Agent action authorization | Yes, for individual agent actions (9.5) |

URLs in sections 9.1 to 9.4 were read on 2026-11-26; those in section 9.5,
the MCP 2026-07-28 revision and the OpenTelemetry proposal on 2026-11-29.
