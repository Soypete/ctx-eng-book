---
title: Prove It's the Model Before You Fine-Tune
subtitle: Reproduce the failure and test the system around the model before you change its weights.
module: ch15.01-diagnosing-model-problems
mood: confused
scheduled: 2027-04-05
---

The assistant keeps quoting an old refund limit. The current policy is in its context, and a bigger model gives the right answer. Ship it?

I would want to know what else was in that context. In this invented failure, a superseded policy appears before the current one. Maybe the smaller model followed the stale copy. That's a hypothesis to test, not a diagnosis we get for free because the bigger model passed.

**Fine-tuning** means retraining a model's **weights**, its learned parameters, on examples. Before I pay for that, I want evidence that the problem belongs there. A model change can look like a fix while leaving the broken evidence pipeline intact.

The previous post in my [context engineering series](https://substack.com/@soypetetech) argued for choosing an extraction pipeline against explicit requirements; those requirements now become the starting point for diagnosing failures.

**Context engineering** means deciding what information and instructions a model receives and what the surrounding software enforces. My rule is simple: test that software and its evidence before making the model the primary experiment.

## Make the failure reproducible

“The model had the right document” is not enough. The passage could be buried, contradicted, malformed, unauthorized, or cut while the final context was assembled. Presence is not usability.

Start with the unit you're evaluating: one question, one extraction, or one workflow run. Write down the expected behavior, acceptable error, and consequence of getting it wrong. Repeat the test across runs and **slices**, the subsets of cases that matter, such as document types or languages. Record the baseline result and the threshold a fix must meet. A failure you saw once is an anecdote, not a training specification.

A **run manifest** is the record that lets you reconstruct what happened in an attempt. Keep the input, eligible evidence, retrieved candidates, final context, prompt and model versions, tool outcomes, workflow state changes, and the **evaluator** result—the verdict from the check that scores the answer.

For the refund case, here's what that record needs to make visible:

| Part of the run manifest | What I need to inspect |
|---|---|
| Input and expected behavior | The refund question and the authoritative answer |
| Eligible evidence | Which policy sources were available and permitted for this run |
| Retrieved candidates | Whether the superseded and current policies both appeared |
| Final context | Which passages actually reached the model, in what order |
| Versions and execution | Prompt and model versions, tool outcomes, and workflow state changes |
| Evaluation | The answer, verdict, and whether it met the required threshold |

For each experiment, add the boundary changed, the replacement evidence or tool result supplied, the expected diagnostic signal, and the outcome. Otherwise, “the new model fixed it” might mean “we quietly changed the test.”

## Work from evidence toward the model

An **ablation** is a controlled experiment that changes one part of the system and measures the result. I use this order because each boundary can produce a failure that looks like a model problem:

1. **Evidence, or Lexicon:** check eligibility, authority, freshness, identity, and **provenance**, the record of where the evidence came from. For the refund case, start by checking whether that superseded policy belongs among the eligible evidence at all.
2. **Meaning, or Semantics:** check that identifiers, relationships, definitions, and expected data structures are explicit. Don't make the model guess what a field means.
3. **Purpose and policy, or Pragmatics:** identify who is acting, the required output, and what actions software permits. Proposing a refund and being authorized to issue it are separate checks.
4. **Retrieval and assembly:** inspect selection, ranking, filters, formatting, placement, and anything lost or contradicted when the context was built.
5. **Orchestration:** check the software that sequences steps, manages state, retries, and calls tools. Substitute known-good tool results or deterministic steps—code with prescribed behavior—to isolate execution failures.
6. **Evaluation:** verify the scoring check against authoritative or human judgments. Check withheld cases, decisions to abstain, and actual consequences. A wrong label makes every model look broken.

![A reproduced failure and run manifest move through evidence, meaning, policy, retrieval, orchestration, and evaluation before a system fix or model comparison.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.01-diagnosing-model-problems/diagram-1.png)

*Model comparison comes after the system checks; an unresolved failure can still implicate the task or evaluator.*

Turn those checks into interventions you can run:

| Change from the baseline | Improvement points toward |
|---|---|
| Supply a short, authoritative passage directly | Retrieval or context assembly |
| Supply a typed schema (explicit field names and types) and a validator that checks it | The interface or output format |
| Substitute a known-good tool result | The tool or its observation |
| Execute the same decision in a deterministic workflow | Sequencing or state |
| Supply an oracle demonstration—a reference solution | Instructions or representation |
| Compare capable models under identical context | A possible model capability problem |

These are signals, not proofs in isolation. Confirm improvements on **held-out examples**, cases you did not use while debugging. If several models still fail, revisit the task definition and evaluator. If one succeeds, switching may be cheaper than training the weaker one.

## Put the refund hypothesis into code

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.01-diagnosing-model-problems) uses invented documents and fake models to demonstrate the experiment order. It makes no model calls. Its smaller fake model follows the first matching document; its larger fake model selects the newest version. Those are programmed behaviors, not claims about real models.

