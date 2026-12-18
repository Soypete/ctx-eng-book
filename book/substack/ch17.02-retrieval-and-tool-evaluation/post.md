---
title: Candidate Recall Went Up. The Answers Didn't.
subtitle: Score the boundaries between finding evidence, admitting it, and acting on it before trusting the final score.
module: ch17.02-retrieval-and-tool-evaluation
mood: confused
scheduled: 2027-04-23
---

We add another way of searching to a support assistant. It finds more of the evidence the questions need. The answers don't improve.

That's the failure I want an evaluation to explain. A question that used to fail can start passing while another starts failing at a different step. Two bugs trade places, and the average politely keeps its mouth shut. In my last post, I argued that a better average isn't permission to ship; here the average doesn't even move, and it still hides two different failures.

My argument: **score each boundary separately, then test the whole path.** Finding evidence doesn't prove the model received it. Choosing the right action doesn't prove the action happened.

## Finding it isn't admitting it

**Retrieval** searches for information and returns **candidates**: passages that might help answer a question. A **route** is a way of searching. Lexical search matches words; vector search looks for similarity in meaning.

Before scoring either, define what counts as evidence. Are you evaluating whole documents, passages, or individual assertions? Choose a unit and a bounded set of required evidence for each task: the material a correct answer depends on. Otherwise, “we found more” has no stable denominator.

**Recall** is the share of that required evidence you found. I want separate measurements for separate boundaries:

- **Candidate recall:** which required evidence appeared in the search results?
- **Admission recall:** which required evidence entered the model's input?

**Admission** decides which candidates enter that input. Evidence that loses its place here cannot help the model, however good the retrieval report looks.

The invented support example linked below makes this failure concrete. Adding vector search finds the refund policy for a paraphrased question that lexical search missed. But for another question, it adds a refunds blog post and an old wiki policy copy. The blog post displaces the required policy from the limited space available. The model receives an order record and the wrong supporting material.

The example merges candidates using supplied scores and admits the highest-scoring allowed passages. Those scores are fixtures: deliberately controlled test inputs. This isn't evidence that combining real search systems that way is a sound ranking policy. It's a demonstration that more candidates can leave the final input worse.

The next change belongs at admission. Test whether the policy retains the required authoritative evidence, and record why it excludes anything else. The example exposes that requirement; it doesn't implement or prove a production ranking fix. I'd rather have that honest diagnosis than announce that another ranking component will solve it.

## Allowed, authoritative, and judged are different checks

**Authorization** asks whether this user may see a passage. **Authority** asks whether it is a source of truth for this task. Relevance answers neither question.

In the example, authorization filtering happens after candidate collection and before admission. A restricted result is counted as blocked. It doesn't quietly disappear from the evaluation, and it doesn't enter the model's input.

Authority needs its own evaluation too. A passage resembling a refund policy isn't sufficient evidence that it is the applicable policy. Measure source authority, **provenance**—where evidence came from—and freshness alongside relevance. Record which required evidence was excluded and why. That gives you something to investigate when a plausible copy displaces the evidence the task actually requires.

The example has a narrower contract: required passage identifiers determine whether admission succeeded. It does not independently verify authority, provenance, or freshness. Its “final admission” failure locates the missing evidence; it doesn't diagnose every reason the selection policy was wrong.

A **relevance judgment** is a label saying whether a candidate is relevant to a particular question. Those labels are incomplete. Start with a reviewable table of question, passage identifier, and judgment, drawing candidates from several search systems and human search. Keep **unjudged** as an explicit category for candidates nobody has assessed. Don't turn missing labels into negative labels, or describe the labeled set as exhaustive truth.

For the evaluation record, keep the distinctions queryable:

| Record | What it lets you check |
|---|---|
| Required evidence for the task | The bounded denominator for recall |
| Candidate identifiers | Whether retrieval found that evidence |
| Blocked identifiers | What authorization excluded |
| Admitted identifiers and exclusion reasons | What reached the model and what was lost |
| Judgments, including unjudged items | Which relevance claims have actually been assessed |
| Source authority, provenance, and freshness checks | Whether relevant evidence is suitable for the task |

