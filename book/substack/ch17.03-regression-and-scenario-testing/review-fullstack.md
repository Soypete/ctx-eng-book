# Full-stack engineer review — The Text Matched. The Refund Ran Twice.

**Would I finish it?** yes — the passing test on a double refund is a bug I could have written.
**Would I share it?** yes — with whoever added snapshot tests around our chat endpoint.

## What lands
- "Must hold" and "may vary" is a split I can use in a test file today.
- The annotated JSON. I understood the scenario format before reading the prose.
- "`r.Refunds` is counted in the fake payment system." That's the line I'd quote in code review.

## Where I got lost or rolled my eyes
- "It rejects v3, the only one that works." v3 makes one key per customer *message*. If I send "refund please" and then "hello? refund my order," that's two messages, two keys, and two refunds. v3 passes the tests shown; it doesn't "work." The post just told me one incident is one example, then stops one mutation early.
- "The model in this example is scripted, and only its wording changes between runs." But the table says v1 and v2 match the saved text 4 of 4. If wording changes between runs, how do all four match? It looks like wording changes between *versions*.
- "Here I used three" mutations, but the table shows only one of them. I went looking for the other two.

## Missing for me
- The line that builds the idempotency key in each version. That's the actual fix, and I only get it in prose.

## Top 3 edits (ranked)
1. Replace "the only one that works" with "the only one that passes these scenarios," and add a sentence saying that two messages asking for the same refund would still get two keys under v3. Make that the next mutation to write. It strengthens the section's point.
2. Fix the "only its wording changes between runs" sentence so it agrees with the 4 of 4 and 0 of 4 rows. Say exactly what varies, and between what.
3. Add one sentence under the table with the result of the other two mutations (timeout before the money moves, user not allowed), or say they're left out and why.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
