---
title: Fewer Tokens Is Not the Goal
subtitle: Gate context policies on reliability before comparing what they cost.
module: ch14.05-context-efficiency-metrics
mood: professor
scheduled: 2027-03-26
---

The prompt got trimmed. Input tokens dropped by more than two thirds, the cost per run fell, and the dashboard went green. Three runs in the evaluation also used documents the user was not allowed to see.

That scenario is invented. But it captures my objection to a single “efficiency” score: the dashboard can celebrate a saving while hiding the failure that should have disqualified it.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that a cheaper model route only pays off when you can verify whether its output was accepted. This time the question is broader: how do you decide that one way of building context beats another?

**Context** is everything the application puts in front of the model for a request: instructions, retrieved documents, user state, and tool results. A **context policy** decides what goes into that input, including how much history to keep, what to retrieve, and whether to reuse a summary.

My position is simple: token count is a resource measure. The objective is a reliable outcome at an acceptable cost. To choose a context policy, first reject the ones that break the task’s rules. Then compare the tradeoffs among the survivors.

## Define success before counting tokens

Start with a **task class**, a group of requests with the same success criteria, such as support answers or invoice extraction. Write its **success contract**: the required evidence, factual support, and final workflow state that make a result correct.

Then write the **hard constraints**, the limits no saving can buy back. These might include authorization conformance, a latency ceiling, and a maximum loss from an incorrect action. A **success floor** is the minimum acceptable success rate across the evaluated tasks.

Only then record the **resource vector**, the resources consumed: input and output tokens, model and tool calls, retrieval compute, storage reads, wall time, memory, human review, recovery work, and monetary cost.

I use “context efficiency” to mean comparing reliable outcomes against those resources. I do not turn it into a universal number. An overnight extraction job and an interactive workflow have different priorities. Even “successes per dollar” can look attractive below a success floor you were never allowed to cross.

## Gate first, then compare

Run candidate policies against the same **versioned evaluation set**: a representative collection of tasks and expected outcomes, identified by version so the comparison can be reproduced. Keep **task slices**, subsets such as a particular task type, so an overall result does not hide a regression in that group.

Establish a baseline before optimizing. Include injected failures, such as a slow or empty source, and **held-out tasks**, tasks that were not used to tune the policy. When model outputs vary, report repeated-run variation or confidence intervals, which express uncertainty around an estimate. A small difference in measured success is not automatically evidence of a better policy.

Then apply two filters:

1. **Gate on hard constraints.** A policy that breaks one is **infeasible**. Remove it regardless of how cheap it is.
2. **Remove dominated policies.** A policy is **dominated** when another feasible policy is no worse on every required outcome and resource dimension and better on at least one.

The survivors form a **Pareto frontier**: policies whose measured advantages come with tradeoffs. This is constrained comparison across multiple objectives, not a new efficiency formula. Choosing among the survivors requires an operational preference, such as lower latency or less review work. Write that preference down.

![Candidate policies pass through a hard-constraint gate and a dominance check before the frontier reaches an operational choice.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.05-context-efficiency-metrics/diagram-1.png)

*Notice that an infeasible policy never reaches the tradeoff comparison, however cheap it is.*

## Make the comparison checkable

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.05-context-efficiency-metrics) compares four invented policies for support answers. It contains stored measurements, not a model or a system that retrieves documents and evaluates answers.

Here are its inputs. Success is the share of tasks meeting the success contract. Authorization violations count runs that used context the caller was not permitted to see. **p95 latency** is the time within which 95% of runs finish. Cost covers model, retrieval, and tool spend per run; tokens and review minutes are also per run.

| Policy | Success | Authorization violations | p95 (ms) | Cost (cents) | Input tokens | Review (minutes) |
|---|---:|---:|---:|---:|---:|---:|
| `full-context` | 0.94 | 0 | 2900 | 3.1 | 12000 | 0.4 |
| `trimmed-prompt` | 0.93 | 3 | 1800 | 0.7 | 3500 | 0.9 |
| `scoped-retrieval` | 0.95 | 0 | 2600 | 1.6 | 5200 | 0.3 |
| `cached-summary` | 0.90 | 0 | 1200 | 0.9 | 2800 | 1.2 |

