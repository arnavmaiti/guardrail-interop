# The N×M Guardrail Problem: Toward an Interoperable Verdict Protocol for AI Platforms

**Author:** Arnav Maiti

**Status:** archived experiment, November 2026.

> **Status: archived experiment, November 2026.** This paper records an
> experiment; work on the protocol it proposes has stopped and it is not a
> standard. After it was drafted, a recheck of sources found that the
> [OWASP Agent Control Standard](https://github.com/GenAI-Security-Project/agent-control-standard)
> already defines a vendor-neutral wire contract for this kind of exchange, so
> the paper's claim that none exists no longer holds (see section 9.5). The
> survey, taxonomy and test results stand as of their stated dates.

<!-- two separate notes -->

> **Affiliation and disclosure.** The
> author works at Zscaler on its AI Guard product; CrowdStrike announced an
> agreement to acquire Zscaler on 2026-11-23. Both companies' guardrail products
> appear in this paper. The paper is written in a personal capacity, uses only
> public sources, and does not represent the views of Zscaler, CrowdStrike or
> any other organization.

## Abstract

AI platforms increasingly let customers attach external runtime guardrails
that approve, block or modify prompts, responses and agent tool calls. Each
platform, gateway and framework defines its own way to call a guardrail, so
every guardrail vendor integrates with each one separately: in four public
catalogs, the 25 vendors listed in two or more of them account for 64 separate
integrations. We survey seven integration mechanisms from their primary
documentation. They agree on allow and deny, and mostly on modify, but differ
widely in authentication, deadlines, the amount of conversation sent and, above
all, the behavior when a guardrail fails; none tells the guardrail how long it
has or what will happen if it does not answer. Reproducible tests of two
open-source gateways show the consequences: with default settings, the same
guardrail errors (timeouts, HTTP errors, malformed answers, an unreachable
endpoint) were blocked by one gateway and passed by the other, and a verdict
neither gateway recognized was treated as an allow by both. From this evidence we derive eleven
design principles for a vendor-neutral verdict protocol, sketch a protocol in
which every request declares its deadline and failure behavior and anything
unknown is a failure rather than an allow, and list the open questions for
platforms, gateways, guardrail vendors and security teams to resolve together.

*Written 2026-11-26; status note added 2026-11-29.*
