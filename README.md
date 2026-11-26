# guardrail-interop

> **Status: pre-0.1, private draft.** Nothing here is stable, endorsed by any
> vendor, or ready to implement. See [Roadmap](#roadmap).

An open, vendor-neutral protocol for one exchange: an AI platform asks an
external guardrail *"may this prompt, response or tool call proceed?"* and gets
back a verdict it can enforce.

The protocol's working name is **Guardrail Interop Protocol (GIP)**. The final
name is still undecided.

## The problem

Every AI platform defines its own way to call an external guardrail, and every
guardrail vendor writes one adapter per platform. Integrations grow as
**N platforms × M vendors**, and each pairing behaves differently on timeouts,
failure handling, redaction and context.

| Platform | How it calls a guardrail today |
| --- | --- |
| Claude inference hooks | Signed callback per prompt and tool call (Standard Webhooks signing), allow/deny, admin-set timeout and fail-open or fail-closed |
| Databricks Unity Gateway | External service policy on model and MCP input/output, OAuth client credentials, fixed 5 s deadline, always fail-closed |
| AWS Bedrock | `ApplyGuardrail` API called by the app or gateway; returns intervene or not, plus masked text; caller enforces |
| LiteLLM, Portkey (now Prisma AIRS AI Gateway), NeMo Guardrails | A plug-in per vendor, plus each gateway's own "generic" guardrail API, with opposite failure defaults |

No standards body defines this contract today. See [docs/vision.md](docs/vision.md)
for the full problem statement and sources.

## What this project is

- **A spec:** request and verdict schema, deadlines, fail-open and fail-closed
  semantics, auth profiles and an extension mechanism.
- **Reference SDKs:** a server SDK for guardrails and a client SDK for platforms
  and gateways.
- **Adapters:** translators from today's platform formats into GIP, so it is
  useful before anyone adopts it natively.
- **A conformance kit:** mock platform, mock guardrail and a test suite.

## What this project is not

- Not a guardrail. It ships **no detection models or rules**.
- Not a benchmark or a ranking of vendors.
- Not a hosted service.
- Not a new signing, delivery or telemetry scheme. It reuses Standard Webhooks,
  OAuth 2.0, mTLS, OpenTelemetry and MCP where they fit.

## Repository layout

| Path | Contents |
| --- | --- |
| [`docs/vision.md`](docs/vision.md) | Vision, scope, principles, risks and open questions |
| [`docs/design/`](docs/design/) | Design docs, one per topic |
| [`whitepaper/`](whitepaper/) | The whitepaper outline, draft and source list |
| [`proposals/`](proposals/) | Numbered proposals (GEPs) for every spec change |
| [`spec/`](spec/) | The normative spec (starts in phase 2) |
| [`sdk/`](sdk/) | Reference SDKs |
| [`adapters/`](adapters/) | Platform adapters |
| [`conformance/`](conformance/) | Conformance kit |
| [`examples/`](examples/) | End-to-end examples |

## Roadmap

| Phase | Focus | Gate to move on |
| --- | --- | --- |
| 0 Prepare | Employer sign-off, name, license, repo skeleton | Written approval |
| 1 Whitepaper | Problem, survey, taxonomy; publish for feedback | Paper published |
| 2 Spec v0.1 | Core verdict schema over HTTP, HMAC and OAuth, Go SDKs, mocks, 2 adapters | Adapters pass conformance |
| 3 Extend v0.x | Python and TypeScript SDKs, tool calls, streaming, OTel, more adapters | 2 independent implementations |
| 4 v1.0 | Stable core, outside maintainers, neutral home | n/a |

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md). The most important rule: **public
sources only, and cite everything.**

## License

Not yet decided. See [LICENSE](LICENSE).
