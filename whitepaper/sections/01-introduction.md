# 1. Introduction

Organizations that deploy AI models increasingly want an independent check on
what goes in and what comes out: a **runtime guardrail** that inspects a
prompt, a model response or an agent's tool call and says whether it may
proceed. Platforms have responded by opening the door to external guardrails.
Model providers offer hooks that call a customer's security service before
inference (section 3.1); data platforms let a customer attach a vendor's
guardrail to every governed model and tool (section 3.2); open-source gateways
and frameworks ship dozens of guardrail integrations (sections 3.4, 3.5).

Each of these doors is a different shape. Every platform defines its own
request format, its own verdict vocabulary, its own authentication, its own
deadline and its own answer to the question that matters most for security:
**what happens when the guardrail does not answer?** Every guardrail vendor
therefore writes and maintains one integration per platform. In four public
catalogs alone, the 25 guardrail vendors listed in two or more of them account
for **64 separate integrations** (section 3.7). That is an N×M problem, and
like other N×M problems in infrastructure, it is solved by a shared contract
rather than by more adapters.

The cost is not only engineering effort. Because each integration encodes its
own failure behavior, the same guardrail can protect a request in one
deployment and let it through in another. Section 5 tests this behind two
open-source gateways.

This paper proposes such a contract. We call it the **Guardrail Interop
Protocol (GIP)**, a working name; section 7 sketches it, and a **conformance
kit** (a set of tests any implementation can run) would check that enforcers
and guardrails behave as it requires.

## Contributions

1. **A survey** of how seven current mechanisms let a platform, gateway or
   framework call an external guardrail, written from each one's primary
   documentation (section 3), and a count of how often the same vendors are
   integrated again and again (section 3.7).
2. **A taxonomy** of the dimensions on which these mechanisms differ: call
   direction, phase, verdict vocabulary, context, authentication, deadline,
   failure behavior, streaming and forward compatibility (section 4).
3. **Reproducible tests** of two open-source gateways under guardrail failure,
   with all code and results published (section 5).
4. **Eleven design principles** for an interoperable verdict protocol, each
   tied to that evidence (section 6), a **sketch** of such a protocol
   (section 7), and the **open questions** it leaves for reviewers (section 8).

## Scope

This paper is about the **call** between a party that enforces a verdict and a
party that decides it. It does not evaluate detection quality, compare or rank
guardrail vendors, or propose a policy language. All descriptions of platforms
and products come from public documentation, cited as of the date read, and
products change quickly; where this paper describes a product, it describes the
documented behavior on that date.

## Organization

Section 2 introduces runtime guardrails and the roles involved. Section 3
surveys current integration mechanisms and section 4 condenses them into a
taxonomy. Section 5 tests how two gateways behave when a guardrail fails.
Section 6 draws design principles from that evidence, section 7 sketches a
protocol and section 8 lists open questions. Section 9 covers related work and
section 10 concludes with a call for collaborators.
