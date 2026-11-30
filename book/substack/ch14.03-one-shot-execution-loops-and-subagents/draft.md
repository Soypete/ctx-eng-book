---
title: The Next Call Has to Earn Its Cost
module: ch14.03-one-shot-execution-loops-and-subagents
scheduled: 2027-03-22
mood: broken
---

The coding agent hits a compiler error: `undefined: parseConfig`. It edits the file and builds again. Same error. It edits again. Same error.

This is an invented run, but you have probably watched one like it. An **agent** here means a model that proposes an action, sees the result, and decides what to do next in a loop. Every lap of that loop is another model call with a bigger context (everything the model is given to read on that call), and nothing in the last two laps told it anything new.

The opposite instinct is just as common: "loops are expensive, so do it in one call." That sounds frugal. It is not automatically cheaper. A single call that confidently produces the wrong result can cost far more than a second call that checks the evidence first.

Last time in my [context engineering series](https://substack.com/@soypetetech), I priced retrieval and tools as part of a task's end-to-end deadline. This post asks the next cost question: how many model calls should a task make, and who should make them? My answer is that you can't tell from call counts. You compare whole workflows by the cost of reaching a successful outcome, and every extra call has to earn its place with a measured drop in failure.

## Price the workflow, not the call

The tempting comparison is "a loop costs N times a one-shot call," where one-shot means a single model call per task. That ignores what happens after the call returns.

Here is the comparison I actually want, for each candidate design:

```text
expected_run_cost = sum(step_cost * expected_step_executions)
                  + expected_recovery_cost
                  + expected_human_review_cost
```

**Expected step executions** is how many times a step really runs per task, taken from traces (the logged steps of real runs), not from the happy path. **Recovery cost** is what you pay when the result is wrong: the rollback, the re-run, the incident. **Human review cost** is the person who has to look at it.

With that frame, a bounded second call that verifies evidence before an action can be the cheaper design, because it removes some of the expensive recoveries. A loop that exists only because state and validation are implicit usually goes the other way: more calls, the same failures.

A loop also changes more than the call count. Each iteration can grow the context, add tool use, change what is cached, and change the odds of failure on the next lap. So measure the distribution of iterations, not just the average, and don't assume lap five behaves like lap one.

## A loop has to make progress

One-shot execution fits bounded transformations: the input is sufficient and you can test the output. Reformatting a record, classifying a ticket against a fixed list, filling a schema from a document you already have.

Iteration earns its cost when an observation changes the next decision. A compiler error names the thing to fix. Validation reports that a required field is missing, so the next step retrieves from a different source. A test failure points at a specific defect.

The agent in the opening was not doing that. Its third attempt was paying for the same observation as its second. "Try again" is not progress; a new, specific defect is. So the loop needs two limits: a budget it can't exceed, and a rule that stops it when nothing has changed.

![A task routes to one call, a bounded loop, or delegated workers depending on what earns another call; every path ends in validation, and a loop that sees the same observation twice stops.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.03-one-shot-execution-loops-and-subagents/diagram-1.png)

*Notice that no path skips validation, and the loop has its own exit for "nothing new happened."*

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.03-one-shot-execution-loops-and-subagents) has no model in it. `attempt` stands in for one model call plus validation, and returns an `Observation`: pass, or the specific defect validation found. The loop pays for another attempt only when that defect is new:

```go
for n := 1; n <= maxAttempts; n++ {
	obs := attempt(prev)
	if obs.Pass {
		return Outcome{State: "passed", Attempts: n}
	}
	// No specific defect, or one we've already seen: nothing changes
	// the next decision, so stop instead of paying for a retry.
	if obs.Defect == "" || seen[obs.Defect] {
		return Outcome{State: "no_progress", Attempts: n}
	}
	seen[obs.Defect] = true
	prev = obs
}
return Outcome{State: "budget_exhausted", Attempts: maxAttempts}
```

The tests cover all three exits. A repeated `undefined: parseConfig` stops after two attempts instead of ten. A vague failure with no named defect stops after one. A run whose errors keep changing is allowed to continue and passes. Comparing defect strings is a crude progress signal, and your real one will depend on the task, but the point is that progress is something the code checks, not something the model announces.

## Delegation turns context into an interface

The other way to spend more calls is to fan out. A **parent** agent splits the task and hands pieces to **workers** (often called subagents), each with its own model calls, tools, and context.

Each worker duplicates some instructions, context assembly, model use, tools, and trace state. Running them in parallel may cut wall-clock time while increasing total compute and the number of ways coordination can fail. Delegation is justified when the work partitions cleanly: explicit inputs, outputs you can validate independently, and a merge rule that is cheaper or more reliable than keeping everything in one shared context.

Once you delegate, the context you pass is an interface. The parent should hand each worker only its slice of the task, the authority it needs, the evidence it may use, and the shape of the answer it must return. The worker should return typed findings with **provenance** (where each value came from), its uncertainty, and whether it failed.

Then the parent owns reconciliation. A worker's fluent paragraph is not a merge rule. A supervisor that just asks for another vote has multiplied the context without adding an independent check. In the example, `Merge` rejects any finding without a source and surfaces sourced disagreements as conflicts. Two workers saying "MIT" and one saying "GPL-3.0" with evidence is a conflict to resolve from the evidence, not a two-to-one win.

A parent with workers, some of which delegate again, forms a tree. Budget the whole tree, not just the parent: maximum depth, fan-out, tokens, tools, time, and external effects such as writes, messages, or payments. Pass authority down by **attenuation**, giving each worker a narrower slice of the parent's permissions rather than a copy of all of them. And record which worker produced each claim, so a bad answer can be traced to the call that made it.

## Memory is part of the bill

Calls are not the only cost that grows with loops and workers. Longer contexts and more concurrent workers both consume serving memory, and that is easy to leave out of the comparison.

Keep four kinds of memory separate: the memory to serve the model itself, the memory for attention and its cache during a request, the memory for your retrieval index, and your durable workflow state. Parameter count alone doesn't tell you serving memory. Numerical precision, quantization (storing weights at lower precision), architecture, runtime overhead, concurrency, and sequence length all matter, so measure the configuration you actually deployed instead of trusting a bytes-per-parameter rule of thumb.

Capacity failures are reliability failures. Under more concurrency, a system may queue, evict caches, spill an index to slower storage, or kill workers. Load test with context length and concurrency varied together, and report throughput, tail latency (the slowest requests, not the average), peak memory, and failed allocations. A fan-out design that looks fine at one request at a time can fall over under real traffic.

## Guidelines

1. **Compare designs by expected cost per successful outcome.** Include recovery and human review, not just model calls.
2. **Give every loop a budget and a progress rule.** Stop when an attempt produces no new, specific observation.
3. **Make validation the exit from every path.** One-shot, loop, or delegated, nothing reaches the user without a check.
4. **Delegate only with a written merge rule.** Require typed findings with provenance, and resolve conflicts from evidence, not votes.
5. **Budget the whole delegation tree.** Cap depth, fan-out, tokens, tools, time, and effects, and attenuate authority at each level.
6. **Load test context length and concurrency together.** Report tail latency, peak memory, and failed allocations.

Fewer calls are better when they keep the same reliability. Extra calls are worth it only when you can show the failures, or the recovery, that they removed. Next in the [series](https://substack.com/@soypetetech), I'll take the same question to where the calls run: local models, API models, and routing between them.
