---
title: A Better Average Is Not Permission to Ship
subtitle: An evaluation earns a release decision only when its evidence covers the path from context to outcome.
module: ch17.01-evals-and-benchmarks
mood: professor
scheduled: 2027-04-21
---

The new version wins on answer quality, and the team is drafting the release note. On an account-security case, it wrote an excellent answer from a document the user was never allowed to see. The dashboard calls that an improvement.

That scenario is invented. The problem is what the score leaves out: a correct answer cannot compensate for an unauthorized source. I want an evaluation that can tell me which kind of wrong I'm about to ship.

This is part of my [context engineering series](https://substack.com/@soypetetech), about the information an AI system needs and the software that decides what it sees. The last post covered production signals that tell you something changed; those signals hand you a hypothesis. This post is about testing one.

An **evaluation**, or **eval**, runs a system against cases and judges the results. The version we're comparing against is the **baseline**; the proposed change is the **candidate**. An eval result is a bounded claim: this version performed better on these cases, judged this way, with this uncertainty. Make those boundaries visible before asking anyone to trust the result.

**Context** is the information the model sees: instructions, retrieved documents, user data, and tool results. My argument is that the claim must cover the whole path from that context to the outcome. Report the checkpoints separately, then let rules fixed before the run decide whether to ship.

## Ask five different questions

I organize the evaluation around these checkpoints. The parenthetical names connect them to the diagram and code:

1. **Found the right, permitted sources?** (*Lexical coverage and authority.*) Check required sources and facts, including whether the selected information is authoritative, current, and authorized. A plausible copy isn't necessarily the right copy.
2. **Kept the facts intact?** (*Semantic correctness.*) Check identity, relationships, qualifiers, uncertainty, and time as information moves into the answer.
3. **Allowed for this user and purpose?** (*Pragmatic authorization and action validity.*) Check whether the response or proposed operation is permitted, including its arguments, scope, and side effects.
4. **Produced a good answer?** (*Model quality.*) Given the admitted context and constraints, check the answer against the written scoring standard, or **rubric**.
5. **Actually delivered the result?** (*Outcome reliability.*) Check whether the intended user-visible result or valid state change happened, with acceptable latency, cost, and recoverability.

Source authority asks which information deserves to govern the answer. Authorization asks whether this user may use it or receive the result. Source permission belongs in the first checkpoint; permission for the response or action belongs in the third. The opening leak can implicate both. Calling it one failure must not erase the other.

This is diagnostic order, not a timeline every application follows. A system can retrieve and act repeatedly. The question remains whether an earlier boundary failure makes a later score invalid. Good prose doesn't repair missing evidence, and a valid output isn't a successful outcome if it never gets saved or delivered.

A **release gate** turns those results into release, reject, or investigate using rules written before the run. **Hard constraints** are failures that block release regardless of the average: authority violations, semantic distortions, authorization violations, unsafe effects, or missing required evidence, where appropriate. One run of a case is a **trial**; paired wins compare the versions on the same cases. The improvement margin is how much better the candidate must do. A **guarded rollout** is a constrained production release used to confirm the result.

The gate should name the failing case and its **slice**: a subset sharing a risk or concern, such as billing or account security.

![Five diagnostic checkpoints feed a release gate with predefined rules for rejection, investigation, or release.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.01-evals-and-benchmarks/diagram-1.png)

*Notice that answer quality is only one checkpoint; the gate also requires sufficient trials, a predefined improvement margin, and no blocking failure.*

## Make the evidence inspectable

Start with the production decision: what outcome must happen, which failures matter, and for whom? Build cases from representative traffic, incidents, adversarial inputs, and counterexamples. Include the important slices explicitly.

For each case, record where it came from, why it was included, what behavior is expected, and the version of every label. Specify expected sources and authority, preserved meaning, permitted responses or operations, the rubric, and the terminal outcome. Those expectations give each checkpoint something to check.

Authorization doesn't need a model's opinion. Define the permitted response or operation for the actor, then check the actual result against it in code. Do the same wherever schemas, citations, calculations, state transitions, and operation effects permit deterministic checks. Use expert review where consequences require it.

For the opening case, what evidence establishes the user's permission? Which source and permission versions make that judgment reproducible? Current as of when? If those answers are missing, what exactly does a passing label establish?

The labels need scrutiny too. They can be ambiguous, stale, inconsistent, or leaked into training. Keep disagreement and adjudication records—the decisions made when reviewers disagree—instead of quietly picking a winner.

An **LLM judge** is a model grading another model's output. Compare it with trusted human judgments on the exact rubric and cases before relying on it. Measure agreement, acceptance of bad answers, rejection of good ones, sensitivity to answer position and length, and stability when the judge version changes. Until then, it's an opinion with an API.

## Compare the change you actually made

A **paired comparison** gives baseline and candidate the same cases, inputs, and captured dependencies: recorded retrieval results and tool replies. That makes the comparison about a specified change rather than two different sets of circumstances.

But what if retrieval is the change? Would replaying the old retrieval results bypass the very behavior you're evaluating? Which responses should remain fixed, and which must be produced by each version? Answer those questions before calling the comparison evidence about the whole system. The boundary of the experiment is part of the claim.

When output varies between runs, repeat trials or otherwise characterize that variation. Report counts, the size of the difference, uncertainty, and results by slice. Write acceptance thresholds and hard constraints before seeing the results. Afterward, every threshold starts looking negotiable.

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.01-evals-and-benchmarks) demonstrates a release gate with invented data. A case contains an ID, slice, and baseline and candidate trials. Each trial contains pass/fail results for the five checkpoints. Its method below finds the first failure in diagnostic order:

