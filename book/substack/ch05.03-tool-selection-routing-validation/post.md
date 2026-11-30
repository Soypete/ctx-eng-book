---
title: A Failed Notification Is Not a Failed Transfer
subtitle: Validate the next action against what has already committed, or a retry can repeat the wrong effect.
module: ch05.03-tool-selection-routing-validation
mood: broken
scheduled: 2026-11-30
---

The transfer succeeds. The notification times out. The assistant apologizes and tries the whole task again.

This is an invented failure, but it is the kind I want a workflow test to catch before a customer does. Every individual operation can have valid arguments and correct permissions while the sequence still repeats a committed effect. Your schema validator will not save you from a workflow that has forgotten what happened.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), “5 Tests Every Tool Needs Before an Agent Can Call It,” the boundary was an individual tool. A **tool** is an application operation the model can propose calling. Now the boundary is the sequence: which operation may happen next, given what has already committed?

My argument is that recovery belongs in explicit workflow state. Asking the model to “try again carefully” leaves the most important decision in prose.

## Give the sequence a contract

An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **host** is the application code that controls what actually executes. **Routing** decides which operation comes next and which values it receives.

A transfer request might need to resolve a recipient, confirm an amount, execute the transfer, and send a notification. Those decisions need different evidence. A name in a chat message is not yet a resolved recipient. A resolved recipient is not yet approval to transfer. A transfer receipt is not proof that the notification arrived.

I want a **state machine** here: named states with allowed transitions enforced by software. That can be a small switch statement. It does not require a new orchestration platform or a diagram with enough boxes to qualify as municipal planning.

The host enters each state using checked evidence. A model can propose a transition, but it cannot declare a transfer committed by writing “done.” If “the usual account” remains ambiguous, stop for clarification. Searching until a candidate looks convincing is not an identity-resolution policy.

That evidence also has a scope. Bind approval to the recipient and amount, and recheck permission before execution. A changed amount cannot inherit the old approval. A stored record of an earlier decision does not grant perpetual authority.

## Recover the operation, not the request

A timeout tells you that a response did not arrive in time. It does not establish whether the remote service committed the operation.

An **idempotency key** identifies one intended operation so repeated requests can resolve to the same effect. Its behavior depends on the receiving service's contract. Keep that key (the operation key, from here on) with the approved operation; do not ask the model to invent a fresh key on each retry.

**Reconciliation** means resolving an uncertain outcome against the service's authoritative record. For an unknown transfer, query status or retry the same operation under the service's documented guarantees. “I didn't see a receipt” is not a reason to create a second payment.

A **terminal state** ends automatic execution for this workflow. It does not necessarily mean success, or even a known outcome. Here is the contract I want the host to enforce, with a fixed attempt budget for each recovery path:

| Current state and evidence | Permitted next action | Resulting state or stop |
|---|---|---|
| Recipient or approval unresolved | Request clarification; do not transfer | Wait for checked input |
| `ready_to_transfer`, with approval and operation key | Execute the approved transfer | Receipt, or `transfer_unknown` |
| `transfer_unknown`, within recovery budget | Reconcile the same operation | Receipt, or remain unknown |
| Unknown outcome, recovery budget exhausted | Stop automatic execution; require reconciliation | `reconciliation_required` — terminal |
| Receipt recorded, `notification_pending` | Attempt notification only | `completed`, or remain pending |
| Notification budget exhausted | Stop notification recovery; retain receipt | `notification_failed` — terminal |
| `completed`, `denied`, or another terminal state | Execute nothing further | Remain stopped |

`reconciliation_required` leaves the transfer outcome unresolved. `notification_failed` retains a confirmed transfer and ends notification attempts. Neither state authorizes another transfer.

![An approved transfer either needs reconciliation or produces a receipt; notification retries return only to the notification step.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch05.03-tool-selection-routing-validation/diagram-1.png)

*Notice that a notification retry has no route back to creating the transfer.*

Notification needs its own delivery contract too. A message could arrive before its response times out. Separating retries protects the transfer; it does not prove that messages cannot repeat. I would require a separate notification operation identity where supported, or explicitly accept possible duplicate delivery. The example below provides no notification deduplication guarantee.

