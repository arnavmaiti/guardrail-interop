# Sources

Every factual claim in the whitepaper and design docs must trace to a public
source listed here. Add the date you accessed it. Vendor marketing is marked as
such and is never the only source for a technical claim.

| Source | What it supports | Type | Accessed |
| --- | --- | --- | --- |
| [Anthropic: Configure Inference hooks](https://platform.claude.com/docs/en/manage-claude/inference-hooks-configuration) | Inference hooks enforcement states, failure modes, timeout range and default, rollout, circuit breaker, audit | Platform docs (primary) | 2026-11-25 |
| [Anthropic: Develop an Inference hooks integration](https://platform.claude.com/docs/en/manage-claude/inference-hooks-endpoint) | Prompt and tool call frames, verdict schema, Standard Webhooks signing, retry, forward compatibility | Platform docs (primary) | 2026-11-25 |
| [Databricks: Enforce a partner guardrail with an external service policy](https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies/external-policies) | External service policy setup, modes, phases, what is sent, fail-closed, limitations | Platform docs (primary) | 2026-11-25 |
| [Databricks: External service policy API reference](https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies/external-policy-api) | Request envelope, event types, api_type formats, verdicts incl. ASK, 5 s deadline, failure handling | Platform docs (primary) | 2026-11-25 |
| [Zscaler: Managing Inbound Integrations](https://help.zscaler.com/secure-ai-users/managing-inbound-integrations) | One vendor's Claude inference hooks setup (recommends a 1,000 ms timeout; offers whole-history analysis on the vendor side); Databricks external guardrail setup (OAuth client credentials, input/output phase, log mode, 60–90 s apply delay) | Vendor docs | 2026-11-25 |
| [AWS: Use the ApplyGuardrail API](https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html) | Bedrock's standalone guardrail API, source INPUT/OUTPUT, masked and blocked outputs | Platform docs (primary) | 2026-11-25 |
| [AWS: ApplyGuardrail API reference](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_ApplyGuardrail.html) | Request and response fields, action values, errors | Platform docs (primary) | 2026-11-25 |
| [AWS: GuardrailContentBlock](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_GuardrailContentBlock.html) | Content is text or image | Platform docs (primary) | 2026-11-25 |
| [AWS: InvokeGuardrailChecks API reference](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_InvokeGuardrailChecks.html) | Inline checks over role-tagged messages, score-based results | Platform docs (primary) | 2026-11-25 |
| [LiteLLM: Guardrails quick start](https://docs.litellm.ai/docs/proxy/guardrails/quick_start) | Guardrail modes, stream scope, logging-only, default-on and per-key control | Project docs (primary) | 2026-11-25 |
| [LiteLLM: Generic Guardrail API](https://docs.litellm.ai/docs/adding_provider/generic_guardrail_api) | Gateway-defined vendor contract: request and response format, modify verdict, fail-open and fail-closed settings, retries | Project docs (primary) | 2026-11-25 |
| [Portkey: Guardrails](https://portkey.ai/docs/product/guardrails) | Guardrail actions (async, deny defaults), 246 and 446 status codes, last-message evaluation, streaming behavior | Project docs (primary) | 2026-11-25 |
| [Portkey: Bring Your Own Guardrails](https://portkey.ai/docs/integrations/guardrails/bring-your-own-guardrails) | Webhook contract, 3,000 ms default timeout, fail-open on timeout, transformations | Project docs (primary) | 2026-11-25 |
| [LiteLLM: apply_guardrail](https://docs.litellm.ai/docs/apply_guardrail) | LiteLLM's guardrail endpoint and hook modes | Project docs | 2026-11-25 |
| [LiteLLM: CrowdStrike AIDR](https://docs.litellm.ai/docs/proxy/guardrails/crowdstrike_aidr) | AIDR integration; configurable fail-open/fail-closed | Project docs | 2026-11-25 |
| [LiteLLM: Bedrock guardrails](https://docs.litellm.ai/docs/proxy/guardrails/bedrock) | Gateway calling Bedrock ApplyGuardrail pre/post call | Project docs | 2026-11-25 |
| [Portkey: Bedrock guardrails](https://portkey.ai/docs/integrations/guardrails/bedrock-guardrails.md) | Portkey's per-vendor guardrail config | Vendor docs | 2026-11-25 |
| [Portkey: CrowdStrike AIDR](https://portkey.ai/docs/aigw/integrations/guardrails/crowdstrike-aidr.md) | Same vendor as a separate Portkey adapter | Vendor docs | 2026-11-25 |
| [NVIDIA NeMo Guardrails: CrowdStrike AIDR](https://docs.nvidia.com/nemo/guardrails/latest/configure-guardrails/guardrail-catalog/third-party/crowdstrike-aidr) | Same vendor as a separate NeMo adapter; fail-open, 30 s default timeout; third-party catalog list | Project docs (primary) | 2026-11-25 |
| [NVIDIA NeMo Guardrails: Rail Outcomes](https://docs.nvidia.com/nemo/guardrails/latest/configure-guardrails/actions/rail-outcomes) | allow, block, transform verdict model with reason and metadata | Project docs (primary) | 2026-11-25 |
| [NVIDIA NeMo Guardrails: Hooks Server overview](https://docs.nvidia.com/nemo/guardrails/latest/run-guardrailed-inference/using-hooks-server/overview) | Tool-call checks for Claude Code, Codex and NeMo Relay, one format per agent | Project docs (primary) | 2026-11-25 |
| [LiteLLM: Guardrail Providers](https://docs.litellm.ai/docs/guardrail_providers) | Catalog of LiteLLM guardrail integrations (vendor overlap count) | Project docs (primary) | 2026-11-25 |
| [Portkey: List of Guardrail Checks](https://portkey.ai/docs/product/guardrails/list-of-guardrail-checks) | Catalog of Portkey partner guardrails (vendor overlap count) | Project docs (primary) | 2026-11-25 |
| [TrueFoundry: AI Gateway Guardrails Overview](https://www.truefoundry.com/docs/ai-gateway/guardrails-overview) | Catalog of TrueFoundry guardrail providers; enforcement strategies; no output guardrails on streams | Vendor docs (primary) | 2026-11-25 |
| [TrueFoundry: Zscaler AI Guard](https://www.truefoundry.com/docs/ai-gateway/zscaler-ai-guard.md) | Same vendor as a separate gateway adapter | Vendor docs | 2026-11-25 |
| [Zscaler AI Guard for Apps](https://www.zscaler.com/products-and-solutions/ai-guard-for-apps) | AI Guard as a runtime guardrail product | Vendor marketing | 2026-11-25 |
| [Zscaler + NVIDIA NeMo Guardrails blog](https://www.zscaler.com/blogs/partner/securing-genai-applications-zscaler-ai-guard-and-nvidia-nemo-guardrails) | AI Guard NeMo integration | Vendor marketing | 2026-11-25 |
| [Palo Alto: Prisma AIRS AI Gateway guardrails](https://docs.paloaltonetworks.com/prisma-airs/ai-gateway/ai-gateway-guardrails) | Prisma AIRS inline guardrails and API intercept | Vendor docs | 2026-11-25 |
| [CrowdStrike: Falcon AIDR GA](https://www.crowdstrike.com/en-us/blog/crowdstrike-secures-growing-ai-attack-surface-with-falcon-aidr) | AIDR general availability | Vendor marketing | 2026-11-25 |
| [Standard Webhooks spec](https://raw.githubusercontent.com/standard-webhooks/standard-webhooks/main/spec/standard-webhooks.md) | Webhook headers, HMAC-SHA256, `whsec_` secrets, timestamp tolerance | Spec | 2026-11-25 |
| [OpenGuardrails repo](https://github.com/openguardrails/openguardrails) | Open-source agent guardrail; Higress gateway plug-in; agent verdict types | Project repo | 2026-11-25 |
| [OpenGuardrails CLI README](https://github.com/openguardrails/openguardrails/blob/main/cli/README.md) | Inline agent gateway, rules then model, failure modes, dropped per-agent plugins, protocol caveats | Project repo (primary) | 2026-11-25 |
| [OpenGuardrails paper (arXiv 2510.19169)](https://arxiv.org/abs/2510.19169) | Open-source guardrail model and platform | Paper | 2026-11-25 |
| [CoSAI: Year 2, agentic security](https://www.coalitionforsecureai.org/cosai-year-2-the-future-of-agentic-security/) | CoSAI scope; no guardrail-verdict workstream found | Standards body | 2026-11-25 |
| [SANS: MOSAIC coordination group](https://www.sans.org/press/announcements/global-ai-security-standard-organizations-gather-mosaic-reduce-fragmentation) | MOSAIC scope (taxonomy, not protocol) | Press release | 2026-11-25 |
| [Guardrails AI repository](https://github.com/guardrails-ai/guardrails) and [Hub](https://guardrailsai.com/hub) | Framework, validators, server mode without a published verdict schema (related work) | Project repo (primary) | 2026-11-26 |
| [LLM Guard repository](https://github.com/protectai/llm-guard) | Input and output scanners; archived and unmaintained (related work) | Project repo (primary) | 2026-11-26 |
| [Llama Guard 4 model card](https://huggingface.co/meta-llama/Llama-Guard-4-12B) | Safety classifier model and output convention (related work) | Model card (primary) | 2026-11-26 |
| [LlamaFirewall](https://github.com/meta-llama/PurpleLlama/tree/main/LlamaFirewall) | In-process agent security library, no network protocol (related work) | Project repo (primary) | 2026-11-26 |
| [Envoy ext_proc filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/ext_proc_filter) | External HTTP processing over gRPC; closest neutral protocol in shape (related work) | Project docs (primary) | 2026-11-26 |
| [MCP specification: tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) | Tool calls; human-in-the-loop guidance, no verdict message (related work) | Spec (primary) | 2026-11-26 |
| [OpenTelemetry GenAI semantic conventions](https://github.com/open-telemetry/semantic-conventions-genai) | GenAI and MCP telemetry; no guardrail events on overview pages (related work) | Spec repo (primary) | 2026-11-26 |
| [OWASP GenAI Security Project](https://genai.owasp.org/) | Risk lists and guidance, including agentic applications (related work) | Project site (primary) | 2026-11-26 |
| [OWASP Agent Control Standard](https://github.com/GenAI-Security-Project/agent-control-standard) | Agent hook wire specification with allow/deny/modify/ask/defer decisions; v0.1.5; failure posture (related work 9.5) | Project repo (primary) | 2026-11-29 |
| [IETF draft-saha-aadp-03 (AADP)](https://www.ietf.org/archive/id/draft-saha-aadp-03.html) | Per-action authorization contract for agents; fail-closed recommended (related work 9.5) | Internet-Draft (primary) | 2026-11-29 |
| [MCP specification 2026-07-28: tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) | Newer MCP revision; same human-in-the-loop wording (related work) | Spec (primary) | 2026-11-29 |
| [OpenTelemetry GenAI semconv issue #427](https://github.com/open-telemetry/semantic-conventions-genai/issues/427) | Proposed guardrail span and result event (related work) | Spec proposal (primary) | 2026-11-29 |
| [LiteLLM release v1.112.0-rc.1](https://github.com/BerriAI/litellm/releases/tag/v1.112.0-rc.1) | Gray Swan fix for invalid scores treated as clean (findings) | Release notes (primary) | 2026-11-29 |
| [TechCrunch: CrowdStrike to acquire Zscaler](https://techcrunch.com/2026/11/23/crowdstrike-to-acquire-zscaler-for-44-billion/) | Context for the conflict-of-interest risk only; not whitepaper content | News | 2026-11-25 |
