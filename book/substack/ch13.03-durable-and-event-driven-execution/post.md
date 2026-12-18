---
title: Restarting Is Not Recovering
subtitle: A durable agent preserves enough evidence to decide what is safe after a crash.
module: ch13.03-durable-and-event-driven-execution
mood: broken
scheduled: 2027-03-12
---

A customer asks where their refund is. An AI support agent drafts a reply, and a worker—the background process running the job—hands it to the email provider. Then a deploy kills the worker before it writes “sent” to the database.

The replacement worker loads the conversation and sends the reply again. The customer gets identical emails and a reasonable suspicion that nobody is driving. This incident is invented. The crash window is ordinary.

An **agent** here is a model proposing actions in a loop while trusted code executes them. That code, the **harness**, owns workflow state and decides which actions are allowed. If its recovery plan is “reload the chat,” it has saved what was said without establishing what was done.

My argument: durability means turning a crash into a known state with a safe next action.

## Save the decision, not just the conversation

A transcript cannot establish whether the provider accepted the email, which approval authorized it, or whether a newer customer message has made it obsolete.

A **side effect** changes something outside the process: sending an email, charging a card, updating a ticket. An **idempotency key** identifies one intended effect so a provider that supports deduplication can recognize repeated requests. A **checkpoint** is the persisted record that lets a replacement worker decide where the workflow stands.

I want that record to answer concrete recovery questions. This is a storage sketch, not a database schema supplied by the example:

| Record | Identity and contents | Recovery question |
| --- | --- | --- |
| Workflow checkpoint | Run ID, workflow definition version, current step, concurrency version | Where can execution resume? |
| Effect record | Run and operation, idempotency key, pending or completed outcome | What was intended, and what happened? |
| Evidence and artifacts | References to source observations and derived outputs | What supported this action? |
| Authorization | Approval references and policy version | Is this action still allowed? |
| Execution metadata | Model, prompt, tool and schema versions; attempts, time, tokens and cost spent | Which interpretation and budget apply? |
| Transition history | Triggering event, run and resulting effects | Can I trace the action back to its cause? |

The concurrency version supports a conditional update: advance only if another worker has not changed the state since it was read. The event in the last row is the incoming notification that starts work, such as a customer message or document change. Linking it to the resulting effects gives us **provenance**: a trace from cause to action.

For an agent, derived outputs include the generated draft. I preserve that draft before dispatch and recover from it. Calling the model again can produce different text; that is not a reconstruction of the approved action. Keep the supporting observations and approval references with it, and revalidate authorization before acting.

Versions matter for the same reason. A checkpoint naming an old workflow or schema needs compatible interpretation when code changes. Merely recording the version does not implement that compatibility.

## Give uncertainty a state

Persist the intent and its key before dispatch. Mark the operation **dispatched**, meaning a send is in flight and its outcome is not yet recorded. Record the outcome before advancing the workflow.

That still leaves a gap: the provider can accept the email before the worker records success. The outcome is **ambiguous**. Treating it as failure risks sending twice. Treating it as success risks never sending.

**Reconciliation** means checking what the provider accepted before deciding whether to retry. This depends on provider capabilities. If the provider cannot establish the outcome, keep it uncertain and route it for operator review. A local record of intent cannot prove remote acceptance.

Only retry when reconciliation and policy permit it, using the original key. The provider must honor that key for repeated requests to be deduplicated. An inconclusive lookup is not confirmation that nothing happened.

The diagram shows the path when the provider can resolve acceptance; uncertainty that it cannot resolve stays outside the resend path.

![An event checkpoints intent before sending; an ambiguous outcome goes through a provider lookup before commit or resend, while stale events are skipped.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.03-durable-and-event-driven-execution/diagram-1.png)

*Notice that the ambiguous branch checks provider acceptance before any resend.*

There is no new distributed-systems exemption for agents. **At-least-once delivery** means a queue may deliver the same event again; safe handling needs duplicate detection, provider-supported keys and reconciliation. “Exactly once” is not something I get to declare in a README.

