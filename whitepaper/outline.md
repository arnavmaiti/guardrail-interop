# Whitepaper outline

**Working title:** *The N×M Guardrail Problem: Toward an Interoperable Verdict
Protocol for AI Platforms*

**Status:** archived (2026-11-29). The paper was fully drafted, reviewed and
built; see the [PDF](guardrail-interop-whitepaper.pdf) and the archive note in
the [README](../README.md#why-the-protocol-work-stopped).

## Draft files

| Section | File |
| --- | --- |
| Front matter and abstract | [sections/00-front-matter.md](sections/00-front-matter.md) |
| 1 Introduction | [sections/01-introduction.md](sections/01-introduction.md) |
| 2 Background | [sections/02-background.md](sections/02-background.md) |
| 3 Survey (condensed) | [sections/03-survey.md](sections/03-survey.md) |
| 4 Taxonomy | [sections/04-taxonomy.md](sections/04-taxonomy.md) |
| 5 Gateway tests | [sections/05-gateway-tests.md](sections/05-gateway-tests.md) |
| 6 Design principles | [sections/06-design-principles.md](sections/06-design-principles.md) |
| 7 Protocol sketch | [sections/07-protocol-sketch.md](sections/07-protocol-sketch.md) |
| 8 Open design questions | [sections/08-open-design-questions.md](sections/08-open-design-questions.md) |
| 9 Related work | [sections/09-related-work.md](sections/09-related-work.md) |
| 10 Conclusion | [sections/10-conclusion.md](sections/10-conclusion.md) |
| Appendix A Full survey entries | [survey/](survey/README.md) |
| Appendix B Test bed and full results | [experiments/](experiments/README.md) |

## Decisions this outline follows

| Decision | Choice |
| --- | --- |
| Scope | Problem, survey, taxonomy, design principles, short protocol sketch, call for collaborators. No full spec |
| Venue | arXiv (cs.CR), this repo, and a blog post; OWASP GenAI or CoSAI submission afterwards |
| Evidence | Public docs, plus small reproducible tests of open-source gateways against a mock guardrail. No commercial guardrail services tested |
| Tool calls | Treated as core, alongside prompts and responses |

## Ground rules

- Every claim about a platform or vendor cites a public source in
  [sources.md](sources.md). Vendor marketing is never the only source for a
  technical claim.
- Interoperability framing. The paper describes differences; it never ranks
  vendors or judges detection quality.
- Author affiliation disclosed; views are the author's own.
- Target length: 10–14 pages plus appendices.

## Sections

### Abstract (~200 words)

The integration problem, the survey, the main finding (behavior differs in ways
that matter for security), and the proposal for a shared verdict contract.

### 1. Introduction

- AI platforms now let customers plug in external guardrails: model-provider
  hooks, data-platform AI gateways, open-source gateways and agent frameworks.
- Each defines its own call; each vendor writes one adapter per platform.
- Contributions:
    1. A survey of how today's platforms call external guardrails.
    2. A taxonomy of the dimensions on which they differ.
    3. Small reproducible tests showing those differences change security
       outcomes (for example, silent fail-open on timeout).
    4. Design principles and a sketch of a vendor-neutral verdict protocol.

### 2. Background

- What a runtime guardrail is, and what it is not (training-time safety, model
  alignment, offline red teaming).
- Where guardrails sit: inline proxy, platform callback, gateway side-call,
  in-process library.
- Agents change the picture: tool calls and actions, not only text.

### 3. Survey of current integration mechanisms

One subsection per mechanism, same template each time: who calls whom, payload,
verdict, auth, deadline, failure behavior, context sent, tool-call support.

- 3.1 Model-provider hooks: Claude inference hooks.
- 3.2 Data-platform AI gateways: Databricks Unity AI Gateway external
  guardrails.
- 3.3 Cloud guardrail APIs: AWS Bedrock `ApplyGuardrail`.
- 3.4 Open-source gateways: LiteLLM, Portkey.
- 3.5 Guardrail frameworks: NeMo Guardrails.
- 3.6 Agent-focused guardrails: OpenGuardrails' local agent gateway.
- 3.7 The vendor side: how guardrail vendors appear as repeated per-platform
  adapters (counts from public adapter catalogs).

Open research tasks: add Azure AI Content Safety, Google Model Armor and Envoy
AI Gateway if their public docs describe an external-guardrail call; confirm
each row against current docs.

### 4. Taxonomy of differences

A single comparison table, then one short subsection per dimension:

| Dimension | Values seen |
| --- | --- |
| Call direction | Platform calls guardrail; gateway calls guardrail; app calls guardrail |
| Phase | Input, output, both; tool call; tool result |
| Verdict vocabulary | Allow/deny; intervene with assessments; modify/redact; log-only |
| Context | Latest turn; full history; configurable |
| Auth | HMAC request signing; OAuth client credentials; cloud IAM; static API key |
| Deadline | Platform-set timeout; none declared |
| Failure mode | Fail-open; fail-closed; configurable; undocumented |
| Streaming | Not supported; buffered; chunked |
| Agent actions | Not covered; covered by separate product |

Drafted in [sections/04-taxonomy.md](sections/04-taxonomy.md) from the completed survey; the table above was the planning sketch.

### 5. Why the differences matter: small reproducible tests

- **Setup:** a mock guardrail that can answer allow, deny, modify, a slow
  response past the deadline, a malformed response, and an HTTP error.
- **Subjects:** open-source gateways only (LiteLLM first; others if time
  allows), default configuration, then documented options.
- **Questions:**
    1. What happens when the guardrail is slower than the deadline?
    2. What happens on an error or malformed verdict?
    3. Is a modify or redact verdict applied, ignored or rejected?
    4. Is the failure visible in logs or to the user?
- **Output:** a behavior matrix, plus the scripts in `/whitepaper/experiments`
  so anyone can rerun them.
- **Threat angle:** an attacker who can slow the guardrail (for example with
  very long inputs) may force a fail-open path.

Drafted in [sections/05-gateway-tests.md](sections/05-gateway-tests.md), with the
test bed in [experiments/](experiments/README.md).

### 6. Design principles for an interoperable verdict protocol

Eleven principles, each tied to a finding in sections 3–5. Drafted in
[sections/06-design-principles.md](sections/06-design-principles.md); the
summary list in [docs/vision.md](../docs/vision.md#design-principles) follows it.

### 7. Protocol sketch

Two pages at most. Request and verdict shape (prompts, responses and tool
calls), declared deadline and failure mode, auth profiles (Standard Webhooks
signing, OAuth client credentials, mTLS), extension negotiation. One worked
example. Explicitly labeled as a starting point, not a spec.

Drafted in [sections/07-protocol-sketch.md](sections/07-protocol-sketch.md).

### 8. Open design questions

The remaining open questions, framed for reviewers:

- Verdict set: is "escalate to a human" or "ask the user" a core verdict?
- Structured reasons an agent can act on after a refusal.
- Who chooses fail-open or fail-closed: caller only, or can the guardrail
  request one?
- Context: latest turn by default, or full history?
- Streaming responses: core or extension?
- Privacy: retention and redaction obligations on the guardrail.

Drafted in [sections/08-open-design-questions.md](sections/08-open-design-questions.md),
split into positions the sketch takes (to be tested) and questions it leaves
open, plus several more raised by the survey.

### 9. Related work

Guardrail frameworks and models (NeMo Guardrails, Guardrails AI, LLM Guard,
Llama Guard, OpenGuardrails); AI security standards work (CoSAI, OWASP GenAI
Security Project, MOSAIC); adjacent protocols (Standard Webhooks, MCP,
OpenTelemetry GenAI conventions, Envoy external processing). Why none of them
defines the verdict contract.

### 10. Conclusion and call for collaborators

What we ask of platforms, vendors and gateway maintainers; link to the repo and
the proposal process.

### Appendices

- A. Per-mechanism detail tables with source links and access dates.
- B. Test harness description and full results.
- C. Glossary.

## Work plan

Each step is its own pull request.

1. Section 3 survey, one mechanism per PR, sources added to
   [sources.md](sources.md).
2. Section 4 taxonomy table, filled from section 3.
3. Mock guardrail and test scripts in `whitepaper/experiments/`; section 5.
4. Sections 6–8, drawn from `docs/vision.md`.
5. Sections 1, 2, 9, 10 and the abstract last.
6. Review pass, then LaTeX or Pandoc build for arXiv.