The host should also return separate outcomes to the model. I would use fields such as `transfer_status: committed`, `receipt_reference: receipt-a`, and `notification_status: unconfirmed`. The user-visible statement can then be: “The transfer completed. I couldn't confirm delivery of the notification.” After attempts stop, say that notification recovery stopped. Do not turn uncertainty about a message into a claim that the money never moved.

## Make the stop condition executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.03-tool-selection-routing-validation) is a small program with fake transfer and notification services. It starts after identity, amount, and permission have been checked. It does not move money or call a model.

Its workflow record, `w`, holds the operation key, receipt, state, and attempt counts. The `advance` function attempts the next permitted step. Before selecting a service, it checks whether execution has already ended:

```go
// advance starts after identity, exact-effect approval, and authorization checks.
// Unknown transfer outcomes retain the key. The fake service resolves repeats.
func advance(w *Workflow, transfer func(string) (string, error), notify func(string) error) {
	if w.State == "completed" || w.State == "notification_failed" || w.State == "reconciliation_required" {
		return
	}
	if w.Key == "" {
		w.State = "denied"
		return
	}
	if w.State == "denied" {
		return
	}
```

This is the opening excerpt, not the whole function. Below it, the transfer branch runs only while the receipt is absent. Once a receipt exists, recovery can attempt notification, but it cannot create another transfer. Each branch has an attempt budget.

Run the full program with `go run .`; run its tests with `go test .` from the example directory. The tests exercise a lost response after a simulated commit, reuse of the operation key, notification recovery without another transfer, exhausted budgets, and repeated advancement after completion.

Those fixtures prove routing properties. They do not prove durable recovery across real payment services and process failures.

## Keep the evidence through recovery

The example stores state in memory. A crash can erase it. A **checkpoint** is a saved workflow record from which execution can resume; I would persist the approved recipient and amount, their version, and the operation key before dispatch. Then dispatch, reconcile any unknown outcome, and persist the authoritative receipt before advancing.

A crash between saving that record and dispatching should resume the same intended operation. A crash after the remote effect but before saving its receipt still needs remote reconciliation. Local storage alone cannot make two services commit atomically.

For concurrent recovery, I would require an atomic claim or a version check when updating the workflow, so workers cannot independently advance the same saved state. I would also stop automatic retries if the service no longer recognizes the operation key under its retention contract. An expired recovery identity must not silently become a new payment. These are production requirements I would add, not properties the in-memory example demonstrates.

**Provenance** records where a value came from. Keep the receipt's service origin with it, so recovery can distinguish authoritative evidence from the model's interpretation. Pass only the fields the next step needs. Credentials stay in the host; notification does not need every document used to resolve the recipient.

For an inspectable recovery record, I would retain workflow identity, event sequence, timestamps, failed stage, operation identity, attempt, resulting state, and receipt reference. Keep protected payloads behind access-controlled references. An operator needs to reconstruct what happened without every trace becoming a second customer database.

## Guidelines

1. **Enforce terminal states before dispatch.** Test that completed, denied, and exhausted workflows execute nothing further.
2. **Bind approval to the exact operation.** Reject a changed recipient or amount under an old approval; recheck permission before acting.
3. **Persist operation identity before dispatch.** Recover an unknown outcome under that identity, within the service's guarantees.
4. **Separate each effect's recovery contract.** Test that notification retries cannot repeat a confirmed transfer; specify whether duplicate messages are acceptable.
5. **Bound retries by operation and error class.** Stop unresolved outcomes for reconciliation instead of treating them as confirmed failures.
6. **Retain authoritative evidence and report separate outcomes.** Preserve provenance and event order; tell the model which effect committed and which remains unresolved.

A reliable tool sequence remembers which effects happened and which decisions remain open. That is an application contract you can inspect and test. Next in the [series](https://substack.com/@soypetetech), I'll look at the traces these workflows leave behind—and why a frequent tool sequence is a design hypothesis, not permission to automate it.