A **transactional outbox** stores pending messages in the same database transaction as the workflow change, so both commit together. It closes the state-versus-publication gap. It does not resolve an unknown provider outcome. The code below deliberately omits a real outbox and database transaction.

## Recovering old work can still be wrong

Suppose the customer follows “Where is my refund?” with “Never mind, it arrived.” If the older message finishes last, a perfectly deduplicated reply can still be stale.

Order work within each conversation, rather than serializing every customer's mail together, and check the conversation version before sending. Freshness here means checking the reply against the conversation's current state, not merely loading the transcript again.

In the Go example, the incoming event's `Seq` field defines message order within a conversation. It is supplied with the event, not calculated from worker arrival time. The example does not implement the upstream assignment of that sequence. The store keeps the last applied `Seq`; a newly encountered event at or below it is skipped. Recording an outcome also checks that the stored value still matches what the worker read.

That final check protects state advancement. It cannot retract an email already sent. Production concurrency control must cover the pre-send decision too; this example processes calls sequentially and does not prove safety between simultaneous workers.

## The recovery branch in code

The [full runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.03-durable-and-event-driven-execution) uses an in-memory store shared by replacement workers and a fake email provider. Run `go run .` and `go test .` from that folder. The checkpoint is keyed by event ID; the send key is `"reply-" + e.ID`, identifying the reply to that event.

Here `cp` is the checkpoint, `e` is the incoming event, and `w.Mailer` is the fake provider. This excerpt follows the saved intent:

```go
switch cp.Step {
case StepIntent:
	cp.Step = StepDispatched // record that a send is in flight
	w.Store.save(cp)
	w.Mailer.Send(cp.IdempotencyKey, "Re: "+e.Body)
case StepDispatched:
	// Ambiguous: we may have crashed after the provider accepted.
	// Ask the provider before doing anything that could send twice.
	if !w.Mailer.Accepted(cp.IdempotencyKey) {
		w.Mailer.Send(cp.IdempotencyKey, "Re: "+e.Body)
	}
}
```

The limits matter. `save` writes a map and cannot report a storage failure; a durable implementation must confirm persistence before dispatch. The body is deterministic text, not a persisted model draft. The fake's lookup immediately reports acceptance, and `Send` itself does not deduplicate repeated calls. These tests demonstrate the recovery branch under those assumptions, not a production provider guarantee.

The tests inject crashes before dispatch, after provider acceptance, and after commit but before queue acknowledgement. Fresh workers recover without an additional email in those cases. Other tests cover duplicate delivery, a lower `Seq` arriving after a higher one, independent conversations and stale commits. Discarding the checkpoint reproduces the duplicate email from the opening.

That is useful evidence with a boundary. In operation, I would also track unresolved outcomes, stuck runs, operator interventions and recovery time. A worker that restarts forever is not healthy.

Diagnostic **replay** reconstructs history from recorded outcomes or re-executes pure logic against captured observations; rerunning models and tools today is a different comparison. The example's `Replay` takes no mailer, so reconstructing conversation state cannot send an email.

## Guidelines

1. **Persist intent, effect keys and artifact references before dispatch.** Verify a replacement worker can recover them.
2. **Revalidate approval and version compatibility on recovery.** Do not treat an old checkpoint as current authorization.
3. **Reconcile ambiguous outcomes before retrying.** Preserve the key and route unresolved cases for review.
4. **Check conversation order before sending and version-check outcome commits.** Test late events and competing updates separately.
5. **Trace each effect to its triggering event and supporting evidence.** Verify that link survives worker replacement.
6. **Inject crashes at the dispatch and outcome boundaries.** Count duplicate effects and unresolved outcomes, not just errors.
7. **Keep effect clients out of diagnostic replay.** Verify reconstruction cannot send anything.

I want recovery to tell me what happened, what remains uncertain and what is safe next. Saving more conversation does not answer those questions; preserving decisions and evidence does. Next in my [context engineering series](https://substack.com/@soypetetech): which failures deserve a retry, how to recognize a loop that is spinning, and when software should stop it.
