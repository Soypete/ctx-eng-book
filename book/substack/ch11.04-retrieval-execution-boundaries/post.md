---
title: Read Access Is Not Permission to Act
subtitle: Treat retrieved records as evidence and authorize every consequential action against current intent, approval, and state.
module: ch11.04-retrieval-execution-boundaries
mood: mean
scheduled: 2027-02-22
---

A customer asks a support assistant to explain a duplicate charge. The assistant retrieves the payment record, finds an old ticket note saying “refund approved,” and proposes a refund. The application runs it because the assistant was allowed to read the payment.

That's an invented failure. The customer asked for an explanation. Somewhere between reading the record and calling the payment service, the application decided that access to information meant permission to move money. Great. We gave a database note a corporate card.

This is part of my [context engineering series](https://substack.com/@soypetetech). The previous post put credentials in a trusted broker: application code that keeps secrets outside the model's context and gives trusted code narrow authority. That still leaves a question: once the model reads something, what may it do about it?

My rule is simple: **read access scopes evidence; execution authority scopes an exact effect. Re-authorize that effect when it commits.**

## Two jobs, two grants

An **agent** is a language model running in a loop: read context, propose an operation, receive the result, continue. A **tool** is an application operation it can propose, such as looking up a payment or issuing a refund. The **host** is the application code around the model that controls what it sees and what executes. Our support assistant is an agent; the refund happens because the host lets its proposal through.

Reading a payment exposes information for a purpose. Refunding it changes money. Sharing a payment ID doesn't make those the same permission.

A **read grant** defines which evidence an actor may retrieve for the task. An **execution grant** permits a specific effect only after the host validates the arguments, current state, user intent, and required confirmation. The read grant cannot stand in for those checks.

“Refund approved” in a ticket is retrieved text. Whether a refund is approved requires confirmation evidence the host can validate. That distinction is about provenance: where the supposed authority came from. A note can help explain a charge without becoming the source of permission to change it.

If the model follows instructions embedded in that note, that's **prompt injection**: retrieved content steering the model as though it were an instruction. I don't need the model to become immune to persuasion for the host to reject an unauthorized refund.

## Scope the evidence before ranking it

**Ranking** scores candidate records for relevance. Authorization must first decide which records can enter that process.

Suppose a retrieval system compares records against each other or asks a model to reason over candidates before selecting the final context. An unauthorized record can participate in those comparisons or that reasoning even if it disappears from the final prompt. Removing it afterward doesn't undo that participation.

The requirement is concrete: records outside the read grant must never reach the scoring function. In the Go example below, the retrieval function first builds an allowed list by account, then sorts that list. That is an application boundary you can test.

Don't confuse relevance with freshness, either. An earlier permission decision does not establish current authority, and a retrieved payment does not establish its current state at execution. Keep the distinction between evidence used to propose an action and authoritative state used to permit it.

The model can decide it needs more information. The host still decides what the next retrieval may expose. A tool named `search_all_company_data(query)` makes that distinction hard to defend: one free-text request takes on query planning, scope, relevance, and governance. Give the tool a narrow search boundary before the model calls it.

Now we have evidence the assistant is allowed to read. We still haven't authorized a refund.

## Make approval mean something

The host must validate what the user actually wants. “Explain this charge” is not a refund request, however confidently the model proposes one.

For a refund workflow, I would have the host obtain confirmation of the exact payment and amount through the application's confirmation step, then bind that confirmation to the task and proposed effect. The amount comes from validated user intent and confirmation. It does not become valid because the model copied it out of a ticket.

A confirmation screen displaying a model proposal isn't enough by itself. The host still has to validate the arguments, intent, current state, and required approval. Otherwise the application has merely put a button in front of the same untrusted request.

Time also passes between reading and acting. Another refund may change the remaining balance. Policy may change. Confirmation may no longer describe what the user wants.

At commit, check the authenticated actor, exact action and payment, amount, task, purpose, current policy, current resource version, approval evidence, and limits. A **resource version** identifies the state the proposal was based on; compare it with current state, not merely another copy of the retrieved record. **Idempotency** prevents a repeated task from executing the effect again.

If the proposal changed or confirmation is incomplete, reject it, clarify, or retrieve again. Don't quietly revise the amount and reuse the approval. The host constructs the protected request only after validation.

![Scoped retrieval feeds the model; its refund proposal must pass host approval checks and current authorization before the executor calls the refund API.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.04-retrieval-execution-boundaries/diagram-1.png)

*The read grant stops at evidence selection; the refund requires a separate check of the exact effect.*

## Put the check on the execution path

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.04-retrieval-execution-boundaries) uses invented records and an in-memory refund simulation. Its `Retrieve` function filters before scoring. Its `Executor` is the component that performs refunds, and its `Commit` method is the checked entry point. In an application, the host routes the proposed tool call through that entry point before any payment operation.

The example's `Effect` holds the task, action, payment, amount, and resource version. `Approval` holds the confirming actor and the approved `Effect`. This excerpt from `Commit` checks policy, exact approval, and replay:

```go
if !x.Policy(actor, e.Action) {
	return ErrDenied
}
if a.Effect != e { // a changed amount, payment, or task invalidates approval
	return ErrNotApproved
}
if x.committed[e.TaskID] { // replay of a finished task
	return ErrAlreadyDone
}
```

Struct equality makes every field in `Effect` part of the comparison. Change the amount, payment, or task, and the approval no longer matches. The rest of the method checks that the payment exists before checking its version and refundable balance.

This is a teaching example, not a production authorization service. It receives an `Approval` as an argument; it does not authenticate its signer. Its replay history lives in memory. Its version check illustrates optimistic concurrency—rejecting a proposal based on changed state—but does not demonstrate an atomic check and write against a real payment service.

Those limits matter. The tests show that unauthorized records aren't scored, read access doesn't authorize refunds, changed amounts invalidate approval, stale versions and revoked policy are rejected, and a completed task cannot replay within the example. They don't establish approval authenticity, protection across restarts, or safety under concurrent commits.

## Contain the fooled proposal

I want the model's mistake to stop at the host. That requires every route to the payment resource to pass through enforcement. Another tool, a broader service credential, a cache, or direct network access can bypass an otherwise correct check.

Test those routes alongside the check. Change state between validation and execution—the time-of-check/time-of-use failure. Replay tasks, alter protected fields, submit stale confirmations, and feed instructions through retrieved text. Include an alternate unguarded route in the tests; a clean result from `Commit` alone doesn't prove the boundary is complete.

After execution, verify the expected result and record the outcome. Reconcile what was approved with what actually happened. A successful authorization check is not evidence that the resulting refund matched it.

## Guidelines

1. **Separate read and execution grants.** Test that read access alone cannot issue a refund.
2. **Filter before scoring.** Assert that out-of-scope records never reach the scoring function.
3. **Validate approval provenance and intent.** Require confirmation of the exact effect; reject retrieved text offered as approval.
4. **Bind approval to protected fields.** Reject changes to the amount, payment, action, version, or task.
5. **Re-check at commit.** Test changed policy, stale state, replay, and changes between checking and writing.
6. **Test every execution route and record outcomes.** Look for bypasses and compare completed effects with approved ones.

Least privilege means giving an actor only the access its task requires. I want that constraint on both the evidence the model reads and the effects the application permits. Reading a payment can justify an explanation; it cannot authorize moving money. Next in the [series](https://substack.com/@soypetetech): even when retrieval is permitted, does the task need it?
