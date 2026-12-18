---
title: Fewer Tokens Is Not the Goal
module: ch14.05-context-efficiency-metrics
scheduled: 2027-03-26
mood: professor
---

The prompt got trimmed. Input tokens dropped by more than two thirds, the cost per run fell, and the dashboard went green. Three runs in the evaluation also answered with documents the user was not allowed to see.

That scenario is invented, but the dashboard is a familiar one: a single "efficiency" number, usually some blend of tokens and dollars. The trouble is that a blended number has no column for the thing that just went wrong.

This post is part of my [context engineering series](https://substack.com/@soypetetech). **Context** is everything the application puts in front of the model for one request: instructions, retrieved documents, user state, tool results. Last time I argued that routing work to a cheaper model only pays off when you can observe whether its output was accepted. This time the question is broader: how do you decide that one way of building context is better than another?

My answer: token count is a resource, not an objective. Compare context policies on several dimensions at once, throw out the ones that break a hard rule, and stop collapsing everything into one score.

## Define the outcome before you count the cost

A **context policy** is the set of choices that decide what goes into the model's input: how much history to keep, what to retrieve, whether to use a cached summary or fetch live. Two policies can differ in tokens, retrieval calls, latency, and review effort, and also in how often they produce a correct, permitted answer.

So start with the task, not the bill. For each **task class**, meaning a group of requests with the same success criteria (support answers, invoice extraction, an approval workflow), write down two things.

First, the **success contract**: what a correct result looks like, including required evidence, factual support, and the terminal state the workflow must reach.

Second, the **hard constraints**: the limits no saving can buy back. Zero authorization violations. A latency ceiling the product actually promises. A maximum loss from an incorrect action.

Only then record what it cost. I call this the **resource vector**, the list of every resource a run consumed:

```text
(input tokens, output tokens, model calls, tool calls,
 retrieval compute, storage reads, wall time, memory,
 human review, recovery work, monetary cost)
```

I use "context efficiency" for comparing reliable outcomes against that vector. I do not report it as a single number. The weights that make sense for an overnight extraction job are wrong for an interactive authorization flow, and a ratio like "successes per dollar" can look great while sitting under a reliability floor you were never allowed to cross.

## Gate first, then compare

Here is the comparison I want instead of a score.

Run every candidate policy against the same **versioned evaluation set**: a fixed, labeled sample of representative tasks, stored with a version so you can rerun it later. Record the outcomes and the resource vector for each policy.

Then apply two filters.

1. **Hard constraints are a gate, not a weight.** A policy that violates authorization or blows the latency ceiling is infeasible. It is out, no matter how cheap it is.
2. **Remove dominated policies.** A policy is **dominated** when another feasible policy is no worse on every dimension you measured and better on at least one. There is no situation in which you should pick it.

What remains is the **frontier**, short for a Pareto frontier: the set of policies where improving one dimension costs you another. Those are the real tradeoffs. Picking among them is an operational decision. Maybe latency matters more than review time for this product, or the reverse. Write that preference down; it belongs to the team, not the formula.

![Candidate policies pass through a hard-constraint gate and a dominance check; only the frontier reaches the operational choice.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.05-context-efficiency-metrics/diagram-1.png)

*Notice that an infeasible policy never reaches the comparison, however cheap it is.*

## The score picks the one that leaks

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.05-context-efficiency-metrics) makes this concrete with four invented policies for a support-answer task: `full-context`, `trimmed-prompt`, `scoped-retrieval`, and `cached-summary`. Each has a success rate, authorization violations, p95 latency (the time 95% of runs finish under), cost per run, input tokens, and review minutes. There is no model in it; the point is the comparison.

A weighted score built from the dashboard's columns picks `trimmed-prompt`. It is the policy from the opening: three authorization violations, and the score cannot see them because none of its terms measure authorization.

The frontier does it in the other order. In this excerpt, `ms` is the list of measured policies and `c` holds the task's hard constraints. `Infeasible` returns the first constraint a policy breaks, or an empty string if it breaks none:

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

After the gate, `full-context` is removed because `scoped-retrieval` is at least as good on every dimension and better on several. The frontier is `cached-summary` and `scoped-retrieval`, a real tradeoff: the summary is cheaper and faster, retrieval succeeds more often and needs less review. With a **success floor** (the minimum acceptable success rate) of 0.90 and "lowest cost" as the stated preference, the program picks `cached-summary`.

Then the tests raise the success floor to 0.93. Same stored measurements, no rerun. Now `cached-summary` is infeasible and the choice becomes `scoped-retrieval`, which is not the policy with the fewest tokens. That is the reason to keep the raw dimensions and the **task slices**, the subsets of the evaluation set such as one language or one customer tier: when traffic, pricing, or risk tolerance changes, you can make a new decision from the data you already have instead of reconstructing history from memory.

## Instrument the whole path, not just the prompt

You can only make that comparison if you measured the right things. Tokens are the easy part because the provider bills you for them. The rest needs tracing.

Measure time to assembled context separately from the model's time to first token and to completion. Per source, record latency, queue time, cache status and age, bytes returned, candidate counts, and reranking. Record model and policy versions, and which sources were degraded or skipped. Then attribute every cost to a run and to that run's final outcome. A cheap run that ended in human review is not a cheap run.

The same measurements settle the "precompute or fetch on demand" argument. Precomputing context pays off when demand repeats and the answer can tolerate some staleness. Fetching lazily wins when requests are rare, sources change fast, or the precomputed state would mostly go unused. The deciding factors are access frequency, invalidation cost, source latency, and what staleness breaks, not whether the source is a database or a web page.

## Optimizers will game a weak metric

Tools can search prompt and pipeline configurations for you. [DSPy](https://arxiv.org/abs/2310.03714) is one example: it compiles declarative language-model programs using demonstrations and an optimizer you point at a metric. That is useful. It does not prove shorter prompts are better, and it does not replace held-out evaluation, meaning tasks the optimizer never saw. An optimizer will exploit a weak metric just as readily as a human will, only faster.

So before you optimize anything, establish a baseline. Evaluate on the versioned set, including the slices that matter (rare task types count too) and injected failures such as a slow or empty source. Because model outputs vary between runs, report repeated-run variation or confidence intervals rather than one lucky number. Otherwise a lower bill can hide a reliability regression until a customer finds it.

## Guidelines

1. **Write the success contract and hard constraints before you look at cost.** If a constraint is not written down, the dashboard will trade it away.
2. **Record the full resource vector per run.** Include review and recovery work, not just tokens and dollars.
3. **Gate on hard constraints before comparing anything.** Test that an infeasible policy is never selected, however cheap.
4. **Drop dominated policies and keep the frontier.** Document the operational preference that picks among the survivors.
5. **Store raw measurements by task slice and evaluation-set version.** A new constraint should produce a new decision without a rerun.
6. **Baseline before you optimize.** Evaluate on held-out tasks with failure injection and repeated runs.

The reliable system is not the one with the lowest token count. It is the design that no other feasible option dominates, meets the task's hard constraints, and has the lowest acceptable lifecycle cost. Next in the [series](https://substack.com/@soypetetech), I'll apply this to extraction, where the useful unit of cost is an accepted assertion, not an API call.