The program’s weighted score picks `trimmed-prompt`. Its formula has no authorization term. Congratulations, we optimized the leak.

The constraint gate requires zero authorization violations, p95 latency no greater than 3000 milliseconds, and a success floor of 0.90. In this excerpt, `ms` holds the measurements and `c` holds those constraints. `Infeasible` returns the first broken constraint, or an empty string when none is broken. `removed` stores rejection reasons; `feasible` collects the survivors.

```go
	for _, m := range ms {
		// Hard constraints are a gate, not a weight.
		if why := Infeasible(m, c); why != "" {
			removed[m.Policy] = "infeasible: " + why
			continue
		}
		feasible = append(feasible, m)
	}
```

The gate rejects `trimmed-prompt`. The dominance check compares exactly the six numeric columns in the table. `scoped-retrieval` matches `full-context` on authorization and improves every other column, so `full-context` drops out.

That leaves `cached-summary` and `scoped-retrieval`. The summary is cheaper and faster; retrieval succeeds more often and requires less review. With lowest monetary cost as the stated preference, the program selects `cached-summary`.

Raise the success floor to 0.93, and the same stored measurements select `scoped-retrieval`. The policy with the fewest tokens no longer qualifies. The tests verify both decisions, the rejection reasons, and the case where nothing is feasible.

These numbers demonstrate selection logic, not statistical evidence. The program has no repeated runs or confidence intervals. It also accepts invented authorization counts; it does not detect unauthorized context. A real evaluation must establish authorization conformance, not mistake this fixture for an authorization test. Likewise, the floor change demonstrates recomputing a decision, not proving that a small measured success difference is meaningful.

## Keep the evidence behind the decision

The table is a policy-level summary. To build it honestly, trace resources to individual runs and their final outcomes. I would organize the measurements at these levels:

| Measurement level | What to retain |
|---|---|
| Run | Evaluation-set, model, and policy versions; task slice; outcome; resource consumption |
| Source within a run | Source identity, latency, queue time, cache status and age, bytes returned, candidate counts, reranking, degraded or skipped status |
| Final outcome for a run | Human review and recovery work alongside model, retrieval, and tool spend |

Measure time to assembled context separately from the model’s time to first token and full completion. Otherwise “the model is slow” can conceal time spent waiting for a source.

Review and recovery belong to the originating run even when they happen after the model finishes. Until those costs are attributed, the cost record is incomplete. A cheap model call is not necessarily a cheap resolved task.

Freshness belongs in this comparison too. Reusing precomputed context trades ingestion and storage against repeated demand and tolerance for stale information. Cache age and degraded-source decisions help explain what the policy actually delivered. A cheaper cached answer is useful only if it still meets the success contract.

Keeping raw measurements lets you reconsider a threshold without rebuilding history. That promise has a boundary: changing a threshold can reuse the same evidence; changing the evidence being evaluated is not the same experiment. Preserve the evaluation version and the source measurements that make the result interpretable.

## Guidelines

1. **Write the success contract and hard constraints before comparing costs.** Include authorization, latency, and the minimum acceptable success rate.
2. **Baseline policies on the same versioned evaluation set.** Include important task slices, held-out tasks, and injected source failures.
3. **Report uncertainty beside measured outcomes.** Use repeated runs or confidence intervals before treating small differences as improvements.
4. **Reject infeasible policies before checking dominance.** Test rejection reasons and the case where no policy qualifies.
5. **Name every dimension used in the dominance check.** Document the preference that selects among the survivors.
6. **Attribute resources to runs and final outcomes.** Retain source timing and cache age, and include review and recovery work.

I want a policy that meets the hard constraints, is not dominated on the required dimensions, and has an acceptable total cost through review and recovery. Fewer tokens can help, but they cannot establish any of that by themselves. Next in the [context engineering series](https://substack.com/@soypetetech), I’ll apply this reasoning to extraction, where the useful unit of cost is an accepted assertion.
