# AI engineer review — The Text Matched. The Refund Ran Twice.

**Would I finish it?** yes — the test that blocks the fix and passes the bug is a setup I've had to defend in code review.
**Would I share it?** yes — with anyone still snapshot-testing agent replies.

## What lands
- v2 is the best part. A fix that passes the incident and fails its neighbor is a failure mode most eval posts skip.
- "`r.Refunds` is counted in the fake payment system." Grade the effect, not the claim.
- `trace_ref` and `recorded_with` in the picture.

## Where I got lost or rolled my eyes
- "only its wording changes between runs." The table shows v1 and v2 matching the saved text 4 of 4. If wording changed between runs, they wouldn't. It looks like wording changes between *versions*.
- "It rejects v3, the only one that works." v3 makes one key per customer message. If the customer writes again, "where's my refund?", that's a new message and a new key. By the post's own logic, that's the same bug through a third door.
- "v2 is the fix," but the opening's fixed version says "Done!", which is v3's behavior.

## Missing for me
- Two of the three mutations have no result. The table covers the incident and double delivery, but not the timeout before commit or the unauthorized user.
- How to read repeats. Is an invariant that held in 4 of 4 runs of a real model a pass?

## Top 3 edits (ranked)
1. Replace "the only one that works" with "the only one that passes these scenarios." Add one sentence: a second message about the same order would get a new key, so that's the next mutation to write.
2. Fix the "only its wording changes between runs" sentence so it agrees with the 4 of 4 and 0 of 4 rows. Say plainly whether replies vary by run or by version.
3. After the table, say in one sentence what happened in the two mutations it leaves out. In the repeats paragraph, add that a clean handful of runs doesn't prove an invariant holds, so the payment code must enforce it too.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
