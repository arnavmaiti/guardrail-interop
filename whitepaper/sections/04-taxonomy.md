# 4. Taxonomy of differences

As of 2026-11-25. This section condenses the survey (section 3) into one
comparison. Every cell comes from a survey entry, which carries the primary
sources; nothing here is new evidence.

Mechanisms compared:

| Short name | Mechanism | Survey entry |
| --- | --- | --- |
| Claude | Claude inference hooks | [3.1](../survey/3.1-claude-inference-hooks.md) |
| Databricks | Databricks external service policies | [3.2](../survey/3.2-databricks-external-service-policies.md) |
| Bedrock | AWS Bedrock `ApplyGuardrail` | [3.3](../survey/3.3-aws-bedrock-applyguardrail.md) |
| LiteLLM | LiteLLM Generic Guardrail API | [3.4](../survey/3.4-open-source-gateways.md) |
| Portkey | Portkey webhook guardrail | [3.4](../survey/3.4-open-source-gateways.md) |
| NeMo | NVIDIA NeMo Guardrails | [3.5](../survey/3.5-nemo-guardrails.md) |
| OpenGuardrails | OpenGuardrails agent gateway | [3.6](../survey/3.6-openguardrails-agent-gateway.md) |

## The comparison

### Shape of the call

| Mechanism | Call direction | Phases | What is sent | Verdicts |
| --- | --- | --- | --- | --- |
| Claude | Platform → guardrail | Prompt (pre-inference); tool call | Full transcript, Anthropic-defined format | allow, deny |
| Databricks | Platform → guardrail | Model input, model output; MCP tool call, tool result | Caller's native body in one of 10 API formats | ALLOW, DENY, ASK (tool calls) |
| Bedrock | App or gateway → guardrail service | INPUT, OUTPUT | Text or image blocks, no roles | NONE, GUARDRAIL_INTERVENED (+ masked text) |
| LiteLLM | Gateway → guardrail | Pre-call, during call, post-call, logging-only | Normalized texts, images, tool calls, messages | NONE, BLOCKED, GUARDRAIL_INTERVENED (modify) |
| Portkey | Gateway → guardrail | Before request, after request | Raw request and response JSON | true/false (+ optional replacement body) |
| NeMo | In-process framework (also servers) | Input, output, dialog, retrieval, tool rails | Per integration | allow, block, transform |
| OpenGuardrails | Inline gateway | Outbound requests; tool calls in replies | The model traffic itself | allow, deny, your decision (+ masking) |

### Operational contract

| Mechanism | Auth | Deadline | Default on failure | Who chooses the failure mode |
| --- | --- | --- | --- | --- |
| Claude | Standard Webhooks HMAC signing | Admin-set 1–10,000 ms, default 5,000 ms | **Fail open** | Platform admin |
| Databricks | OAuth 2.0 client credentials | Fixed 5,000 ms | **Fail closed** (no option) | Nobody: fixed by platform |
| Bedrock | AWS identity and permissions | Caller's own | Not specified | Caller |
| LiteLLM | API key or static headers | Configurable, with retries | **Fail closed** | Gateway operator |
| Portkey | Static headers | Default 3,000 ms | **Fail open** on timeout | Gateway operator |
| NeMo | Per integration | Per integration (one documented default: 30 s) | Per integration (one documented default: fail open) | Integration author |
| OpenGuardrails | Local loopback | Not documented | **Fail closed** with a model connected; unjudged and logged without one | User config |

### Coverage

| Mechanism | Tool calls and agent actions | Output checks | Streaming | Observe-only mode |
| --- | --- | --- | --- | --- |
| Claude | Yes, one verdict per tool call frame | No | Not applicable | Shadow mode |
| Databricks | Yes, MCP before and after the tool runs | Yes | Repeated checks on snapshots | Log mode |
| Bedrock | No | Yes (`OUTPUT`) | Caller's choice | Not part of API |
| LiteLLM | Yes, definitions and calls | Yes | Can be scoped on or off | `logging_only` |
| Portkey | Only inside raw JSON | Yes | Output checks informational only | Async and non-deny by default for saved guardrails; inline hooks blocked in tests (section 5) |
| NeMo | Tool rails; hooks server for coding agents | Yes | Transforms not applied | Not covered in sources read |
| OpenGuardrails | Core use case | Yes (tool calls in replies) | Per protocol, with caveats | Not documented |

## Dimensions

### 4.1 Call direction

