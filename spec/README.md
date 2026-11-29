# Spec

> **Status: withdrawn (November 2026).** This v0.1 draft is kept for the record
> and should not be implemented. The
> [OWASP Agent Control Standard](https://github.com/GenAI-Security-Project/agent-control-standard)
> covers the same exchange; see the
> [README](../README.md#why-the-protocol-work-stopped).

The Guardrail Interop Protocol (GIP) defines how an enforcer (a platform hook,
gateway or inline proxy) asks an external guardrail for a verdict, and what
comes back. The design decisions and their rationale are in
[GEP-0001](../proposals/0001-core-verdict-exchange.md); the background is in the
whitepaper ([sections 6 and 7](../whitepaper/sections/06-design-principles.md)).

## Layout

| Path | Contents |
| --- | --- |
| [`schema/v0.1/`](schema/v0.1/) | JSON Schemas (draft 2020-12): discovery document, check request, verdict, and shared definitions |
| [`examples/v0.1/valid/`](examples/v0.1/valid/) | Messages that must validate |
| [`examples/v0.1/invalid/`](examples/v0.1/invalid/) | Messages that must not validate, each breaking one rule |
| [`tools/`](tools/) | The validator CI runs |

## Validate locally

Requires Node.js 22.

```bash
cd spec/tools && npm ci && npm run validate
```

The validator checks every example, and every JSON example in whitepaper
section 7, so the paper and the schemas cannot drift apart.
