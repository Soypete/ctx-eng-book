---
title: Your Agent Is a Workflow in a Trench Coat
subtitle: Let the model propose the next move, and make the workflow earn permission to execute it.
module: ch13.01-planning-and-react
mood: professor
scheduled: 2027-03-08
---

Picture a contract-review assistant that publishes its summary before comparing the contract with the approved template. Its explanation sounds confident: “The comparison is clearly fine, publishing now.” Legal gets a summary of work that never happened.

The bug is that the software treated a plausible next move as a decision. A correctly shaped request can still request the wrong thing.

I call an **agent** a model that proposes tool calls in a loop. A **tool** is a function the software can run on its behalf, such as fetching a document or publishing a summary. The code surrounding the model is the **harness**: it assembles context, validates proposals, runs allowed tools, records results, and decides whether another step is permitted. Context means the task, evidence, and state put in front of the model.

My argument is that most agents are workflows wearing a trench coat. The model supplies judgment where rules are hard to write down. The harness supplies authority, state, limits, and recovery. The trench coat does not get production credentials. The last post in this [context engineering series](https://substack.com/@soypetetech) kept credentials under trusted control; this one decides which step a run may take next.

This is familiar workflow work: steps, dependencies, recorded outcomes, and retries. It also applies to a document extractor proposing fields or a classifier proposing a label. What matters here is the boundary between a model's proposal and the software's permission to act.

## Give the loop places to say no

**ReAct** interleaves reasoning and acting so observations from one action can inform later actions ([Yao et al., 2022](https://arxiv.org/abs/2210.03629)). That interaction pattern gives the harness checkpoints; it does not supply authorization or recovery guarantees.

A **typed proposal** is a request with defined fields, such as the step, tool, and arguments. An **observation** is a structured record of a tool call's result and what produced it. A proposal is not committed workflow state. An observation is not automatically a successful outcome.

The useful loop is straightforward:

1. Give the model the current task state and available operations.
2. Receive its proposed action and arguments, or proposed completion.
3. Validate the proposal against the expected structure, permissions, and workflow state.
4. Execute only an allowed action.
5. Record the observation and assemble the next context.

Even when a tool-calling interface supplies a structured name and arguments, those fields do not establish permission. The harness must resolve the name against an **allowlist**, the tools permitted for this task, and authorize the exact arguments for the current actor and state. “This is a valid publishing request” does not mean “this comparison is complete” or “this publication is approved.”

The model's explanation proves neither. Generated reasoning is not evidence of how the model reached its answer, and confidence is not an authorization signal.

## Give the plan somewhere to live

A **plan** represents the intended work: steps, dependencies, evidence, and approvals. Keeping it only in the prompt makes it vulnerable to context summarization, retries, and process failure. The harness needs durable, versioned workflow state outside that prompt.

In the contract plan, retrieval is complete with evidence identified as `doc-18`. Comparison depends on retrieval. Publication depends on comparison and requires human approval. The model may propose revisions; the harness decides whether prerequisites hold and whether the revision invalidates earlier work.

The version makes stale requests visible. A proposal targeting plan version 2 must be refused once the current version is 3. That check does not decide which earlier evidence remains valid. The harness still needs to reconcile a revised plan with completed work and effects already committed.

![The model proposes a step, tool, and arguments; the harness validates them before execution, recording refusals or tool observations in the workflow.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.01-planning-and-react/diagram-1.png)

*Notice that the model's box has exactly one exit, and it leads to the harness, not to a tool.*

The diagram shows the intended feedback loop. Refusals and observations become records the workflow can use when assembling the next context. The harness can redact an unsafe observation before returning it to the model. Recording tool output does not make that output trusted instructions.

## Follow the request into code

The [runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.01-planning-and-react) uses scripted proposals and fake tools to make the contract failure reproducible. Start with the request type:

```go
// Proposal is what the model is allowed to produce: a typed request, not an action.
type Proposal struct {
	PlanVersion int
	StepID      string
	Tool        string
	Args        map[string]string
	Rationale   string // logged, never used for authorization
}
```

The entry point, `func (h *Harness) Handle(p Proposal) (Observation, error)`, accepts that request and returns an observation or an error. Its checks run in order: proposal budget, plan version, tool allowlist, step existence and tool binding, replay lookup, completed dependencies, and required approvals. A **proposal budget** caps how many requests a run can attempt, including refused requests.

The replay lookup uses an **idempotency key**, an identifier used to recognize an already executed request. Here it is built from the plan version, step, tool, and exact arguments. The harness's `executed` map holds the recorded observations under those keys.

After a successful tool call, an `Observation` records its ID, step, tool, key, and result. The harness marks the step complete and attaches the observation ID as evidence. That is the example's provenance trail: which recorded call supports which completed step.

Run `go run .` in the example directory and the decisions are visible:

```text
refused publish/publish_summary: dependency not complete: compare
recorded obs-1 for compare
replayed obs-1 for compare (no new execution)
refused publish/publish_summary: required approval missing: human-approval
refused compare/diff_docs: proposal targets a stale plan version
refused publish/delete_contract: tool not in allowlist
recorded obs-2 for publish
tool executions=2 published=1
```

The first publishing request has the right tool and still fails its dependency check. After comparison, publication still fails until approval is present. The script sets `h.Approvals["human-approval"] = true`; there is no person clicking an authenticated approval interface here.

Run `go test ./...` to check those refusals, replay, unknown or mismatched steps and tools, and the budget that stops repeated refused proposals. These tests establish what the harness enforces. With no real model in the example, they say nothing about how often a model recovers after a refusal. The script logs errors; it does not feed them back to a model.

## Keep the proof smaller than the promise

I would not ship this in-memory example as a durable workflow. Its replay works after a successful call has been recorded in the same process. If an external effect happens but the process dies before recording it, the map cannot prove it happened. A plan-version change also changes the key. This is not a guarantee against duplicate effects across crashes or replanning; durable state and reconciliation remain requirements.

Replay also does not establish freshness. The observation has no source version or timestamp, and the fake comparison tool does not inspect document contents. The code therefore cannot tell whether `doc-18` changed after comparison. Evidence attached to a completed step is traceable here, but not verified as current.

Approval has a similar limit. The map grants a named requirement; it does not bind that grant to particular summary content. Arguments are strings passed to fake tools, without an actor-specific permission check. The example proves dependency and approval gating, not authorization of every valid-looking argument.

That distinction matters for governance. The harness must authorize access before retrieving evidence and authorize again before a side effect such as publication. Permission to read a contract does not establish permission to publish a summary. Keep the evidence lineage and state transitions inspectable, and test the failures the workflow claims to handle.

I would start with this small workflow boundary and add planning complexity only when the task needs it. Refinement means executing a bounded step, recording what happened, and revising the remaining plan. Branching search explores alternative plans; it earns its extra cost only when a credible evaluator can score those alternatives on representative tasks. More proposals are not themselves evidence of better decisions.

## Guidelines

1. **Validate structured requests against workflow state.** Test that a correctly shaped publishing request fails before comparison completes.
2. **Keep authority outside the rationale.** Test missing approvals and exact-argument permissions independently of the model's explanation.
3. **Store versioned plans outside the prompt.** Reject stale proposals and decide whether a revision invalidates completed work and its evidence.
4. **Test replay at its failure boundary.** Include failures between an external effect and its recorded outcome before claiming durable retry protection.
5. **Check evidence before reusing it.** Preserve its provenance and distinguish an existing observation from evidence that is still current.
6. **Bound attempts and earn extra search.** Count refused proposals toward the budget; evaluate branching against simpler refinement before keeping it.

The model proposes; the harness decides. I want a workflow whose permissions, evidence, and recovery behavior I can inspect even when the proposal is wrong. Next in the [context engineering series](https://substack.com/@soypetetech), I'll turn that boundary into a state machine: explicit states, allowed transitions, and rules that remain true when the model makes a mistake.
