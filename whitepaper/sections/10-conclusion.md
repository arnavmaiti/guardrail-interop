# 10. Conclusion and call for collaborators

Platforms, gateways and frameworks have each opened a door for external
guardrails, and each door is a different shape. The seven mechanisms surveyed
agree on allow and deny, and mostly on modify, but not on authentication,
deadlines, how much of the conversation a guardrail sees, or what happens when
a guardrail fails, and the same vendors are integrated again and again
(section 3.7). Section 5 showed that the differences are not cosmetic.

The fix this paper proposes is deliberately narrow: standardize the call, not
the decision. A small contract in which every request carries its deadline and
its failure behavior, every verdict is explicit, and anything unknown is a
failure rather than an allow would let a guardrail be written once and run
everywhere, and would let operators know what happens when it fails. Section 7
sketches what that contract could look like; section 8 lists what it does not
yet settle.

## What we ask

- **Platforms with guardrail hooks:** review the sketch against your hook, tell
  us where it would not fit, and consider publishing your deadline and failure
  semantics in the request itself.
- **Gateway and framework maintainers:** tell us whether your existing generic
  guardrail API could map to the sketch without loss, and where it could not.
- **Guardrail vendors and open-source guardrail projects:** tell us which
  fields you need that the sketch lacks, and which you would never use.
- **Security and platform teams:** tell us which failure behaviors you need to
  be able to rely on, and which of the open questions in section 8 matter most
  to you.

## Where to take part

The survey, the test bed, the results and this paper live in the project
repository, together with a proposal process for changing the protocol. Each
open question in section 8 will be tracked as an issue when the repository
opens. Proposals, corrections to the
survey and new test cases are all welcome; the project's goal is a neutral home
for the protocol once it has maintainers from more than one organization.
