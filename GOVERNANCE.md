# Governance

## Current state

The project is in phase 0 and has a single maintainer. This document describes
how decisions are made now and how that changes as others join.

## Maintainers

| Name | GitHub | Affiliation |
| --- | --- | --- |
| Arnav Maiti | @arnavmaiti | Works at Zscaler; contributions are personal and do not represent the employer |

New maintainers are nominated by an existing maintainer after sustained
contributions, and added when no other maintainer objects within 7 days. The
goal before v1.0 is at least two maintainers from different organizations, and
no single organization holding a majority after that.

## Decisions

- **Spec changes** go through a proposal (see [proposals/](proposals/README.md))
  and need approval from a maintainer who is not the author, once there is more
  than one maintainer.
- **Everything else** (SDKs, adapters, docs) is decided by pull request review.
- **Disputes** are settled by lazy consensus among maintainers; if that fails,
  by majority vote of maintainers.

## Hard rules

These come from the project's non-goals and cannot be changed by a normal
proposal:

1. The project ships no detection models, rules or default guardrail.
2. The project does not benchmark or rank vendors.
3. The project does not run a hosted service.
4. Every claim about a platform or vendor cites a public source.
5. No contributor may submit an employer's confidential information.

## Neutral home

Once there are outside maintainers, the project intends to move to a neutral
organization, such as a foundation or a CoSAI or OWASP workstream.
