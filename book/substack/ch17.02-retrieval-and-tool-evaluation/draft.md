---
title: Candidate Recall Went Up. The Answers Didn't.
module: ch17.02-retrieval-and-tool-evaluation
scheduled: 2027-04-23
mood: confused
---

We add a second way of searching to the support assistant. It now finds every document the test questions need, up from 75%. The end-to-end score doesn't move at all.

That's not a rounding error. One question that used to fail now passes, and one that used to pass now fails, at a completely different step. The average stayed flat because two bugs traded places. If all you have is the end-to-end number, you can't see either of them.

The example is invented and small on purpose. In the previous post in my [context engineering series](https://substack.com/@soypetetech), I argued that "it got better" is a bounded claim about a whole pipeline, from finding the right information to producing the right outcome. This post zooms in on the two ends of that pipeline that most often hide behind one score: **retrieval** (getting information into the model) and **operations** (the actions the system takes in the world).

My argument: score every boundary separately before you score the whole thing. A pass at one stage is not evidence that the next stage worked.

## "Recall" has more than one meaning

**Retrieval** is the step that searches your documents, tables, or APIs and returns **candidates**: passages that might be relevant. A **route** is one way of searching. A lexical route matches words. A vector route matches meaning, so "money back" can find a document that says "refund."

**Recall** is the share of the required evidence (the passages a correct answer depends on) that you found. The trap is that there are two recalls, and teams usually report the easy one:

- **Candidate recall:** did any route return the required evidence?
- **Admission recall:** did that evidence actually make it into the prompt the model read?

Between those two sits **admission**, the decision about which candidates fit in the prompt's limited space. Usually that's "sort by score, keep the top few." It's also where good evidence quietly loses to plausible evidence.

Here's what happened in the example. The support assistant has two passages of room. On the paraphrased question ("can I get my money back?"), the lexical route never found the refund policy. Adding the vector route fixed that. On the plainly worded question, the vector route also found a refunds blog post and an old wiki copy of the policy. The blog post scored higher than the current policy, so the policy fell out of the top two. The model answered from the order record and a blog post. More candidates, same outcome, different failure.

![A question and its user flow through candidate retrieval, an authorization filter that blocks some candidates, final admission, model interpretation, operation checks, and the external effect with its postcondition before reaching the outcome.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.02-retrieval-and-tool-evaluation/diagram-1.png)

*Notice that finding a candidate and admitting it are separate boxes. Most retrieval dashboards only measure the first one.*

## Relevant is not the same as allowed or authoritative

Two more checks sit between the search results and the prompt.

**Authorization** asks whether this user may see the passage. In the example, the vector route's highest-scoring hit for the paraphrased question is an HR escalation note the support user may not read. The filter blocks it. That's correct behavior, and it should show up in the report as a blocked candidate, not vanish.

**Authority** asks whether this passage is the source of truth. The old wiki copy of the refund policy is relevant. It is also wrong. A relevance score will happily rank it above the real thing.

Your relevance labels are incomplete too. A **relevance judgment** is a person (or a checked process) labeling a candidate as relevant or not for one question. Nobody has labeled every document for every question. When a new route returns something no one has judged, like that blog post, report it as **unjudged**. Don't silently score it as irrelevant, and don't present partial labels as the full truth. Pool candidates from several routes and from human search when you build the labels.

Pairwise preferences ("which of these two passages is better?") and adaptive samplers that spend more of your evaluation budget on the strategy that looks promising are useful for deciding what to inspect next. They are ranking signals, not verification. Neither one can tell you a passage is true, permitted, or enough to answer the question.

## Run the ablations before you argue

An **ablation** runs the same questions with one part of the system swapped out or removed. For retrieval, the useful set is:

- **Oracle evidence:** hand the model exactly the required passages. If this fails, your problem is the model or the prompt, not retrieval.
- **No retrieval:** what does the model do with nothing?
- **Each route alone**, then **the combination**, then **the production policy**.

In the example, oracle evidence passes both questions. That one run ends the "maybe we need a bigger model" conversation. The model reads fine. The failures are in finding and admitting evidence.

## A correct tool choice can still be a wrong action

The same thing happens at the other end. An **operation** is anything the system does outside the model: a refund, a database write, an API call, a workflow step, a handoff to a person. A **tool** is just one way to expose an operation to a model.

"The model picked `issue_refund`" is a selection score. It does not tell you whether the order ID was right, whether this user is allowed to issue refunds, or whether the refund actually happened. Score those separately:

- **Selection and arguments:** right operation, right values.
- **Authorization and scope:** this user may do this, to this record.
- **Idempotency:** an **idempotency key** names one intended effect, so a retry with the same key doesn't refund twice.
- **Postcondition:** after the call, read the state back. The **provider** (the external system that performs the operation) saying "200 OK" is not proof the order is refunded.

The example's fake order system has an injected failure: it acknowledges the refund and changes nothing. Every check before the call passes. Only the postcondition catches it. Use fakes or sandboxes like this for anything destructive, and make sure replaying a **trace** (the recorded inputs and outputs of one run) for debugging can't trigger a live effect.

## Make the first failure visible

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.02-retrieval-and-tool-evaluation) runs both questions through three configurations (oracle evidence, lexical only, lexical plus vector) and reports, for each failed question, the first stage that broke. The "model" is a deterministic stand-in that answers correctly only when the required evidence was admitted, so the example isolates retrieval and operations. Here `c` is the evaluation case (one question, its required evidence, and the operation it should lead to), `t` is the trace of one run, and `a` is the user the assistant acts for:

```go
// A pass at one stage is not evidence for the next.
switch {
case !containsAll(t.Candidates, c.Required):
	return "candidate retrieval"
case !containsAll(t.Admitted, c.Required):
	return "final admission"
case !t.Answered || t.Proposal == nil:
	return "model interpretation"
case t.Proposal.Name != c.Expected.Name:
	return "operation selection"
// ...argument checks...
case !a.Scopes[t.Proposal.Name]:
	return "authorization"
// ...idempotency key check, then execute and read the postcondition...
}
```

The output shows candidate recall rising from 0.75 to 1.00 while admission recall stays at 0.75 and outcome stays at 0.50. It also shows the failure moving from "candidate retrieval" on one question to "final admission" on the other. The tests assert exactly that, plus the oracle ablation, the unjudged and blocked counts, the authorization and postcondition failures on a correctly selected refund, and one effect for two retries with the same key.

This is the bottom of the stack. Deterministic component tests like these come first. Then come workflow scenarios with controlled dependencies, repeated runs to measure model variation, and finally guarded production measurement. Each layer catches failures the others can't. None of them replaces the rest.

## Guidelines

1. **Report candidate recall and admission recall separately.** If only one number goes on the dashboard, make it admission.
2. **Count blocked and unjudged candidates.** Never fold unauthorized or unlabeled results into "irrelevant."
3. **Run an oracle-evidence ablation before blaming the model.** If oracle passes, fix retrieval or admission first.
4. **Score operations past selection.** Check arguments, authorization, idempotency key, and postcondition on every proposed effect.
5. **Read state back after every effect.** Treat a provider's success response as a claim, not a result.
6. **Treat pairwise and adaptive scores as triage.** Keep deterministic boundary checks and the task outcome as the release gate.

A flat end-to-end score can be two failures trading places. Score each boundary, name the first one that broke, and you'll know which change to keep. Next in the [series](https://substack.com/@soypetetech), I'll turn failures like these into regression cases: versioned scenarios you can rerun against every candidate, so a fix to admission can't quietly reopen the retrieval bug.
