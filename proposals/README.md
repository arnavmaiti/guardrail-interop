# Proposals (GEPs)

Every change to the spec goes through a numbered proposal. The process is
modeled on Kubernetes Enhancement Proposals.

## How to propose a change

1. Open a GitHub issue describing the problem, labeled `kind/proposal`.
2. Copy [0000-template.md](0000-template.md) to `NNNN-short-title.md`, using the
   next free number.
3. Open a pull request. Discussion happens on the pull request.

## Statuses

| Status | Meaning |
| --- | --- |
| provisional | Merged for discussion; the direction is agreed, details may change |
| implementable | Has a reference implementation and passing conformance tests |
| implemented | Part of a released spec version |
| withdrawn | Abandoned or superseded; kept for the record |

A proposal moves from provisional to implementable only when its conformance
tests pass against a reference implementation.

## Rules every proposal must follow

- It must not add detection logic, policy language or vendor ranking (see the
  non-goals in [docs/vision.md](../docs/vision.md#non-goals)).
- It must say how parties on older versions degrade safely.
- Every claim about an existing platform or vendor cites a public source.
