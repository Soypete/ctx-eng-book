---
title: The Chat Said Approved. The Grant Was Gone.
subtitle: Save the exact refund someone approved, then check whether that approval still counts when the money moves.
module: ch18.03-authorization-state-and-tooling
mood: happy
scheduled: 2027-05-12
---

At 14:02, a support assistant asks a shift lead to approve a $40 refund. At 14:03, the shift lead replies, “Approved.” By the time the assistant sends the $40, the shift lead has lost permission to approve refunds.

What happened in between? A deploy.

The deploy restarted the assistant. While it was down, the shift lead changed teams. The assistant came back, reread the chat and picked up right where it left off.

I'd be pretty happy with that recovery if I were grading it from the chat.

![A support chat where a shift lead approves a $40 refund, the assistant restarts, and it refunds the money from the old approval after the approver's grant was revoked.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.03-authorization-state-and-tooling/visual-1.png)

*Every line in the chat is true. The change that should have stopped the refund happened outside the conversation.*

I made up the incident and all the data. A **grant** is a stored permission, like “this person may approve refunds up to $50.” In this example, I require the shift lead to still have that grant when we issue the refund.

That's a policy choice. You might decide an approval stands if the person had authority when they signed. For refunds, I want revoking someone's grant to stop any money we haven't sent yet. Either way, the software needs a rule it can check. Rereading “Approved” won't tell it which rule you picked.

In the last post in my [context engineering series](https://substack.com/@soypetetech), a support assistant had to wait until it could finish checking for a safety notice on a kettle. Waiting was the right call. Now we have to account for what can change while we wait.

## Who's actually issuing the refund?

The assistant here is an **agent**, a model that proposes actions in a loop. The code around it that checks those proposals and carries out the allowed ones is the **harness**.

“Issue the refund” is a perfectly reasonable proposal given that conversation. Reading it more carefully won't help.

The model holds no grants. The harness verifies who's asking, what they're allowed to do and which order they can do it to. It can give the model an order ID like `A-1042` while keeping the credentials that move money out of the model's reach.

## What I'd save before the deploy

A **workflow record** holds the facts another process needs to finish this refund. Here's what I'd put in that database row.

- **The approval** ties the person to the exact order and amount. Save when they approved it and which grant they relied on.
- **The status** is `not sent`, `sent` or `confirmed`. In this example, `sent` means the call may have gone out. We need a receipt from the payment provider to mark it `confirmed`.
- **The idempotency key** is an ID for this particular refund. The payment provider uses it to recognize a repeat request and avoid paying twice.
- **The lease number** tells us who owns the work. A **worker** is the process handling the refund. When a replacement takes over, the number goes up. The old worker's number no longer matches.

The saved grant tells an auditor what the shift lead relied on. For today's decision, the harness asks the permission system. A database can hold stale permissions just as easily as a chat can.

Durable execution tools can save the record and resume the work for you. You still have to write the permission check.

## One chat, five restarts

I wrote a [small Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.03-authorization-state-and-tooling) to restart the same refund two ways. One version reads the chat and acts on what the model proposes. The other loads the workflow record and runs the stored refund if the checks pass. It never asks the model.

The chat is identical every time. The proposals are scripted, and the record store and payment provider run in memory. The made-up totals below test the harness. No real model runs here.

| What changed | From the chat | From the record | What the record version did |
|---|---|---|---|
| Nothing | $40 | $40 | Refunded |
| Grant revoked | $40 | $0 | Stopped: approver's grant is gone |
| Model says $400 | $400 | $40 | Refunded the stored $40 |
| Already sent | $80 | $40 | Found the first refund, recorded its receipt |
| Old worker wakes up | $40 | $0 | Stopped: another worker owns this run |

When nothing changes, the shortcut works. That's why it survives the demo.

Look at the third row. The model picks up the $400 order total instead of the $40 refund. The record version still pays the customer exactly what the shift lead approved. A different amount would be a new request requiring its own approval.

In the last row, $0 is correct for the worker that woke up. The new owner will finish the job.

## The line I'd look for in code review

Here's the part that resumes from the record. `db` is the record store, `run` identifies this refund and `lease` is the number this worker holds. The harness checks permission through `g` and sends the payment through `l`.

```go
rec := db.load(run)
refund := rec.Approval.Effect // what was approved, not what the model says now
switch {
case rec.Status != NotSent:
	return reconcile(db, run, l) // already sent: look, don't resend
case !g.allow(rec.Approval.By, refund): // looked up now
	return "stop: approver's grant is gone"
case !db.markSent(run, lease): // saved only if the run is still ours
	return "stop: another worker owns this run"
}
db.confirm(run, l.refund(rec.Key, refund))
return "refunded " + dollars(refund.Cents)
```

I'd spend most of the review on `markSent`. Suppose the worker loads the row, checks the grant and gets interrupted. Another worker takes over. Who tells the first worker?

Put the check in the write itself. In a real database, use one conditional `UPDATE` to set the status to `sent` only if the run ID, lease number and `not sent` status all still match. If no row changed, stop. **Commit that update before calling the payment provider.**

That order explains the slightly awkward meaning of `sent`. The worker could die just before the call or just after the provider moved the money. Either way, the next worker sees the same status. The `reconcile` function looks up the original key with the provider and saves the receipt if it finds the refund. If the provider has no record of it, the harness stops and asks a person. We don't know enough to send it again.

## What can still go wrong?

A worker can save `sent`, stall, lose its lease and wake up in time to make a very late call. The shift lead's grant can also disappear between the permission check and the call. The provider can use the idempotency key to prevent a duplicate payment. That key tells it absolutely nothing about the shift lead's current job.

For a consequential payment, I'd want the system moving the money to check the grant too. Limit credentials and network access too. A direct call to the refund API with a leaked key bypasses the harness entirely.

## Guidelines

1. **Write down when authority must hold.** Approve, revoke and resume. Check the result against your policy.
2. **Save the exact action.** Change the model's proposal on restart and verify the approved amount stays put.
3. **Recover from the workflow record.** Delete the chat in a test and make sure the refund can still finish.
4. **Check the lease in the conditional save.** Replace the worker after it loads the row and verify that its write fails.
5. **Commit `sent` before calling the provider.** Interrupt the call and verify recovery checks the original key.
6. **Count denied refunds, stuck runs and cases that need a person.** Make sure someone can investigate each stop.

A nightly job reading “approved” out of a spreadsheet has the same problem. If you restarted yours right now, could it tell you whether the last yes still counts, or only that somebody said it?

Next comes the last post in this [series](https://substack.com/@soypetetech). I'll look at how to investigate a run that claims it worked, find what failed and decide whether the fix was worth it.
