---
title: Restarting Is Not Recovering
module: ch13.03-durable-and-event-driven-execution
scheduled: 2027-03-12
mood: broken
---

A customer asks where their refund is. An AI support agent drafts a reply, and a worker (the background process running that job) hands it to the email provider. Then a routine deploy kills the worker before it writes "sent" to the database.

When a new worker picks the job back up, it loads the conversation, sees a reply that was never marked sent, and sends it again. The customer now has two identical emails and a reasonable suspicion that nobody is driving. This is an invented incident, but every piece of it is ordinary: a deploy, a crash, a retry, and a system that confused "start again" with "recover."

In the last post in my [context engineering series](https://substack.com/@soypetetech), I argued that an agent needs a **harness**: the trusted code around the model that owns workflow state, validates the model's proposals, and decides which transitions actually happen. (An **agent**, for this post, is a model proposing actions in a loop while that code executes them.) This post asks the next question. What happens to that state when the process holding it dies?

My answer: durability is not saving the conversation. It is turning a crash into a known state with a safe next action.

## Saving the transcript saves the wrong thing

The obvious fix for "the worker died" is "persist the chat history and reload it." That helps the model remember what was said. It does not tell the system what was *done*.

A transcript cannot answer the questions recovery actually needs answered. Did the email go out? Under which policy version was it approved? Is this the latest message in the conversation, or an older one that arrived late? How much of the budget is left?

So the thing to persist is a **checkpoint**: a durable record of where the workflow is, written at the boundaries that matter. Two terms first. A **side effect** is anything that changes the world outside your process: an email, a payment, a ticket update. An **idempotency key** is a stable identifier for one intended effect, so a provider that supports it can recognize the same request twice.

At minimum, my checkpoint would hold:

- the run, the workflow definition version, and the current step;
- a version number for optimistic concurrency, so two workers can't both advance it;
- pending and completed side effects, each with its idempotency key;
- references to the evidence and approvals the next step relies on; and
- the model, prompt, tool, schema, and policy versions in use, plus attempts, time, and cost spent.

The rule is simple to say: persist the intent before you dispatch the effect, mark it dispatched as you send, then record the outcome before you advance.

## The crash window is a state, not an error

Even with that rule, there is a gap. The provider can accept your request and your process can die before it records the outcome. You don't know whether the email went out.

That outcome is **ambiguous**, and it deserves its own name in your workflow. Treating it as a failure and retrying is how the customer got two emails. Treating it as success is how a customer gets zero.

The safe move is **reconciliation**: ask the provider, using the same idempotency key, whether it accepted the request. Only if it says no do you send again, and you send under the same key.

![A reply checkpoints intent, dispatches, and either commits the outcome or enters an ambiguous state that is reconciled with the provider before any resend; stale events are skipped.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.03-durable-and-event-driven-execution/diagram-1.png)

*Notice that every path out of the crash goes through the provider before anything is sent again.*

This is also why I don't trust the phrase "exactly-once." It is rarely a property a workflow can declare end to end. What you can build is at-least-once delivery (the queue may hand you the same message more than once), consumers that are idempotent, deduplication records, provider idempotency keys, and reconciliation for the cases those can't settle.

The mechanisms you'll reach for solve different pieces. A transaction can update the run and its pending work atomically. A **transactional outbox**, a table of messages written in the same transaction as the state change, keeps you from committing one without the other. A queue redelivers what wasn't acknowledged. A **saga** coordinates multi-service work with compensating actions, and compensation is another fallible business action, not a rollback. Pick by the failure you need to survive: a read-only research fetch can repeat; an email reply must not.

## Events bring ordering problems with them

Most production workflows don't start from a person typing into a chat box. They start from an **event**: a ticket arrives, a document changes, a payment settles. Events come with familiar distributed-systems obligations, agent or not: stable event IDs, schema versions, duplicate and out-of-order delivery, backpressure, and a link from each event to every effect it caused.

Ordering is the one that bites conversational systems. Say the customer writes "Where is my refund?" and then, ten minutes later, "Never mind, it arrived." If both messages are processed concurrently and the older one finishes last, the customer gets a refund apology after telling you the problem is solved.

Serializing every email globally fixes that and destroys throughput. The middle ground is per-conversation ordering with a version check before sending: each conversation records the last message it applied, and the commit only succeeds if that version hasn't moved. Which key to partition on is a domain decision. The model can't reliably infer it from whatever messages happen to be in its prompt.

## The code: reconcile before you resend

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.03-durable-and-event-driven-execution) is a reply worker with a fake email provider and an in-memory store that stands in for a database. Each worker holds nothing between calls; everything it knows on recovery comes from the store's checkpoint (`cp` below) and from the provider (`w.Mailer`), and `e` is the event being handled. This is the step that runs after the intent checkpoint exists:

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

After this, the worker commits the outcome and the conversation's new version in one step, and the commit fails if another event already moved that version.

The tests crash the worker at three points: before dispatch, after the provider accepted the email, and after the commit but before the queue was acknowledged. Each time, a fresh worker handles the redelivered event, and each time exactly one email goes out. Other tests deliver the same event three times, deliver an older message after a newer one in the same conversation (it is skipped, not answered), and confirm that a different conversation isn't blocked. One test reproduces the opening incident: throw away the checkpoint, restart, and the customer gets two emails.

The example is honest about its limits. The store is a map, so there's no real transaction, and the fake provider's `Accepted` lookup is exactly the capability you need to confirm your real provider offers. If it doesn't, the ambiguous state goes to an operator, not to a retry.

## Replay is evidence, not time travel

Once you have a log of transitions, "replay" starts to sound like a feature. It means at least three different things:

1. reconstruct historical state from recorded outcomes;
2. re-run pure workflow logic against the observations you captured; or
3. rerun tools and models under today's conditions to compare.

You cannot replay a model's nondeterministic response or a provider's past state byte for byte. And whichever replay you mean, it must not send the email again. In the example, `Replay` rebuilds each conversation's state from the log and doesn't take a mailer at all, so a diagnostic run can't cause an effect.

## Guidelines

1. **Checkpoint intent and an idempotency key before every side effect.** Test that a fresh worker can find both after a crash.
2. **Give the ambiguous outcome its own state.** Never let a crash after dispatch fall through to a blind retry.
3. **Reconcile with the provider before resending, under the same key.** If the provider can't answer, route to an operator.
4. **Commit the outcome and the version together.** Reject a commit whose expected version has moved.
5. **Order by the domain's partition key, not globally.** Test that an older message arriving late in the same conversation gets no reply.
6. **Inject crashes before dispatch, after dispatch, and after commit.** Count effects, not error messages.
7. **Keep effect clients out of replay code.** A diagnostic replay should be unable to send anything.

Durable execution doesn't promise a seamless restart. It promises that after a crash you know which effects happened, which are uncertain, and what is safe to do next. Next in the [series](https://substack.com/@soypetetech), I'll look at the loop itself: which failures deserve a retry, how to tell progress from spinning, and why the decision to stop belongs to software, not the model.
