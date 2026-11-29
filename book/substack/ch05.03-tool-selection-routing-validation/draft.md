---
title: A Failed Notification Is Not a Failed Transfer
module: ch05.03-tool-selection-routing-validation
scheduled: 2026-11-30
mood: broken
---

The transfer succeeds. The notification times out. The assistant apologizes and tries the whole task again.

This is an invented failure, but it is the kind I want a workflow test to catch before a customer does. Every individual tool can have valid arguments and correct permissions while the sequence still repeats a committed effect. Your schema validator will not save you from a workflow that has forgotten what happened.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), “5 Tests Every Tool Needs Before an Agent Can Call It,” the boundary was an individual tool. A **tool** is an application operation the model can propose calling. Now the boundary is the sequence: which operation may happen next, given what has already committed?

My argument is that recovery belongs in explicit workflow state. Asking the model to “try again carefully” leaves the most important decision in prose.

## Give the sequence a contract

An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **host** is the application code that controls what actually executes. **Routing** is the decision about which operation comes next and which values it receives.

A transfer request might need to resolve a recipient, confirm an amount, execute the transfer, and send a notification. Those are different decisions with different evidence. A name in a chat message is not yet a resolved recipient. A resolved recipient is not yet approval to transfer. A transfer receipt is not proof that the notification arrived.

I want a **state machine** here: named states with allowed transitions enforced by software. That can be a small switch statement. It does not require a new orchestration platform or a diagram with enough boxes to qualify as municipal planning.

Useful states include `needs_clarification`, `ready_to_transfer`, `transfer_unknown`, `notification_pending`, and `completed`. The application enters each state using checked evidence. A model can propose a transition, but it cannot declare a transfer committed merely by writing “done.”

The distinction matters when the user says “send it to the usual account.” If identity remains ambiguous, the next state is clarification. Searching repeatedly until one candidate happens to look convincing is not an identity-resolution policy.

## A timeout is an observation about your connection

A timeout tells you that a response did not arrive within the allotted time. It does not establish whether the remote service committed the operation. Treat that as an unknown outcome until the service can resolve it.

A terminal state ends automatic execution for this workflow.

An **idempotency key** identifies one intended operation so repeated requests can resolve to the same effect. Its behavior depends on the receiving service's contract. The host should retain the key with the approved operation, rather than ask the model to invent a new one on each retry.

For an unknown transfer outcome, recovery uses the same operation identity to query status or retry under the service's documented guarantees. If the service cannot resolve the ambiguity safely, stop for reconciliation. “I didn't see a receipt” is not a reason to create a second payment.

Once the transfer is confirmed, its receipt becomes workflow state. Notification has a separate retry policy. If notification fails permanently, the product should report that the transfer completed and the message did not. That is an uncomfortable partial success, but it is an accurate one.

![An approved transfer either needs reconciliation or produces a receipt; notification retries return only to the notification step.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch05.03-tool-selection-routing-validation/diagram-1.png)

*Notice that a notification retry has no route back to creating the transfer.*

## Make the retry boundary executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.03-tool-selection-routing-validation) starts after identity, amount, and permission have been checked. It uses fake transfer and notification services. It does not move money or call a model.

The workflow holds an operation key, a confirmed receipt, and a notification-attempt count. In this excerpt, `w` is that workflow and `notify` is the fake notification function. Once a receipt exists, recovery enters this branch:

```go
// A committed transfer only permits notification recovery.
if w.Receipt != "" {
	if w.NotifyAttempts >= maxNotifyAttempts {
		w.State = "notification_failed"
		return
	}
	w.NotifyAttempts++
	if err := notify(w.Receipt); err != nil {
		w.State = "notification_pending"
		return
	}
	w.State = "completed"
}
```

Run the program to see a failed notification followed by a successful retry, with one transfer effect. The tests assert that an unknown transfer result reuses the operation key, a notification failure never creates another transfer, and both unknown-outcome retries and notification retries eventually stop at their respective budgets. Completed workflows also stay completed.

The example keeps state in memory to isolate routing. A real crash can erase that state, so this is not a durable payment implementation. Production recovery requires a persisted checkpoint and a remote operation identity that survives the crash window between effect and local receipt. Local storage alone cannot make two services commit atomically.

That limitation is part of the lesson. A test proving “we didn't call the transfer function again after recording a receipt” is useful. It does not prove “we can never duplicate a transfer under every network and process failure.” Be precise about which property you tested.

## Pass evidence, not the entire conversation

Each transition should receive the fields it needs: the resolved recipient, approved amount, operation identity, or authoritative receipt. **Provenance** is the record of where a value came from. Preserve that record so a later step can distinguish a service receipt from the model's interpretation of a response.

Credentials remain in the host. The model may need to know that an operation is permitted; it does not need the secret that makes it possible. Likewise, a notification step needs a message destination and receipt reference, not every document retrieved while resolving the recipient.

Freshness matters before an action too. An old approval may no longer apply to a changed amount or recipient. Bind approval to the exact operation being executed and recheck permission at the action boundary. An old checkpoint records history; it does not grant perpetual authority.

I would log the failed stage, operation identity, attempt, resulting state, and service receipt reference. Keep protected payloads behind access-controlled references. That gives an operator enough evidence to recover without turning every workflow trace into a second customer database.

## Guidelines

1. **Define terminal states in code.** Test that completed, denied, and permanently failed workflows cannot drift into new execution.
2. **Resolve identity and bind approval before effects.** Reject a changed recipient or amount under an old approval.
3. **Persist one operation identity per intended effect.** Test an unknown outcome without generating a fresh idempotency key.
4. **Give each side effect its own retry policy.** Assert that notification recovery never repeats a confirmed transfer.
5. **Bound retries by operation and error class.** Route unresolved outcomes to reconciliation instead of an endless loop.
6. **Retain authoritative receipts and their provenance.** Recover from service evidence, not the assistant's success message.

A reliable tool sequence remembers which effects happened and which decisions remain open. That is an application contract you can inspect and test. Next in the [series](https://substack.com/@soypetetech), I'll look at the traces these workflows leave behind—and why a frequent tool sequence is a design hypothesis, not permission to automate it.
