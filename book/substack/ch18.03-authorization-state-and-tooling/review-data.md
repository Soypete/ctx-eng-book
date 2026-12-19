# Data engineer review — The Chat Said Approved. The Grant Was Gone.

**Would I finish it?** yes — it's state recovery with a chat window on top, and the five-row table earns the scroll.
**Would I share it?** yes — with the team running approvals out of a spreadsheet. They'll know why.

## What lands
- "When nothing changes, the shortcut works. That's why it survives the demo."
- "Sent" as its own state, and "no record of it" not being proof that nothing happened.
- The spreadsheet line: "A nightly job that reads 'status: approved' from a spreadsheet has exactly this problem."

## Where I got lost or rolled my eyes
- The picture says "what the record says: stop: approver's grant is gone." The text says the opposite: "Notice what isn't on the list: whether the shift lead may still approve refunds. I look that up fresh." The record doesn't know the grant is gone. The permission system does.
- `rec.Status = Dispatched // recorded before the call`. As printed, that's an assignment in memory. If two workers load the same record, both pass every check. The protection comes from saving it conditionally, only if status and lease number haven't changed, and the post never says so.
- "Check authority against current records at the moment of the action, every time." In some approval processes a signature stays valid if the signer had authority when they signed. That's a business rule, and here it's presented as a law.

## Missing for me
- Times. The record stores who and what, but not when they approved or which grant they held. An auditor will ask both.

## Top 3 edits (ranked)
1. Change the picture's label from "what the record says" to something like "what a fresh check says," so it agrees with the text.
2. Under the code, say that "recorded" means committed to the database before the call, and only if the status and lease number are still what we read. If that write fails, stop.
3. Add approval time and the grant relied on to the workflow record, with one sentence saying "authority must still hold at execution" is a rule you're choosing, and why it suits refunds.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
