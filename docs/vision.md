# Guardrail Interop Protocol: Vision and Scope (Draft)

> **Archived (November 2026).** Kept as written for the record. The protocol
> work stopped because the
> [OWASP Agent Control Standard](https://github.com/GenAI-Security-Project/agent-control-standard)
> covers the same ground; see the [README](../README.md#why-the-protocol-work-stopped).

*As of 2026-11-25.*

## Summary

An open, vendor-neutral protocol for one exchange: an AI platform asks an
external guardrail "may this prompt, response or tool call proceed?" and gets
back a verdict it can enforce. Today every platform defines its own version of
that call and every guardrail vendor writes an adapter for each one. The project
ships a spec, reference SDKs, adapters for the platforms that exist today and a
conformance kit, so a guardrail written once runs on every platform that speaks
the protocol.

The working name is **Guardrail Interop Protocol (GIP)**; the final name is an
open question. It defines no detection logic: it standardizes the call, not what
the guardrail decides.

## Problem

Guardrail integrations scale as N platforms × M vendors, because no shared
contract exists for the verdict call. Each platform below asks the same question
in a different shape, so each vendor writes and maintains one adapter per
platform.

| Platform | How it calls the guardrail | Auth | Verdict | Failure behavior |
| --- | --- | --- | --- | --- |
| [Claude inference hooks][claude-hooks] | Platform calls vendor on each prompt and tool call | Standard Webhooks signing (HMAC, `whsec_`) | Allow or deny | Admin-set timeout (1–10,000 ms, default 5,000 ms); failure is fail-open or fail-closed by admin choice |
| [Databricks Unity Gateway][dbx-api] | External service policy on model and MCP input, output or both | OAuth client credentials | ALLOW, DENY, ASK (tool calls); enforce or log mode | Fixed 5 s deadline; always fail-closed in enforce mode |
| [AWS Bedrock ApplyGuardrail][bedrock] | Application or gateway calls Bedrock's own guardrail | AWS identity and permissions | NONE or GUARDRAIL_INTERVENED, with masked text and assessments | Not specified; caller decides |
| [LiteLLM Generic Guardrail API][litellm-generic] | Gateway calls guardrail pre-call, during call, post-call or logging-only | API key or static headers | NONE, BLOCKED, GUARDRAIL_INTERVENED (modify) | Configurable timeout and retries; fail-closed by default |
| [Portkey (now Prisma AIRS AI Gateway) webhook guardrail][portkey-byog] | Gateway calls webhook before or after the request | Static headers | Boolean verdict plus optional replacement body | Default 3,000 ms; fail-open on timeout and non-blocking by default |

On the other side, vendors such as [Zscaler AI Guard][zs-aiguard],
[CrowdStrike Falcon AIDR][litellm-aidr] and [Palo Alto Prisma AIRS][prisma] each
expose their own API. The same vendors appear again and again as separate
adapters in LiteLLM, NeMo Guardrails, Portkey and TrueFoundry. Open-source
guardrails do the same: [OpenGuardrails][ogr-repo] ships a dedicated plug-in for
the Higress gateway.

The cost lands in three places: vendors rebuild adapters, platforms review and
maintain each vendor's plug-in, and enterprises get inconsistent behavior on
timeouts, failures and redaction depending on which pair they picked. No
standards body covers this today: [CoSAI's work][cosai] covers agent identity,
model signing and incident response, and the [MOSAIC group][mosaic] maps
terminology across frameworks.

## Vision and goals

Vision: any guardrail works with any AI platform through one contract, the way
OpenTelemetry made any tracer work with any backend.

1. **One verdict contract.** A versioned request and verdict schema that covers
   prompts, responses, tool calls and multi-turn context.
2. **Predictable enforcement.** Timeout, fail-open and fail-closed behavior are
   declared in the protocol, not buried in each adapter's config.
3. **Adopt without waiting.** Adapters translate today's platform formats into
   the protocol, so it is useful before any platform implements it natively.
4. **Provable compliance.** A conformance kit lets any vendor or platform show it
   implements the spec correctly.
5. **Open governance.** Design happens in public proposals, with no single vendor
   controlling the spec.

## Non-goals

These stay out of scope so the project never competes with the vendors it wants
to adopt it.

- **No detectors.** No prompt-injection, PII or toxicity models, and no rules
  shipped as "the default guardrail". The reference server returns canned
  verdicts for testing only.
- **No benchmarks or rankings.** The conformance kit tests protocol behavior,
  never detection quality.
- **No hosted service.** Nothing runs on the project's behalf; everything is a
  library, a spec or a test.
- **No new signing, delivery or telemetry scheme.** These reuse existing
  standards (see [Relationship to existing standards](#relationship-to-existing-standards)).
- **No policy language.** How a vendor decides is its own business; the protocol
  carries only what it decided.

## Who it's for

| Who | Examples | Pain today | What they get |
| --- | --- | --- | --- |
| Guardrail vendors | Zscaler AI Guard, CrowdStrike Falcon AIDR, Prisma AIRS, Lakera, open-source detectors | One adapter per platform | Implement once with the server SDK; adapters cover existing platforms |
| AI platforms | Model providers with hooks, data platforms with AI gateways | Review and maintain each vendor's plug-in | One integration point; vendor list grows without new code |
| Gateways and frameworks | LiteLLM, Portkey, NeMo Guardrails, Envoy-based gateways | A plug-in per vendor, each with its own failure semantics | One generic plug-in that speaks the protocol |
| Enterprise security teams | Teams running several guardrails or switching vendors | Behavior differs by platform and vendor pair | Consistent timeouts, failure modes and audit events; swap vendors by config |

## Design principles

The principles below are argued from the survey and test evidence in
[whitepaper section 6](../whitepaper/sections/06-design-principles.md).

1. **Standardize the call, not the decision.** No detection logic, categories
   or policy language in the protocol.
2. **A small core that already exists, and explicit extensions.** Core verdicts
   are allow, deny with a reason, and modify, for prompts, responses and agent
   tool calls. Everything else is a named, versioned extension both sides agree
   to use. Observe-only is an enforcer mode, not a verdict.
3. **The deadline travels with the request.** The guardrail sees how long the
   enforcer will wait.
4. **Failure handling is declared, not implied.** Each request states whether
   the enforcer will block, proceed, or proceed and record the request as
   unchecked when no valid verdict arrives.
5. **A failure is never a verdict, and an unknown verdict is never an allow.**
6. **Agent actions are first-class,** with tool provenance on every tool call.
7. **Normalize content once, at the edge.** One documented message format;
   adapters translate platform formats into it.
8. **Context is explicit and minimal by default.** The request says how much
   conversation it carries, and the guardrail can ask for more.
9. **Separate the decision from its presentation.** Decision, reason and
   opaque audit evidence are separate fields.
10. **Reuse existing standards for everything that is not the verdict:**
    signing, credentials, async delivery, telemetry, tool descriptions. The
    schema is defined once; HTTP+JSON is the first binding, with gRPC and an
    Envoy external-processing binding later.
11. **Every MUST has a test** in the conformance kit.

## Scope and components

The project ships five pieces; only the spec is normative, and everything else
exists to make it easy to adopt.

```mermaid
flowchart TB
    subgraph Callers["AI platforms (callers)"]
        C1["Claude inference hooks"]
        C2["Databricks Unity Gateway"]
        C3["Gateways: LiteLLM, Portkey"]
    end
    A["Adapters<br/>translate today's hook formats into GIP"]
    CS["Client SDK<br/>for native GIP callers"]
    S["GIP spec<br/>request, verdict, deadline, auth profiles, extensions"]
    SS["Server SDK<br/>vendors and open-source detectors implement GIP once"]
    K["Conformance kit<br/>mock platform, mock guardrail,<br/>a test for every MUST"]
    C1 --> A
    C2 --> A
    C3 --> CS
    A --> S
    CS --> S
    S -- "HTTP+JSON first; gRPC and Envoy later" --> SS
    K -.- CS
    K -.- S
    K -.- SS
```

Calls flow top to bottom: a platform reaches the spec through an adapter or the
client SDK, and a guardrail answers through the server SDK. The conformance kit
tests both sides.

| Component | What it is | First release |
| --- | --- | --- |
| Spec | Request and verdict schema, deadlines, failure modes, auth profiles, extension mechanism, HTTP+JSON binding | v0.1 |
| Server SDK | Library a guardrail embeds to receive GIP calls, verify auth and return verdicts | v0.1 (Go) |
| Client SDK | Library a platform or gateway uses to call any GIP guardrail with deadline and fallback handling | v0.1 (Go) |
| Adapters | Translators from existing platform formats (Claude hooks, Databricks external guardrail, gateway plug-ins) to GIP | 2 in v0.1 |
| Conformance kit | Mock platform, mock guardrail and a test suite runnable in CI | v0.1 (alpha) |

Tool calls and agent actions are part of the v0.1 core. Later extensions:
streaming responses, multimodal content, OpenTelemetry conventions, gRPC and
Envoy bindings.

## Relationship to existing standards

GIP defines only the verdict contract and builds on these for everything else.

| Standard | What GIP takes from it | Where it stops |
| --- | --- | --- |
| [Standard Webhooks][stdwh] | The `webhook-id`, `webhook-timestamp` and `webhook-signature` headers, HMAC-SHA256 and `whsec_` secrets as one auth profile; real webhooks for async events (log-mode verdicts, audit, policy changes) | It is one-way and retries for hours; a 2xx means "received". A verdict call is synchronous, the body is the answer, and retries end at the deadline |
| OAuth 2.0 client credentials, mutual TLS | Two more auth profiles, matching the Databricks style and service-mesh deployments | Auth only; no verdict semantics |
| OpenAI and Anthropic message formats | The shape of messages and roles inside a request, so adapters map fields instead of rewriting them | They carry no verdict concept |
| Model Context Protocol | How tool calls and tool results are described in the tool-call extension | MCP defines the call, not whether it is allowed |
| OpenTelemetry GenAI conventions | Span and attribute names for guardrail decisions, proposed upstream as an extension | Observability only |
| Envoy external processing | A later transport binding so service meshes can call guardrails natively | Transport only |
| [LiteLLM Generic Guardrail API][litellm-generic] (gateway-specific, beta) | The closest prior art: normalized content, tool calls, a modify verdict, explicit fail-open and fail-closed settings, retries. GIP should map to it without loss | Scoped to one gateway (`litellm_*` path and fields); no request signing; failure semantics live in gateway config |

No vendor-neutral standard defines the verdict itself, which is the gap this
project fills. Several platforms and gateways have each defined their own
"generic" guardrail API (Databricks, LiteLLM, Portkey), which is the N×M problem
in its clearest form.

## Governance and releases

Every change to the spec goes through a public, numbered proposal, and code
releases follow the spec's version.

**Proposals (GEPs).** Modeled on Kubernetes KEPs: a markdown file in
[`/proposals`](../proposals/) with motivation, design, alternatives, conformance
tests and a status (provisional, implementable, implemented, withdrawn). A
proposal merges as provisional, and becomes implementable once it has a
reference implementation and passing conformance tests.

**Versioning.**

- Spec: `0.x` while the design settles, with breaking changes allowed between
  minor versions. `1.0` once two independent vendors and two platforms or
  gateways interoperate.
- After `1.0`: additive changes only within a major version; extensions version
  independently.
- SDKs and adapters: semantic versioning, each release stating which spec
  versions it supports.

**Release procedure.**

1. Milestone planned on GitHub with linked proposals and issues.
2. Release candidate tagged; conformance kit run against every SDK and adapter
   in CI.
3. Changelog and migration notes published; signed tags and release artifacts
   with provenance attestations.
4. Announcement with the spec diff.

**Long term.** Once outside maintainers join, move the spec to a neutral home
such as a foundation or a CoSAI or OWASP workstream.

## Roadmap

Five phases, each opened by a gate; no dates yet, since phase 0 depends on the
employer conversation.

| Phase | Work | Gate to enter the next phase |
| --- | --- | --- |
| 0 Prepare | Employer sign-off; name and license; private repo and proposal template | **Written approval** |
| 1 Whitepaper | Problem and survey; taxonomy of how platforms differ; publish, get feedback | Paper published |
| 2 Spec v0.1 | Core verdict schema over HTTP; HMAC and OAuth; Go SDKs and mocks; 2 adapters | Adapters pass conformance |
| 3 Extend v0.x | Python and TypeScript SDKs; tool calls and streaming; OTel conventions; more adapters | 2 independent implementations |
| 4 v1.0 | Stable core; outside maintainers; neutral home | n/a |

The whitepaper comes before the spec so its feedback shapes v0.1. Each phase is
a GitHub milestone with its own proposals and release.

## Success measures

Adoption by parties other than the author is the measure that matters; stars and
downloads are secondary.

| Measure | By v0.1 | By v1.0 |
| --- | --- | --- |
| Independent guardrail implementations passing conformance | 1 (reference mock) | 2 or more, from different vendors or OSS projects |
| Platforms or gateways speaking the protocol (native or via adapter) | 2 adapters | 4 or more, at least 1 native |
| Outside maintainers with merge rights | 0 | 2 or more, from different organizations |
| Accepted proposals written by non-maintainers | 0 | 3 or more |
| Whitepaper citations or conference talks | Whitepaper published | 1 or more external citation or talk |

## Risks

The employer conflict is the gating risk: nothing goes public until it is
resolved in writing.

| Risk | Why it matters | Mitigation |
| --- | --- | --- |
| Employer conflict of interest | The author leads the platform team for Zscaler AI Guard, a guardrail vendor; [CrowdStrike agreed to acquire Zscaler][cs-zs] on Nov 23, 2026 and sells its own guardrail product. The work relates directly to the employer's business | Written approval before any public commit; ideally employer-sponsored open source. Public sources only, no internal knowledge, no deal-related content. Affiliation disclosed |
| Seen as one vendor's standard | Rival vendors won't adopt a spec they see as Zscaler's or CrowdStrike's | Neutral name and branding, open governance, early outreach to several vendors, later move to a neutral home |
| A platform ships its own de facto standard first | A large platform's hook format could become the default | Adapters make GIP useful on top of any format; treat a strong platform format as input to the spec |
| Scope creep into detection or policy | Turns the project into a competitor and loses vendor goodwill | Non-goals enforced in proposal review |
| Name confusion | "OpenGuardrails" is an existing open-source guardrail product | Avoid "open guardrails" in any name; trademark and package-name check before choosing |
| Solo maintainer burnout | Long-term projects stall without help | Small milestones, good first issues around adapters, recruit co-maintainers before v1.0 |
| Latency or overhead objections | Platforms won't add a hop that costs time | Keep the core minimal; publish overhead measurements from the conformance kit |

## Open questions

These need a decision before the whitepaper outline is final; the ones marked
(WP) shape what the paper argues. Each becomes a GitHub issue.

### Project

- [ ] Final name, checked for trademark and package-name clashes (GIP is a
      placeholder; avoid anything with "open guardrails")
- [ ] Employer path: personal project with written approval, or
      employer-sponsored open source
- [ ] License: Apache 2.0 for code and a permissive license for the spec text,
      or one license for both
- [ ] First SDK language: Go only, or Go and Python together
- [ ] Which two adapters ship in v0.1 (candidates: Claude inference hooks,
      Databricks external guardrail, LiteLLM generic guardrail)

### Protocol

- [ ] (WP) Verdict set in the core: allow, deny and modify only (observe-only is
      an enforcer mode), or also "escalate to a human"
- [ ] (WP) Agent-specific verdicts: "ask the user" as distinct from "unsafe", and
      a structured reason the agent can act on to try something else (seen in
      OpenGuardrails' agent gateway)
- [x] (WP) Tool calls and agent actions: **decided 2026-11-25, core from
      v0.1.** Agent tool calls are where guardrail products are heading, and
      retrofitting them later would break the core schema
- [ ] (WP) Who decides fail-open or fail-closed: the caller only, or the guardrail
      can request one
- [ ] Compatibility with LiteLLM's Generic Guardrail API: should GIP's core be a
      superset that a LiteLLM adapter maps to without loss, and is it worth
      inviting LiteLLM maintainers to review early drafts?
- [ ] (WP) Conversation context: latest turn by default with a request for more,
      or always the full history
- [ ] (WP) Streaming responses: in the core, or an extension for v0.2
- [ ] (WP) Privacy: what the protocol says about data retention and redaction by
      the guardrail

### Whitepaper

- [x] (WP) Scope: **decided 2026-11-25, problem, survey, taxonomy and design
      principles, plus a short protocol sketch** and a call for collaborators.
      The full spec stays out of the paper so feedback can shape it
- [x] (WP) Venue: **decided 2026-11-25, arXiv (cs.CR) for a citable version,
      the paper in this repo, and a blog post.** Submit to the OWASP GenAI
      Security Project or CoSAI afterwards
- [x] (WP) Measurements: **decided 2026-11-25, public docs plus small
      reproducible tests** of open-source gateways against a mock guardrail
      (timeouts, fail-open and fail-closed). No commercial guardrail services
      are tested, to stay clear of benchmarking vendors

## Sources

See [whitepaper/sources.md](../whitepaper/sources.md) for the full list with
access dates.

[claude-hooks]: https://platform.claude.com/docs/en/manage-claude/inference-hooks-endpoint
[dbx-api]: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies/external-policy-api
[litellm-generic]: https://docs.litellm.ai/docs/adding_provider/generic_guardrail_api
[portkey-byog]: https://portkey.ai/docs/integrations/guardrails/bring-your-own-guardrails
[bedrock]: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html
[zs-aiguard]: https://www.zscaler.com/products-and-solutions/ai-guard-for-apps
[litellm-aidr]: https://docs.litellm.ai/docs/proxy/guardrails/crowdstrike_aidr
[prisma]: https://docs.paloaltonetworks.com/prisma-airs/ai-gateway/ai-gateway-guardrails
[ogr-repo]: https://github.com/openguardrails/openguardrails
[cosai]: https://www.coalitionforsecureai.org/cosai-year-2-the-future-of-agentic-security/
[mosaic]: https://www.sans.org/press/announcements/global-ai-security-standard-organizations-gather-mosaic-reduce-fragmentation
[stdwh]: https://raw.githubusercontent.com/standard-webhooks/standard-webhooks/main/spec/standard-webhooks.md
[cs-zs]: https://techcrunch.com/2026/11/23/crowdstrike-to-acquire-zscaler-for-44-billion/
