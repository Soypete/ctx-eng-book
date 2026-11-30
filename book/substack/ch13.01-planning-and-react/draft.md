---
title: Your Agent Is a Workflow in a Trench Coat
module: ch13.01-planning-and-react
scheduled: 2027-03-08
mood: professor
---

Picture a contract-review assistant halfway through its job. It has pulled the current contract, and the next step is to compare it against the approved template. Instead, the model writes "The comparison is clearly fine, publishing the summary now" and calls `publish_summary`. The code around it parses the text, finds a function name, and runs it. Legal gets a summary of a comparison that never happened.

The model did not "go rogue." It did what models do: it produced a plausible next move. The bug is that the software treated a plausible next move as a decision.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post gave each task its own workspace and kept secrets inside the executor that uses them. This one zooms out to the code around the model that decides which tool runs at all.

## Agents are workflows wearing a trench coat

An **agent** here is a model that proposes tool calls in a loop. A **tool** is any function the system can run on the model's behalf: fetch a document, query a table, post a message. The word "agent" suggests an autonomous worker, and that framing is fine until it hides the software doing the actual work.

In a production system, software assembles the context, invokes the model, validates what it proposed, runs the tool, records the result, and decides whether another step is allowed. I call that surrounding code the **harness**. The model supplies judgment where rules are hard to write down. The harness supplies authority, state, limits, and recovery.

So most agents are workflows wearing a trench coat. Reliability comes from putting each decision on the right side of that line, and the trench coat makes it easy to forget the line is there.

## ReAct gives you places to say no

**ReAct** is the pattern most agent loops are built on: the model alternates between reasoning and acting, so what it observes from one action can shape the next one ([Yao et al., 2022](https://arxiv.org/abs/2210.03629)). In an implemented system, the useful version is plainer than the name:

1. The model receives the current task state and the operations available.
2. It **proposes** an action and its arguments, or proposes that it is done.
3. The harness validates the proposal against schemas, policy, and workflow state.
4. Trusted code runs the tool, and only if the proposal was allowed.
5. The harness records a typed **observation** (the tool's result, with what produced it) and assembles the next context.

Two things in that list are easy to blur. A proposal is not workflow state; it is a request. An observation is not automatically a success; it is a record of what happened.

And the model's explanation is not evidence. "The comparison is clearly fine" is generated text. It is not proof of how the model reasoned, and it should never be an authorization signal.

ReAct does not make the loop safe. It creates checkpoints where the harness can make it safe. A naive loop parses free-form text and immediately calls a function. A safer one requires a typed proposal (a structured object with fixed fields such as step, tool, arguments, and plan version, not a sentence), resolves the tool from an **allowlist** (the fixed set of tools this task may use), checks the exact arguments against the current state, assigns an **idempotency key** so a retry cannot run the same side effect twice, and records the outcome before the model gets another turn.

![The loop: the model proposes, the harness validates against the versioned plan, and only allowed proposals reach a tool; refusals and observations both go back into the plan.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.01-planning-and-react/diagram-1.png)

*Notice that the model's box has exactly one exit, and it leads to the harness, not to a tool.*

## A plan is proposed state

Short tasks can live in one loop. Longer ones need a representation of the intended work: a **plan**. The common mistake is keeping that plan only in the prompt, where it disappears during compaction (the harness summarizing older context to fit the window), a retry, or a process crash.

Store it as versioned workflow state instead:

```json
{
  "plan_version": 3,
  "goal": "compare the current contract with the approved template",
  "steps": [
    {"id": "retrieve", "status": "complete", "evidence_ids": ["doc-18"]},
    {"id": "compare", "status": "ready", "depends_on": ["retrieve"]},
    {"id": "publish", "status": "blocked", "requires": ["human-approval"]}
  ]
}
```

The model may propose steps, dependencies, or revisions. The harness decides whether the proposal is well formed, whether prerequisites are met, whether the step is authorized, and whether changing the plan invalidates work already done. That is why the version number matters: a proposal written against plan version 2 is stale once version 3 exists.

A persisted plan is not automatically a good plan. It is a plan software and operators can inspect, which a paragraph buried in a prompt is not.

## The contract assistant, rebuilt

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.01-planning-and-react) uses that plan and a scripted "model" that makes the eager proposals from the opening: publish first, retry a step after a timeout, target an old plan version, and reach for a tool nobody granted. Before the lines below, the harness has already checked the step budget (a cap on how many proposals one run gets), the plan version, the allowlist, and that the proposed tool is the one that performs this step. `key` is the idempotency key built from the plan version, step, tool, and exact arguments. Then:

```go
if prev, done := h.executed[key]; done { // a retry replays the recorded effect
	return prev, true, nil
}
for _, d := range step.DependsOn { // no publishing before comparing
	if dep := h.Plan.Steps[d]; dep == nil || dep.Status != Complete {
		return Observation{}, false, fmt.Errorf("%w: %s", ErrDependency, d)
	}
}
for _, r := range step.Requires { // the rationale never appears here
	if !h.Approvals[r] {
		return Observation{}, false, fmt.Errorf("%w: %s", ErrApproval, r)
	}
}
```

The run log is the whole argument:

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

The confident rationale got the model nowhere. The retry did not compare twice. Publishing happened once, after a person approved it. The tests check each refusal, the replay, and a step budget that stops a model proposing the same refused action forever.

It is deliberately small: no real model, no policy engine, an in-memory plan. It does not show that the plan is good. It shows where the checks live: outside the model, in code you can test.

## Earn the complexity

Once plans are state, it is tempting to get fancy. Usually you don't need to. Plan refinement is often enough: propose a coarse plan, run one bounded step, record the observation, revise the remaining steps.

Search methods, where the system branches into several candidate plans and picks the best, help when candidate states can be scored by an evaluator you trust. They are not a general reliability upgrade. If the model generates candidates and then judges them against a vague goal, extra search multiplies cost while picking the same mistake more confidently.

I would only reach for branching when the system has a bounded set of actions, state that can be copied or simulated, an evaluator that tracks the real outcome, a budget for the extra tool calls, and a rule for what happens when a revised plan conflicts with effects already committed.

The same test applies to agent frameworks. Names change faster than obligations. Before adopting one, check that it makes these explicit: durable versioned plan state, typed proposals and observations, authorization before retrieval and again before side effects, limits on iterations, time, tokens, and money, idempotent external effects, traceable state transitions, and tests for invalid transitions and injected failures.

And none of this is agent-specific. A document extractor proposes fields, a classifier proposes a label. The workflow around them still decides which context is eligible, whether the result validates, and what it is allowed to change.

## Guidelines

1. **Accept only typed proposals from the model.** Reject free-form text that names a tool; test that a proposal naming an unknown tool or step never executes.
2. **Never authorize on the model's rationale.** Log it, and test that a confident explanation does not get a side effect past a missing approval.
3. **Store the plan as versioned state outside the prompt.** Refuse proposals against an older plan version.
4. **Give every side-effecting call an idempotency key.** Test that a retry replays the recorded observation instead of executing twice.
5. **Bound every loop.** Set a step budget and test that a model repeating a refused proposal hits it.
6. **Add branching search only with an evaluator you trust.** Compare it against plain refinement on representative tasks before keeping it.

The progression I want isn't from a simple agent to a more magical one. It is from implicit model behavior to explicit state you can govern. The model proposes; the harness decides. Next in the [series](https://substack.com/@soypetetech), I'll make that harness concrete as a state machine: which states it owns, which transitions it allows, and what stays true when the model is wrong.
