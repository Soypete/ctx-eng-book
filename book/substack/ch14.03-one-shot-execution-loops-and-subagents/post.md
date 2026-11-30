---
title: The Next Call Has to Earn Its Cost
subtitle: Compare one-shot calls, loops, and delegated workers by what it costs to reach a successful outcome.
module: ch14.03-one-shot-execution-loops-and-subagents
mood: broken
scheduled: 2027-03-22
---

The model hits a compiler error: `undefined: parseConfig`. It edits the file and builds again. Same error.

This is an invented run, but you have probably watched one like it. An **agent** here is a model that proposes an action, sees the result, and decides what to do next. Put that in a loop and every lap can spend more on context—everything the model gets to read—and tools. The compiler has become a very expensive broken record.

The opposite instinct is “loops are expensive, so do it in one call.” **One-shot execution** means a single model call per task. It is not automatically cheaper: a bounded second call that verifies evidence may prevent an expensive incorrect action.

Last time in my [context engineering series](https://substack.com/@soypetetech), I priced retrieval and tools against a task's deadline. This post asks the next cost question: how many model calls should a task make, and who should make them?

I want to compare designs by expected cost per successful outcome. Call count alone cannot tell me that. Every extra call has to earn its place with a measured reduction in failure or recovery cost.

## Price the result you actually need

Start with the whole run. A **step** is a stage of the workflow, and **expected step executions** means how often that stage runs per task. Take that from **traces**, the logged steps of actual runs. Add **recovery cost**, the work required after something goes wrong, and **human review cost**, the person who has to check the result.

The accounting is:

```text
expected_run_cost = sum(step_cost * expected_step_executions)
                  + expected_recovery_cost
                  + expected_human_review_cost
```

That gives cost per run, not cost per success. For the comparison I want, divide the total cost of the evaluated runs, including failures, by the number that reach the required successful outcome. Keep the boundary consistent: if recovery is included in the cost, assess the outcome after that recovery. If nothing succeeds, you have no finite cost per success to report.

I would start with the same tasks and success condition for each design, then compare outcomes across runs. Record which steps executed, which results passed validation, and what recovery and review they required. Estimate those last costs from the work actually performed. Don't quietly price them at zero because the model bill was easier to find.

A verification call earns its place when the reduction in failure or recovery makes the resulting workflow worthwhile. A retry that adds work while preserving the same failures does not. This is a measurement plan, not evidence that verification always wins.

Measure the distribution of iteration counts, too. A loop changes context size, tool use, cache behavior, and failure probability at each step. Multiplying the first call's price by the average number of calls hides those differences.

## Give the loop something to learn

One-shot execution fits a bounded transformation when the input is sufficient and the output is testable. Iteration earns its cost when an observation changes the next decision: a compiler error guides a repair, missing evidence triggers a different retrieval path, or validation identifies a specific defect.

“Try again” is not an observation. Give the loop a budget and a **progress rule**: a check for whether the latest result provides something actionable. Stop when the budget runs out or there is no progress.

There is also **delegation**: a **parent** agent hands task slices to **workers**, often called subagents, with their own calls, tools, and context. That path needs independently testable outputs and a **merge rule**, the parent's policy for combining or rejecting the returned findings. Whichever path you choose, validation checks the result against the task's success condition.

![A task routes to a one-shot call, bounded loop, or delegated workers; each path reaches validation, and repeated observations stop the loop.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.03-one-shot-execution-loops-and-subagents/diagram-1.png)

*Notice that every path reaches validation, and the loop has an explicit exit for no progress.*

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.03-one-shot-execution-loops-and-subagents) runs without a model or network. Its `RunBounded` function takes an attempt limit and an `attempt` function standing in for a model call plus validation. Each attempt returns an `Observation`: whether it passed and which defect validation found. `prev` lets the next attempt see the last defect; `seen` records earlier defects.

```go
for n := 1; n <= maxAttempts; n++ {
	obs := attempt(prev)
	if obs.Pass {
		return Outcome{State: "passed", Attempts: n}
	}
	// No specific defect, or the same defect again: nothing changes the
	// next decision, so stop instead of paying for a retry.
	if obs.Defect == "" || seen[obs.Defect] {
		return Outcome{State: "no_progress", Attempts: n}
	}
	seen[obs.Defect] = true
	prev = obs
}
return Outcome{State: "budget_exhausted", Attempts: maxAttempts}
```

The tests exercise passing, stopping without progress, and exhausting the budget. They prove the control flow, not that a real model becomes more reliable.

The exact string comparison is deliberately small. It checks whether the defect text changed; it cannot establish whether the underlying work progressed. Treat it as the example's progress rule, not a universal detector. The requirement is an observation that changes the next decision, not merely different wording. Progress is something the code checks, not something the model announces.

## Make workers return evidence you can reconcile

Delegation adds instructions, context assembly, model use, tools, and trace state for each worker. Parallel execution may reduce elapsed time while increasing total compute and coordination failures. I want that trade to show up in the same outcome comparison.

The parent should supply only the task slice, permissions, evidence scope, and output contract each worker needs. The output contract defines the fields the worker must return. **Provenance** means where a finding came from; without it, the parent cannot reconcile the evidence.

The example's `Finding` record makes that handoff concrete:

| Field | What the parent receives |
| --- | --- |
| `Worker` | Which worker produced the finding |
| `Claim` | Which question the finding answers |
| `Value` | The proposed answer |
| `Evidence` | Where that answer came from |
| `Failed` | Whether the worker failed |

Its `Merge` function returns accepted findings, rejected findings, and conflicts. It rejects failed or unsourced findings and surfaces sourced disagreements. A worker's fluent paragraph is not a merge rule.

This is a minimal demonstration. A nonempty `Evidence` field does not verify a source's freshness or authority. I would make those part of the evidence scope and handoff validation before accepting a finding. The broader contract also calls for uncertainty, which this small record does not represent. Don't mistake the example's field check for complete evidence validation.

When workers disagree, the parent needs an evidence-based reconciliation policy. Asking workers to vote again does not, by itself, add an independent check. The parent still has to determine which evidence supports the result.

A parent whose workers can delegate again forms a tree. Budget that whole tree: depth, number of workers, tokens, tools, time, and **external effects** such as writes or messages. Narrow permissions at each handoff rather than copying the parent's full authority. Record which worker produced each claim so reconciliation has somewhere to start.

More workers also mean more concurrent work. Capacity failures belong in the reliability comparison: increased concurrency may cause queues, cache eviction, or worker termination. Vary context length and concurrency together in load tests. Report throughput and **tail latency**, the slow end of response times; where you operate the infrastructure, also report peak memory and failed allocations. Keep durable workflow state distinct from model-serving memory. These are costs of the chosen workflow, not a separate excuse to count calls.

## Guidelines

1. **Compare cost per successful outcome.** Include failed runs, recovery, and human review, using the same success condition and accounting boundary.
2. **Require an actionable observation before retrying.** Test the progress rule and budget exit alongside the passing path.
3. **Validate every execution path.** Check one-shot results, loop results, and worker handoffs against explicit requirements.
4. **Write the merge rule before delegating.** Require provenance and failure status, and reconcile conflicting findings from evidence.
5. **Budget and restrict the whole tree.** Cap work and external effects, narrow worker permissions, and retain worker attribution.
6. **Load test the concurrency you introduce.** Vary context length with concurrency and include capacity failures in the outcome comparison.

I prefer fewer calls when they preserve reliability. I will pay for another when the outcomes show what it bought: less failure or less recovery. The next post in my [context engineering series](https://substack.com/@soypetetech) takes that question to where the calls run: local models, API models, and routing between them.
