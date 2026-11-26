# 2. Background

## 2.1 Runtime guardrails

In this paper, a **runtime guardrail** is a check that runs while an AI system
is serving a request. It inspects content at a defined point (a prompt before
it reaches the model, a response before it reaches the user, or an agent's tool
call before it runs) and returns a decision about whether that content may
proceed, possibly in modified form.

Runtime guardrails are distinct from controls that act at other times:

- **Training-time safety and alignment** shape how a model behaves; a runtime
  guardrail checks individual requests regardless of the model.
- **Offline evaluation and red teaming** test a system before or between
  deployments; a runtime guardrail acts on live traffic.
- **Access control** decides who may use a system; a runtime guardrail decides
  whether a particular piece of content or action may pass.

What a guardrail looks for (prompt injection, sensitive data, harmful content,
unsafe tool use) and how it decides are out of scope for this paper.

## 2.2 Two roles: enforcer and guardrail

Every mechanism surveyed involves two roles, even when one product plays both:

- The **enforcer** holds the request and acts on the decision: it blocks,
  proceeds or applies a modification. Examples are a model provider's hook
  (section 3.1), a data platform's gateway (section 3.2) and an open-source AI
  gateway (section 3.4).
- The **guardrail** inspects the content and returns the decision.

The interface between these two roles is what this paper is about. When the two
roles are built by different organizations, which is the common case once
customers choose their own guardrail vendor, that interface is an integration
someone has to build and maintain.

## 2.3 Where guardrails sit

The survey finds four placements (section 4.1):

| Placement | Who calls whom | Example |
| --- | --- | --- |
| Platform callback | The platform calls out to the customer's guardrail | Claude inference hooks, Databricks external service policies |
| Gateway side-call | A gateway between application and model calls the guardrail | LiteLLM, Portkey |
| Guardrail as a service | The application calls a guardrail API and enforces the answer itself | AWS Bedrock `ApplyGuardrail` |
| In-process or inline | The guardrail runs inside the application, or is itself the proxy | NeMo Guardrails, OpenGuardrails' agent gateway |

A guardrail vendor that wants to reach customers in all four placements has to
integrate with each platform, gateway and framework separately.

## 2.4 Agents change the picture

Early guardrails checked text: a prompt in, a response out. AI agents also act.
They call tools, run commands, read and write files and call other services,
for example through Model Context Protocol (MCP) servers, which two of the
surveyed mechanisms already cover (sections 3.1 and 3.2). A guardrail for an agent has to decide
whether an **action** may run, which raises questions text checks do not: who
provides the tool, whether its origin is verified, whether a safe action still
needs a person's approval, and how to explain a refusal so the agent can choose
a different course. Five of the seven mechanisms surveyed already check tool
calls (section 4.2), and two independently added an "ask the user" outcome for
them (section 4.3).

## 2.5 Fail-open and fail-closed

Any enforcer that waits on an external guardrail must decide what to do when no
usable answer arrives in time. **Fail-closed** blocks the request, protecting
against unchecked content at the cost of availability. **Fail-open** lets it
through, protecting availability at the cost of letting unchecked content pass.
Neither is always right; the problem this paper documents is that the choice is
made differently, under different names and with different defaults, in every
mechanism, and is invisible to the guardrail (sections 4.7 and 5).