Four placements appear (section 2.3): a **platform callback** to a guardrail
(Claude, Databricks), a **gateway side-call** (LiteLLM, Portkey), a **guardrail
service** the application calls and enforces itself (Bedrock), and an
**in-process or inline** guardrail (NeMo, OpenGuardrails). A shared protocol
only needs to describe the call between an enforcer and a decider; all four
fit if the protocol does not assume which side starts the call.

### 4.2 Phase

Every mechanism checks input; most check output; five cover tool calls
(Claude, Databricks, LiteLLM, NeMo, OpenGuardrails). Names
differ for the same idea (`prompt`, `model_call`, `INPUT`, `pre_call`,
`beforeRequestHook`, input rails). Tool *results* are checked only by
Databricks (`tool_result`) and indirectly by Claude (as part of the next
prompt frame).

### 4.3 Verdict vocabulary

| Concept | Where it appears |
| --- | --- |
| Allow | All seven |
| Deny or block | All seven |
| A reason with a deny | Six of seven (Portkey returns only `true` or `false`) |
| Modify, redact or transform | Bedrock, LiteLLM, Portkey, NeMo, OpenGuardrails (not Claude, not Databricks) |
| Ask the user | Databricks (`ASK`), OpenGuardrails ("your decision") |
| Observe only | Claude, Databricks, LiteLLM, Portkey, as a mode rather than a verdict |

Allow and deny are universal, and six of seven carry a reason. Modify is common but missing from both platform
hooks. "Ask the user" appears independently in two designs, both for tool
calls.

### 4.4 Context

Claude always sends the full transcript; Databricks sends whatever the caller
sent, possibly windowed; Portkey's checks evaluate the last message; Bedrock
sends bare content blocks; OpenGuardrails' rules see one action while its model
sees the session. A guardrail cannot know which of these it will receive unless
the protocol says so.

### 4.5 Auth

Four unrelated schemes: request signing (Claude), OAuth client credentials
(Databricks), cloud identity (Bedrock), and static keys or headers (LiteLLM,
Portkey, NeMo integrations). Only Claude signs the request body.

### 4.6 Deadline

Deadlines are configurable from 1 ms to 10 s at Claude (default 5 s), fixed at
5 s at Databricks, and default to 3 s at Portkey and 30 s in one NeMo
integration; LiteLLM has a configurable timeout, and with none set it waited
60 seconds for a slow test guardrail (section 5). They are set by different
parties and are never sent to the guardrail in the request. A guardrail cannot adapt its work to the time left.

### 4.7 Failure behavior

The same failure has opposite outcomes depending on where a guardrail is
deployed:

| Default when the guardrail fails | Mechanisms |
| --- | --- |
| Request proceeds (fail open) | Claude, Portkey |
| Request blocked (fail closed) | Databricks (fixed), LiteLLM |
| Blocked only when configured with a model | OpenGuardrails (otherwise logged as unjudged) |
| Chosen by each integration | NeMo (one documented integration fails open) |
| Left to the caller | Bedrock |

Each mechanism also uses its own words for the choice ("Allow the request" /
"Block the request", `fail_on_error`, `failOnError`, `failMode`, "Enforce But
Ignore On Error"). Two also convert a failure into something else: Claude's
circuit breaker switches a whole organization to its failure mode, and
OpenGuardrails marks unjudged actions in its log.

### 4.8 Streaming

No mechanism enforces on streamed output the way it does on complete output:
Claude checks before inference only; Databricks checks bounded snapshots;
Portkey's stream output checks are informational; NeMo does not apply
transforms to streams; LiteLLM lets operators exclude streams. Streaming is the
least settled dimension.

### 4.9 Forward compatibility

Claude and Databricks document rules for unknown fields, and they disagree on
unknown *content*: Claude tells guardrails to allow an unknown event
type; Databricks tells them to return a deliberate verdict such as deny for an
unknown API format.

## What the taxonomy implies

1. **The core is already agreed.** Allow and deny exist everywhere, a reason in
   six of seven, and modify in five of seven.
2. **The operational contract is where interoperability breaks.** Deadline,
   failure mode and auth vary widely, and none is visible to the guardrail. These are the parts a protocol most needs to make explicit.
3. **Agent actions need verdicts that chat does not.** Tool calls bring "ask
   the user" and structured reasons an agent can act on.
4. **Streaming needs its own design.** No surveyed mechanism has a complete
   answer to share.