The baseline supplies stale records before current ones. This replacement supplies only authoritative records. Here, `Question.Keys` identifies the facts needed, `Doc` carries a key, version, and value, and `current` maps each key to its current authoritative record:

```go
// authoritativeOnly supplies the short, authoritative passages directly.
func authoritativeOnly(q Question) []Doc {
	var docs []Doc
	for _, k := range q.Keys {
		docs = append(docs, current[k])
	}
	return docs
}
```

Keep the model unchanged and replace the context with this function. In the refund test, that alone fixes the answer. The larger fake model also passes with the original context, but its success cannot erase the evidence that changing the supplied passages fixed the failure.

The program records each intervention separately against the baseline and selects the first passing system intervention before considering the model comparison. That verdict identifies where to investigate; it does not establish a unique cause. The example demonstrates a direct-passage intervention, not every boundary check above.

For the refund ticket, I would return to source eligibility and freshness, then retrieval and assembly. The direct passage is a diagnostic replacement, not a finished production filter. “Use a bigger model” leaves the stale evidence unexplained.

## Earn the model change

After those checks, distinguish the failure you're left with. Missing or changing **knowledge** belongs in retrieval or tools; weights are a poor place to maintain freshness and provenance. Repeated **behavior**, such as terminology or narrow formatting, can justify adaptation after testing schemas and **constrained decoding**, which restricts generation to valid tokens for a format. A bounded **capability** failure remains a candidate for model work when authoritative context and valid interfaces still leave a stable error pattern.

Enforcement stays in software. Authorization, spending limits, and exact side effects do not become model responsibilities because training reduces invalid proposals. If downstream code requires deterministic output, use typed outputs, validators, and deterministic code.

Before changing weights, write down the baseline, required threshold, failing slices, error categories, interventions, and model comparisons. Record whether training data represents the desired behavior and where it came from. Include expected regressions, maintenance costs, rollback, and **shadow evaluation**: running the candidate alongside the existing model without serving its answers. Held-out evaluation must detect both improvement and damage.

## Guidelines

1. **Define and reproduce the failure.** Record the evaluation unit, expected behavior, tolerance, consequence, baseline, and required threshold; repeat across named slices.
2. **Preserve a run manifest for each experiment.** Include eligible evidence, final context, versions, execution outcomes, and the evaluator's verdict.
3. **Check evidence eligibility and freshness before ranking.** Establish which sources belong in the run before interpreting their placement.
4. **Change one boundary at a time.** Record the intervention and confirm its result on held-out examples before crediting a model swap.
5. **Verify the evaluator.** Compare its judgments with authoritative or human judgments before treating persistent failure as a capability limit.
6. **Document escalation before training.** Include data provenance, regression checks, rollback, and shadow evaluation; keep enforcement in software.

I want the refund ticket to end with evidence about the failing boundary. A model change earns its place when a valuable, stable failure survives the system checks. Next in the [series](https://substack.com/@soypetetech): full fine-tuning versus LoRA, an approach that trains a smaller update while keeping the original weights fixed, using this diagnosis as the training and evaluation contract.
