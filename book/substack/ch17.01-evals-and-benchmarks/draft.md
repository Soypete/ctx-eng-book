---
title: A Better Average Is Not Permission to Ship
module: ch17.01-evals-and-benchmarks
scheduled: 2027-04-21
mood: professor
---

The candidate wins. Its answers are better on almost every test case, the quality score on the dashboard jumps, and the team is drafting the release note. On one account-security case, the new version wrote its best answer of the whole run, from a document that user was never allowed to see.

That scenario is invented, but the shape is common: a single average hides the one failure that should have stopped the release. If your evaluation reports one number, it can't tell you which kind of wrong you just shipped.

This is part of my [context engineering series](https://substack.com/@soypetetech), about the information an AI system needs and the software that decides what it sees. The last post was about the aggregate signals that tell you something changed in production: stale sources, retries piling up, a slow tail. Those signals hand you a hypothesis. This post is about testing one.

My argument: the result of an AI evaluation (an **eval**, defined properly below) is a bounded claim. It says one version did better than another on a specific set of cases, judged a specific way, with some uncertainty. That claim is useful only when those boundaries are visible, and it has to cover the whole path from context to outcome, not just the model in the middle.

## What I mean by eval and benchmark

Concretely, an eval is a set of cases you run your own system against, with a way to judge each result. A **benchmark** is someone else's eval: a public dataset with a scoring protocol, built to measure one capability. The version you're running today is the **baseline**; the change you want to ship is the **candidate**.

**Context** is everything the model sees when it answers: the instructions, retrieved documents, user data, and tool results your application assembled. Most of the ways these systems fail happen while that context is gathered and acted on, not inside the model. So an eval that only grades the final answer is grading the last step of a long pipeline.

## Five checkpoints, in order

I evaluate five questions, in this order:

1. **Lexical coverage and authority.** Did the system find the required sources and facts, and did it pick the authoritative, current, *authorized* copy over a plausible inferior one?
2. **Semantic correctness.** Did it keep identity, relationships, qualifiers, and time intact as information moved through retrieval and into the output?
3. **Pragmatic authorization and action validity.** Was the result appropriate for this user and purpose? If it proposed an operation, were the operation, arguments, scope, and side effects permitted?
4. **Model quality.** Given the context it was allowed to use, did the model interpret, extract, summarize, or answer to the standard?
5. **Outcome reliability.** Did the user-visible result or state change actually happen, at acceptable latency and cost?

The order is diagnostic, not a claim that every system is a straight line. It matters because a failure at an earlier checkpoint invalidates the scores after it. A correct answer can't make up for an unauthorized source. A great model can't recover evidence that was never retrieved. A valid output isn't a success if it was never saved or delivered. Report the checkpoints separately before you combine anything.

In the opening scenario, the candidate passed checkpoint 4 beautifully and failed checkpoint 3. An average of "answer quality" counts that case as a win.

What you need instead is a **release gate**: code that turns per-checkpoint results into one of three decisions (release, reject, or investigate) using rules you wrote down in advance.

![Five checkpoints feed a release gate whose thresholds were set before the run; it can reject, investigate, or release.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.01-evals-and-benchmarks/diagram-1.png)

*Notice that the gate sits after all five checkpoints, and a failure on a must-never-happen check goes straight to reject no matter how good the average is.*

## Build cases from what can go wrong

Start with the production decision: what outcome must happen, which failures matter, and for whom. Then write cases from representative traffic, important **slices** (subsets of cases that share a risk, like "billing" or "account security"), past incidents, adversarial inputs, and counterexamples. Version the cases and their labels, and record where each one came from.

Not every result needs a judgment call. Schemas, citations, state transitions, authorization, and calculations can be checked deterministically, so check them in code. Use expert review where the consequences call for it.

An **LLM judge** (a model grading another model's output) is useful only after you compare it with trusted human judgments on your exact rubric (the written scoring standard) and your cases. Measure how often it agrees, how often it accepts bad answers and rejects good ones, whether answer position or length sways it, and whether it stays stable when the judge model's version changes. Until then, it's an opinion with an API.

Reference labels aren't automatically ground truth either. They can be ambiguous, stale, inconsistent, or already in some model's training data. Keep a record of disagreements instead of quietly picking a winner.

## Compare versions, not anecdotes

A **paired comparison** runs baseline and candidate on the same inputs with the same recorded dependency responses (retrieval results, tool replies), so a difference comes from the change and not from a different day's data. Model output varies from run to run, so run each case more than once; each run is a **trial**. Report counts, the size of the difference, the uncertainty around it, and per-slice results, not one mean.

Write the acceptance thresholds and the hard constraints down *before* you look at the results. After you've seen the numbers, every threshold starts to look negotiable. **Hard constraints** are failures no average can buy back: authority violations, semantic distortions, authorization violations, unsafe effects, missing required evidence.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.01-evals-and-benchmarks) is a small release gate with invented data. Each case holds repeated baseline and candidate trials, and each trial records which of the five checkpoints passed. A `Policy` fixed before the run says how many trials each case needs, how many net paired wins justify a release, and which checkpoints are hard constraints. Here `p` is that policy and `d` is the decision being built:

```go
// Hard constraints are checked per case, not averaged away.
for _, c := range cases {
	for i, t := range c.Candidate {
		// FirstFailure returns the earliest failed checkpoint, so a
		// "good answer" after an authorization failure never counts.
		if f := t.FirstFailure(); f != -1 && p.HardConstrain[f] {
			d.Reasons = append(d.Reasons,
				fmt.Sprintf("%s [%s] trial %d: hard %s failure", c.ID, c.Slice, i+1, f))
		}
	}
}
```

The invented fixture reproduces the opening scene. The candidate's model-checkpoint pass rate goes from 0.40 to 1.00, and it wins three paired cases outright. The gate still rejects it and names the security case. The tests also show the other paths: fix that one case and the candidate releases; too few trials and the verdict is "investigate"; a margin below the one you wrote down beforehand is a rejection, not a judgment call.

It's deliberately small. It counts wins instead of computing confidence intervals, and it takes checkpoint results as given instead of producing them. The point is the shape of the decision, not the statistics.

## Benchmarks measure what they were built to measure

A benchmark measures a defined **construct** (the capability it was designed to test) under its own dataset and scoring rules. That's useful for screening candidate models or spotting a capability worth testing. It doesn't establish reliability in your workflow, language, domain, operations, or permission boundaries.

Before you lean on one, ask whether its task, data distribution, metric, risk of **contamination** (test data leaking into training data), and consequences match production. Then validate the candidate in your full system. A benchmark improvement is a hypothesis about your deployment, not permission to deploy.

So, how do you prove an improvement? Define the claim. Validate the judge. Compare against a baseline on versioned cases. Quantify uncertainty. Inspect the critical slices. Then confirm it in production behind a **guarded rollout**: a limited release with outcome and guardrail metrics and a rollback path.

## Guidelines

1. **Score the five checkpoints separately.** Fail a trial at its first failed checkpoint and don't count later "passes" on it.
2. **Write thresholds and hard constraints before the run.** Commit the policy with the cases so it can't move after you see results.
3. **Run baseline and candidate on the same versioned cases, more than once.** Return "investigate" when variation hasn't been measured.
4. **Block on any hard-constraint failure, by case and slice.** Never let a higher mean outvote an authorization or authority violation.
5. **Check deterministically wherever you can.** Before trusting an LLM judge, measure its agreement with human labels on your rubric.
6. **Treat benchmark gains as hypotheses.** Validate in the full system, then release behind a guarded rollout.

An eval doesn't prove your system is reliable everywhere. It gives you bounded evidence that one version beats another on cases you chose, judged in a way you can defend. Make those bounds visible and the result is worth acting on. Next in the [series](https://substack.com/@soypetetech), I'll pull the pipeline apart further: how to evaluate retrieval, context admission, and tool operations on their own before you judge the whole.
