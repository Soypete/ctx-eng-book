# AI engineer review — The Chat Said Approved. The Grant Was Gone.

**Would I finish it?** yes — resume-from-transcript is a live bug in agent code, and the five-row table is sharp.
**Would I share it?** yes — with people building human approval into agents.

## What lands
- "I want software that doesn't take the model's word for it."
- "When nothing changes, the shortcut works. That's why it survives the demo."
- `reconcile` stops when the provider has no record.

## Where I got lost or rolled my eyes
- `case p != rec.Approval.Effect: return "stop: not the refund that was approved"`. The record already holds the exact order and amount. So why is the model proposing the refund again after a restart? Run the stored one. Here a bad re-proposal blocks a valid, approved $40 refund, and "five different right answers" counts that $0 as right. The customer is still owed $40.
- `rec.Status = Dispatched // recorded before the call, in case we die here`. As shown, that's an assignment in memory. The whole recovery story depends on it being saved.
- "a worker holding the old number has to stop." It can pass the `epoch` check, stall, and resume after a new worker takes over. You admit the gap between check and call for grants, but not for leases.

## Missing for me
- Any nod to durable workflow engines. This is what people buy them for. Say what they handle and what they don't: they resume the run, but they won't recheck the grant for you.

## Top 3 edits (ranked)
1. Explain the proposal check. Say that on resume the harness can carry out the stored approval without asking the model, and that `p` matters only when the model proposes something new. Describe row three as "blocked the wrong refund; the approved $40 still needs to go out."
2. Show or describe the save: write `Dispatched` to the database only if the lease number still matches, and call the provider only if that write succeeded. Add leases to "What this doesn't fix."
3. Add two sentences on workflow engines after the record's four bullets: they can store this record and resume the run, but the fresh permission check is still yours to write.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