```go
// FirstFailure returns the earliest failed checkpoint, or -1 if all passed.
// A failure at an earlier boundary invalidates the scores after it.
func (t Trial) FirstFailure() Checkpoint {
	for c := Lexical; c <= Outcome; c++ {
		if !t.Pass[c] {
			return c
		}
	}
	return -1
}
```

Here `Lexical` through `Outcome` are the checkpoint names introduced above. This method orders checkpoint results; it doesn't reconstruct a timeline of repeated retrievals and actions.

The gate first checks whether enough trials exist under its predefined policy. If not, it returns `investigate`. Otherwise, it checks each candidate trial's first failure against the policy's hard constraints and compares paired outcome wins against losses. A blocking failure or insufficient margin produces `reject`.

In the example's invented data, the candidate's better answers still earn a rejection naming the security case. It marks that case as a response-authorization failure at the third checkpoint; it doesn't separately model the source-permission failure. That simplification matters when adapting the example.

So do its other limits. Checkpoint results are supplied, not computed. The program counts wins; it doesn't estimate uncertainty, establish a defensible sample size, or calibrate a judge. Net wins demonstrate the decision structure, not statistical sufficiency. The full program includes tests for rejection, release, insufficient trials, and an unmet margin. Use those paths to understand the gate before connecting it to your own evidence.

## Keep benchmark claims bounded too

A **benchmark** measures a defined capability under its own dataset and scoring protocol. It can screen models or reveal something worth testing. It doesn't establish reliability in your workflow, language, domain, operations, or permission boundaries.

Ask whether its task, data distribution, metric, consequences, and contamination risk—test data leaking into training—match your deployment. Then evaluate the candidate in the full system. A benchmark improvement is a hypothesis, not permission to deploy.

## Guidelines

1. **Report each checkpoint separately.** Identify earlier failures that invalidate later scores before aggregating results.
2. **Record case provenance and label versions.** Include expected sources, permissions, behavior, and outcomes; retain disagreements.
3. **Define the comparison boundary.** Use paired cases and identify whether recorded dependencies actually exercise the proposed change.
4. **Predefine thresholds and hard constraints.** Reject blocking failures even when answer quality improves.
5. **Characterize variation and validate judgment.** Report uncertainty and slice results; compare model judges with trusted human judgments.
6. **Confirm improvements under guarded rollout.** Treat benchmark gains and offline gate decisions as bounded evidence.

I don't need an eval to promise reliability everywhere. I need it to say what changed, what evidence supports that claim, and which failures still block release. A better average answers none of those questions by itself. Next in my [context engineering series](https://substack.com/@soypetetech): evaluating retrieval, context admission, and tool operations separately before judging the whole.
