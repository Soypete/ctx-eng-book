---
title: Your Diagnosis Should Outlive the Model
module: ch15.04-context-engineering-as-the-research-phase
scheduled: 2027-04-12
mood: professor
---

A team fine-tunes its support model (trains it further on its own examples) because it keeps quoting the wrong refund window. The numbers improve. Six months later a better base model ships, they swap it in, and the wrong refund window comes back. Nobody can say why the first fix worked, because the only record of the diagnosis was the training run.

That story is invented, but the shape is common enough that I want to name it. The team treated the model change as the fix. The actual work, figuring out *why* the answers were wrong, was never written down anywhere that would survive the next model.

This is the last post in my [context engineering series](https://substack.com/@soypetetech) on when to change the model itself. The previous one compared distilled models (smaller models trained to imitate a larger one) and specialized models against the same production contract. This one is about what comes before and after any of those choices. My argument: context engineering is the research phase for model work. It produces the diagnosis, the contracts, and the evaluations that any model change needs, and those outlast the change.

## Make the failure observable before you blame the model

**Context engineering**, as I use it, is the work of deciding what information, rules, and tools a model gets for a task, and checking that they are right. I split that work into three layers:

- **Lexicon** is the evidence: which sources are eligible, how fresh they are, who is authoritative, and where each value came from (its **provenance**).
- **Semantics** is meaning: schemas, identifiers, relationships, and definitions. Is "refund window" a field, or a sentence buried in a PDF?
- **Pragmatics** is purpose and permission: what the user is trying to do, what the system may say or do on their behalf, and what shape the output must take.

Around those sit retrieval, authorization, orchestration (the workflow state and the code that assembles the context), and evaluation. I call each of these a **boundary**: a place where the system, not the model, decides what gets through.

The refund team skipped all of that. Maybe the retriever pulled last quarter's policy. Maybe the window lived in two documents that disagreed. Maybe the model was answering for a customer tier it had no rule for. Each of those is a system failure that fine-tuning can paper over for one model and then lose.

First, check the grader. If your **evaluator**, human or automated, doesn't agree with authoritative judgments, every experiment after it is measuring noise.

Then separate the retriever, the documents, and the missing rule with an **ablation**: change one input, hold everything else fixed, and see whether the failure rate moves on cases the change wasn't tuned on (a **held-out** set). Pin the authoritative policy as the only eligible source. Add an explicit `refund_window_days` field. Put the refund action behind a typed **tool** (an application operation the model can ask to call) with an authorization check. If the failure moves when one of those changes, you found a system boundary, and the fix belongs there.

## Keep an evidence packet, not just a better prompt

The output of this phase is a record I call an **evidence packet**. Each experiment in it says four things: what changed, what evidence was expected to move, what actually moved, and what remains uncertain.

![A reproduced failure and verified evaluator feed controlled ablations; a failure that moves is fixed at that boundary, and only a failure that stays after every boundary is tested justifies a model intervention. Both paths write to the evidence packet before release.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.04-context-engineering-as-the-research-phase/diagram-1.png)

*Notice that the model intervention is one exit from the loop, not its starting point, and both exits write to the same packet.*

This is a decision gate, not a mandatory build order. A narrow classifier can be cheaper than elaborate retrieval. Swapping to a different model can beat months of adaptation. I'm not saying "build every layer first." I'm saying don't *conclude* the model is the problem until you've tested the hypotheses that point elsewhere. Order the experiments by what they're likely to teach you, how bad the failure is, and what each fix costs to keep running. Reversible changes go first.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.04-context-engineering-as-the-research-phase) turns that gate into a function. It runs no model; the failure rates are invented. Each `Experiment` holds the boundary it tested and the held-out failure rate before and after:

```go
if !evaluatorVerified {
	return "verify the evaluator against human or authoritative judgments first"
}
for _, e := range packet {
	tested[e.Boundary] = true
	// If the failure moves when an input changes, the cause is in the system.
	if e.Moved(tol) {
		return "keep debugging the " + string(e.Boundary) + " boundary"
	}
}
// ...then refuse a model conclusion while any required boundary is untested.
```

The tests assert the four outcomes: an unverified evaluator blocks everything, a failure that moves stays a system problem, untested boundaries block the model conclusion, and only a stable gap across every boundary makes a model intervention credible.

## Training does not move the boundaries

Say the packet comes back clean: authoritative sources, explicit fields, authorized tools, valid workflow state, a trusted evaluator, and the failure is still there. Now a model intervention is credible. Pick the smallest one that addresses the diagnosed cause, evaluate it on held-out **slices** (subsets such as one customer tier or language) and on deliberately injected failures, and ship it with versioning and rollback.

Then keep every boundary you built. An **adapted** model, one you've trained further for your task, still needs fresh evidence, scoped retrieval, authorization, typed tools, durable state, provenance, and evaluation.

Training might raise the rate at which the model proposes a valid action. It doesn't give that action authority. Distillation might cut inference cost. It doesn't make the smaller model's claims authoritative. A specialized extractor might improve a metric. Its output is still derived data until something validates it.

What lasts isn't a particular retriever or state schema. Those should evolve. The durable investment is the explicit contract: which sources are eligible, what fields mean, who may do what, which state transitions are legal, which evaluation cases matter, and where each value came from. That contract is what you run the next model through.

## Keep changing facts out of the weights

Back to the refund window. It's a fact that changes, it belongs to a policy version, and somebody may need to cite it or correct it next quarter. Model **weights**, the learned parameters that training changes, can't give you any of that. You can't cite a weight, version it per customer, or delete one record from it.

So don't use training as the primary store for prices, permissions, customer records, policy versions, or anything that needs a citation or a deletion. Those need governed state with freshness and provenance. Training fits stable behavior: a bounded task pattern whose improvement you can demonstrate on held-out cases. The example's `Placement` function encodes that split, and its test fails if a price or permission is marked as a training candidate.

## Guidelines

1. **Verify the evaluator before any experiment.** Check it against human or authoritative judgments on a sample, and stop if it disagrees.
2. **Change one boundary at a time on held-out cases.** Record what changed, what you expected to move, what moved, and what is still uncertain.
3. **Treat a failure that moves as a system bug.** If changing a source, field, policy, or workflow moves the failure rate, fix it there instead of training it away.
4. **Don't conclude "model problem" with boundaries untested.** Lexicon, Semantics, Pragmatics, and orchestration each get at least one ablation first.
5. **Keep authorization, provenance, and evaluation after any model change.** Run the adapted model through the same contract and tests as the one it replaced.
6. **Keep prices, permissions, customer records, and policy versions out of training data.** Serve them from governed state that you can version, cite, and delete.

Model modification is one implementation choice inside a reliable system. It isn't the moment systems engineering ends. If your diagnosis lives only in a training run, you'll pay for it again with the next model. Next in the [series](https://substack.com/@soypetetech), I'll start on observability: tracing how context gets assembled, from source to outcome, so you can see which boundary a failure crossed.