## Give the model the right evidence as a control

An **ablation** changes or removes part of the system while holding the comparison steady. **Oracle evidence** means supplying exactly the required evidence, bypassing retrieval.

Compare oracle evidence, no retrieval, each search route alone, their combination, and the production policy against the same model inputs. That separates problems acquiring and selecting evidence from problems interpreting it. It also asks whether extra candidates earn their cost.

There is an important limit in this example: its model is a deterministic stand-in that succeeds when the required evidence is admitted. The oracle pass checks that controlled evaluation setup. It cannot end the “do we need a bigger model?” conversation about a real system. With a real model, oracle evidence helps investigate whether interpretation still fails when acquisition is removed from the path.

## Choosing the refund isn't completing the refund

The same boundary problem appears after the model responds. An **operation** is an action outside the model: an API request, database write, workflow transition, or human handoff. A **tool** exposes an operation to the model.

Selecting the refund tool is only a selection result. Check the arguments, the user's authorization and permitted scope, and the intended effect separately.

An **idempotency key** identifies an intended effect so retries don't duplicate it. A **postcondition** is the state that must hold after the operation. The **provider** is the external system performing it. A provider's success response is not proof that the postcondition holds.

The example's simulated provider can acknowledge a refund without changing state. Its postcondition check reads the simulated order state separately from the acknowledgement. That catches a failure every earlier check passed. The example does not model delayed state visibility; a production operation contract also needs deadlines, retry classification, and handling for ambiguous outcomes.

![A question passes through candidate retrieval, authorization filtering, final admission, model interpretation, operation checks, and an external effect and postcondition before reaching the outcome.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.02-retrieval-and-tool-evaluation/diagram-1.png)

*Notice that both finding evidence and choosing an operation still leave later boundaries to check.*

## Put the first failure in the report

A **trace** records what happened during a run. An **evaluation case** defines the task, its required evidence, and its expected operation.

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.02-retrieval-and-tool-evaluation) compares oracle evidence, lexical search, and lexical plus vector search. This excerpt starts its first-failure check; `c` is the case and `t` is the trace. `Actor` represents the user, and `Provider` is the simulated order system:

```go
// firstFailure walks the boundaries in order. A pass at one stage is not
// evidence for the next, so the first failing stage is where to look.
func firstFailure(c Case, t Trace, a Actor, p *Provider) string {
	switch {
	case !containsAll(t.Candidates, c.Required):
		return "candidate retrieval"
	case !containsAll(t.Admitted, c.Required):
		return "final admission"
	case !t.Answered || t.Proposal == nil:
		return "model interpretation"
	case t.Proposal.Name != c.Expected.Name:
		return "operation selection"
```

The function continues with argument, authorization, idempotency, and postcondition checks. Its report makes the failure moving between retrieval and admission visible alongside the aggregate scores.

Use simulated or sandboxed providers for destructive tests. Diagnostic replay—running recorded inputs again to inspect a failure—must not execute live effects. Start with these deterministic checks, then add controlled workflow scenarios, repeated model evaluations, and guarded production measurement. Each layer catches failures the others don't.

## Guidelines

1. **Define the evidence unit and required set for each task before computing recall.**
2. **Report candidate and admission recall separately, with excluded evidence and reasons.**
3. **Record blocked and unjudged candidates separately, and evaluate authority, provenance, and freshness.**
4. **Run oracle and route ablations; state what the model under test can actually prove.**
5. **Validate operation arguments, authorization, scope, and idempotency, then verify the postcondition.**
6. **Keep destructive tests simulated or sandboxed, and prevent replay from triggering live effects.**

A flat final score can hide failures trading places. I want the report to name where evidence stopped helping or an operation stopped matching its contract, so the next change has a specific job. Next in the [context engineering series](https://substack.com/@soypetetech): turning those failures into regression scenarios we can rerun.
