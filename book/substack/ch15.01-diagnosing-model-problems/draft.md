---
title: Prove It's the Model Before You Fine-Tune
module: ch15.01-diagnosing-model-problems
scheduled: 2027-04-05
mood: confused
---

The assistant keeps quoting a $250 refund limit. The policy says $500. Someone opens a ticket titled "fine-tune the model on our refund policy," and someone else notices that a bigger model gets it right. Ship it?

This is an invented failure, but the shape is real. The current policy was in the context the whole time. So was the old one, ranked first. The small model trusted the first copy it saw; the larger model happened to prefer the newer version. **Fine-tuning** either one, retraining the model's **weights** (the learned parameters) on examples, would have papered over a retrieval bug, and the bug would still be there for the next question.

This post is part of my [context engineering series](https://substack.com/@soypetetech). **Context engineering** is the work of deciding what information, structure, and rules a model receives and what the surrounding software enforces. The last post argued that the cheapest reliable extraction pipeline is a replaceable policy proven against explicit outcome constraints. This one asks the question that comes up when a failure survives all of that engineering: when is it actually the model?

My answer: changing the model is the residual decision. You earn it by showing that a valuable, stable failure remains after you have tested everything around the model, one boundary at a time.

## "The model had the right document" is not a diagnosis

A passage being present is not the same as a passage being usable. It can be buried under a stale copy, malformed by serialization, missing a permission check, contradicted by another source, or cut during assembly. Each of those looks like "the model got it wrong" from the outside.

So start by defining the failure. Name the **evaluation unit** (one question, one extraction, one workflow run), the expected behavior, how much error you tolerate, and what a wrong answer costs. Then reproduce it across repeated runs and across the **slices** that matter, the subsets of traffic you care about, like customer tier, document type, or language. A failure you saw once is an anecdote.

Keep a **run manifest** for every attempt: a record of the input, the evidence the run was eligible to see, the retrieved candidates, the final context the model received, the prompt and model versions, tool outcomes, state transitions, and the evaluator's verdict. Without it, you cannot tell whether a later "fix" changed the system or just changed the test.

## Test the boundaries in order

An **ablation** is an experiment that changes exactly one part of the system and measures the result. Run them in order, starting with the parts furthest from the weights. I organize context into three layers:

- **Lexicon** is the evidence itself: is the source eligible, authoritative, fresh, and actually available to this run?
- **Semantics** is meaning: are schemas, identifiers, relationships, and definitions explicit, or is the model inferring them from prose?
- **Pragmatics** is purpose: who is acting, what output contract applies, and where does a model's proposal end and an allowed effect begin?

After those come retrieval and assembly (ranking, filters, placement, what got cut), orchestration (state, sequencing, retries, tool calls), and finally the **evaluator**, the check that scores the output. Verify the evaluator against authoritative or human judgments too. A wrong label makes every model look broken.

![A reproduced failure moves through Lexicon, Semantics, Pragmatics, retrieval, and orchestration before the evaluator decides between a system fix, a model comparison, or a suspect evaluator.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.01-diagnosing-model-problems/diagram-1.png)

*Notice that model comparison is one of three exits, and it is reached only after every system boundary has passed.*

Each boundary has a controlled intervention, and each improvement points somewhere specific:

| Intervention | If it fixes the failure, suspect |
|---|---|
| Supply a short, authoritative passage directly | retrieval or context assembly |
| Replace prose with a typed schema and validator | the interface or output format |
| Replace a tool result with a known-good fixture | the tool or its observation |
| Run the same decision as a deterministic workflow step | orchestration or state |
| Give an **oracle** demonstration (a reference solution) | instructions or representation |
| Compare capable models under identical context | possibly model capability |

These are signals, not proofs. Change one variable at a time and confirm on **held-out** examples, ones you did not look at while debugging. If several models fail after every boundary has passed, the task definition or evaluator may still be wrong. If one model succeeds, training the weaker one might help, but switching may be cheaper.

## Make the order executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.01-diagnosing-model-problems) reproduces the refund-limit failure with fake models and invented documents. It does not call a real model. Each `Intervention` changes one part of a baseline run, and each result becomes one line of the run manifest. The ordering is the point:

```go
// System boundaries are tried before the model comparison,
// so a model swap that also passes cannot override them.
for _, e := range rep.Experiments[:len(system)] {
	if e.Passed {
		rep.Verdict = "fix the system boundary: " + e.Boundary
		return rep
	}
}
if rep.Experiments[len(system)].Passed {
	rep.Verdict = "possible model capability problem: compare models or adapt"
	return rep
}
rep.Verdict = "nothing passed: suspect the task definition or the evaluator"
```

The tests cover the three exits. In the buried-passage case, the larger model passes too, and the verdict still says retrieval, because supplying the authoritative passage alone fixed it. In a case where the answer requires combining two facts, oracle context does not help and only the larger model passes, so the verdict is a *possible* capability problem. When the expected answer itself is wrong, nothing passes and the evaluator is suspected before anyone mentions training.

## Separate knowledge, behavior, and capability

Once a failure survives the ablations, classify it before you pick a fix.

**Knowledge**, meaning facts that are missing or change over time, belongs in retrieval or tools. Weights are a poor place to keep freshness and provenance, the record of where a fact came from. Next quarter's refund limit should not require a training run.

**Behavior**, meaning a repeated output style, terminology, or narrow format, can be a candidate for adaptation once you have tried schemas and **constrained decoding** (restricting generation to valid tokens for a format).

**Capability**, a bounded skill the model cannot perform, is a model problem only when oracle context, valid interfaces, and enough compute still leave a stable error pattern.

Then there is a fourth category that never belongs in weights: enforcement. Do not train a model to enforce authorization, spending limits, legal invariants, or exact side effects. Fine-tuning can reduce invalid proposals; it cannot make them impossible. Training also cannot make prose deterministic. If downstream code needs determinism, use typed outputs, validators, and deterministic code.

## Write the escalation down before touching weights

Before modifying a model, record:

- the baseline and the required threshold;
- the failing slices and an error taxonomy;
- every context, interface, tool, and workflow ablation you ran;
- the candidate model comparisons;
- where training data would come from, and its provenance;
- the expected regression and maintenance costs; and
- a rollback plan and a **shadow evaluation** plan (running the new model beside the old one without serving its answers).

Model modification is justified when a stable, valuable failure remains after those checks, the training data represents the behavior you want, and a held-out evaluation can detect both improvement and regression. That is not context engineering giving up. It is context engineering producing the diagnosis and contract any model change needs.

## Guidelines

1. **Reproduce before you assign.** Require a failure to repeat across runs and named slices before anyone files a model ticket.
2. **Keep a run manifest for every experiment.** Record the final context, versions, tool outcomes, and evaluator result so a fix can be audited.
3. **Change one boundary per experiment.** Reject any ablation that swaps both the context and the model in the same run.
4. **Test system boundaries before the model.** Run the direct-passage, typed-schema, fixture, and workflow interventions before a model comparison counts as evidence.
5. **Verify the evaluator before blaming every model.** When nothing passes, check the labels against authoritative or human judgments first.
6. **Keep facts and enforcement out of weights.** Route changing facts through retrieval or tools, and enforce authorization and limits in code.

The refund-limit ticket should have been closed with a ranking fix, not a training job. Next in the [series](https://substack.com/@soypetetech), I'll look at what happens when the diagnosis really does point at the model: full fine-tuning versus LoRA (training a small add-on to frozen weights instead of all of them), and why the specification you built here becomes the training and evaluation contract.
