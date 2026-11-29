# guardrail-interop

> **Archived experiment (November 2026). Work has stopped.**
>
> This repository records an experiment in designing a vendor-neutral protocol
> for AI platforms to call external guardrails. It is **not a standard** and
> should not be implemented as one. The protocol work stopped once it became
> clear that the
> [OWASP Agent Control Standard (ACS)](https://github.com/GenAI-Security-Project/agent-control-standard)
> already covers the same ground with broader support; for an active effort in
> this space, look there.
>
> All rights reserved (see [LICENSE](LICENSE)). If you want to reuse or take
> over any part of this work, contact the author first.

## Read the whitepaper

**[The N×M Guardrail Problem: Toward an Interoperable Verdict Protocol for AI Platforms (PDF)](whitepaper/guardrail-interop-whitepaper.pdf)**

The paper surveys how seven platforms, gateways and frameworks call external
runtime guardrails, from their primary documentation; condenses the
differences into a taxonomy; tests two open-source gateways under guardrail
failure; and derives design principles and a protocol sketch. Its Markdown
sources are in [`whitepaper/`](whitepaper/), and it can be rebuilt with
[`whitepaper/build/`](whitepaper/build/README.md).

## What is still useful here

| Part | What it is |
| --- | --- |
| [Survey](whitepaper/survey/README.md) | How Claude inference hooks, Databricks external service policies, AWS Bedrock `ApplyGuardrail`, LiteLLM, Portkey, NeMo Guardrails and OpenGuardrails call guardrails, with every claim sourced (as of 2026-11-25) |
| [Taxonomy](whitepaper/sections/04-taxonomy.md) | One comparison of call direction, verdicts, context, auth, deadlines, failure behavior and streaming |
| [Gateway tests](whitepaper/experiments/README.md) | A reproducible Go and Docker test bed showing that, with default settings, the same guardrail failures were blocked by one gateway and passed by the other |
| [Design principles](whitepaper/sections/06-design-principles.md) | Eleven principles for guardrail calls, each tied to that evidence |
| [Findings](findings/README.md) | Behavior observed in other projects that we intend to raise with their maintainers |

## Why the protocol work stopped

The project set out to define the contract between a party that enforces a
verdict and a guardrail that decides it. By late November 2026 the OWASP GenAI
Security Project's Agent Control Standard defined a wire specification for the
same exchange (allow, deny, modify, ask and defer decisions over agent hooks),
with reference implementations and a growing community, and an IETF
individual draft
([AADP](https://www.ietf.org/archive/id/draft-saha-aadp-03.html)) covered
per-action authorization for agents. A separate protocol would have added to
the fragmentation the paper argues against.

The draft schemas and the first proposal are kept for the record, marked
withdrawn: [`spec/`](spec/README.md) and
[GEP-0001](proposals/0001-core-verdict-exchange.md).

## Repository layout

| Path | Contents |
| --- | --- |
| [`whitepaper/`](whitepaper/) | The paper's sources, survey (Appendix A), test bed (Appendix B), build and the [PDF](whitepaper/guardrail-interop-whitepaper.pdf) |
| [`docs/vision.md`](docs/vision.md) | The original vision and scope, kept as written |
| [`spec/`](spec/README.md) | Withdrawn v0.1 draft JSON Schemas and examples |
| [`proposals/`](proposals/) | The proposal template and the withdrawn GEP-0001 |
| [`findings/`](findings/README.md) | Observations to raise with other projects' maintainers |

The `sdk/`, `adapters/`, `conformance/` and `examples/` folders were placeholders
for later phases that were never built.

## License

All rights reserved. See [LICENSE](LICENSE).
