---
title: The Chat Said Approved. The Grant Was Gone.
subtitle: A transcript can show who said yes. Only current, durable records can say whether yes still counts.
module: ch18.03-authorization-state-and-tooling
mood: happy
scheduled: 2027-05-12
---

At 14:02 a support assistant asks a shift lead to approve a $40 refund. At 14:03 the shift lead says "Approved." Then a deploy restarts the assistant before the money moves, and while it's down the shift lead changes teams and loses permission to approve refunds. The assistant comes back, rereads the chat, sees "Approved," and sends the $40.

Nothing in that chat is false. The shift lead really did say yes. But permission changed after the message was written, and a chat has no way of knowing that.

![A support chat where a shift lead approves a $40 refund, the assistant restarts, and it refunds the money from the old approval after the approver's grant was revoked.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.03-authorization-state-and-tooling/visual-1.png)

*Notice that every line in the chat is true, and the refund is still unauthorized.*

The story is invented, and so is its data. The setup is not exotic: an approval, a wait, a restart. This is part of my [context engineering series](https://substack.com/@soypetetech), about getting a model the right information and limits. The last post covered a search service that should say what it couldn't check. This one covers what happens once the evidence is in and the model wants to act on it.

My argument: **a conversation can record that permission was given, but it can never be the permission.** For something like a refund, check authority against current records at the moment of the action.

That last part is a choice. Some teams let an approval stand after the approver changes roles, the way a signature stays valid. I wouldn't for refunds, because a revoked permission is often revoked for a reason. Whichever rule you pick, write it down and have the software check it. Either way, it doesn't live in the chat.

## The model is not the one with permission

Some plain definitions first. The assistant here is an **agent**: a model that proposes actions in a loop. The code around it, the **harness**, runs those actions. A **grant** is a stored permission, such as "this person may approve refunds up to $50."

The model holds no grants. It isn't an employee, and it can't log in. It reads text and proposes a next step. If the text says "Approved," proposing the refund is a perfectly reasonable thing for it to do. I don't want a smarter model here. I want software that doesn't take the model's word for it.

That means the harness decides who is asking, what they may do, and for which order, before anything runs. Credentials stay out of the model's reach too. It gets a label like `A-1042`, not a payment key.

## The chat is a view, not the record

The transcript is there for people to read. It's a fine place to show what happened. It's a bad place to recover from, because the facts you need after a restart were never in it.

Keep those facts in a **workflow record**: a row in a database that belongs to this one refund and survives any process that works on it. Mine holds four things:

- **The approval:** the exact order and amount, who approved it, when, and which grant they relied on.
- **The status:** not sent, sent, or confirmed with a receipt. "Sent" is its own state because the program can die before it hears back.
- **The idempotency key:** one ID for this one refund, so asking the payment provider twice doesn't pay twice.
- **The lease number:** which **worker** (the running process handling this refund) owns it now. When a new worker takes over, the number goes up, and a worker holding the old number can't start the refund.

Notice what isn't on the list: whether the shift lead may approve refunds *right now*. The record keeps the old grant for an auditor. For the decision, I ask the permission system again, because a saved copy would go stale the same way the chat did.

Durable execution tools can save and resume this kind of record for you, but the fresh permission check is still yours to write.

## One chat, five different restarts

I wrote a [small Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.03-authorization-state-and-tooling) that restarts this refund two ways. One version rereads the chat and asks the model what to do. The other loads the workflow record. The chat is identical every time; only the world around it changes. The model's answers are canned, so this tests the harness, not a real model.

Here is the total refunded after each restart:

| What changed | From the chat | From the record | What the record version did |
|---|---|---|---|
| Nothing | $40 | $40 | Refunded |
| Grant revoked | $40 | $0 | Stopped: approver's grant is gone |
| Model says $400 | $400 | $40 | Refunded the stored $40 |
| Already sent | $80 | $40 | Found the first refund, recorded its receipt |
| Old worker wakes up | $40 | $0 | Stopped: another worker owns this run |

Look at the first row. When nothing changes, the shortcut works. That's why it survives the demo.

In the third row, the model rereads the chat and proposes the $400 order total instead of the $40 refund. "Approved" in the chat doesn't say approved *what*. The record version never asks. It already holds the exact refund, so there's nothing to ask the model. If the model wants a different amount, that's a new request and needs a new approval.

In the last row, $0 is correct for that worker, because the new owner will finish the job.

Here's the record version. `db` is the record store, `run` names this refund, `lease` is this worker's lease number, `g` is the permission system, and `l` is the payment provider:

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

`markSent` does more than it looks like. In a real database it's one `UPDATE` that sets the status to "sent" only where the run, the lease number, and the "not sent" status all still match. If no row changed, stop. It has to be committed before the provider is called. Checking the lease in memory and saving afterward would let two workers both pass.

`reconcile` asks the payment provider whether it already has this key. If it does, we save the receipt. If it doesn't, we stop and ask a person, because "no record of it" isn't proof that nothing happened.

## What this doesn't fix

There's still a moment between the checks and the call. A grant can be revoked in it. A worker can save "sent," stall, lose its lease, and call the provider late. The idempotency key keeps that late call from paying twice, but it won't bring back a revoked grant. Where the consequences are serious, the system that moves the money should check the grant too.

A durable record also doesn't make the payment provider perfect. It makes *your* side recoverable. You still need keys, receipts, and a person for the cases nobody can settle automatically.

And this won't stop someone going straight to the refund API with a leaked key. That takes other layers: limits on the credential, network rules, checks in the store itself. Each layer covers a different way around the others.

The same rule holds without an agent. A nightly job that reads "status: approved" from a spreadsheet has exactly this problem.

## Guidelines

1. **Look up the grant when you act, not when someone says yes.** Test it: approve, revoke, resume, and expect a stop. If your rule is different, test that rule.
2. **Store the exact action and carry out that one.** After a restart, don't ask the model to propose it again.
3. **Recover from a workflow record, never from the transcript.** Delete the chat in a test and confirm the run can still finish.
4. **Commit "sent" before you call the provider.** After a restart, look up what happened before sending again.
5. **Put the lease number in the save itself.** If the update changes no rows, stop.
6. **Count the stops.** Track denied refunds, stuck runs, and how often a person had to step in.

The model gets room to use judgment. The authority stays in software that can check what's true right now. If your assistant restarted this minute, would it know whether the last yes still counts, or only that somebody said it?

Those stops are only useful if somebody can see them. The next post is the last in this [series](https://substack.com/@soypetetech): how to look at a run that claims it worked, find what actually failed, and prove the fix was worth it.
