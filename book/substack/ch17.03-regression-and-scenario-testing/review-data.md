# Data engineer review — The Text Matched. The Refund Ran Twice.

**Would I finish it?** yes — duplicate delivery is my daily life, and the v2 trap is a good one.
**Would I share it?** yes — with whoever writes our pipeline tests as snapshot diffs.

## What lands
- "Same bug, different door." Retry and redelivery are separate causes, and the table proves it.
- Counting refunds in the payment system instead of trusting the reply.
- Recording why a case was added or retired. Nobody does this with data tests either.

## Where I got lost or rolled my eyes
- "**v3** makes one key per customer message." The post calls v3 "the only one that works." If the customer asks twice in two messages, v3 makes two keys and can pay twice. That's a third door, and I spotted it before the table ended.
- "One refund, correct order, happy customer." `broken` checks the refund count and the outcome. It never checks the order or the amount, so one refund on the wrong order passes.
- "It's a pointer, not a copy, because traces contain customer data." Right reason, but traces usually expire. The pointer then leads nowhere, and I'm back to a test nobody can explain.

## Missing for me
- What a good key is made from. I'd key on the refund being made, not on the message that asked for it.
- What happens to a case when `refund-policy-v3` is replaced. Do I replay it against the old policy or the new one?

## Top 3 edits (ranked)
1. After the results table, say what v3 still misses: two separate messages asking for the same refund get two keys. Change "the only one that works" to "the only one that passes these scenarios," and suggest it as the reader's next mutation.
2. Below the `broken` code, add a sentence saying this excerpt checks count and outcome only, and that a real `must_hold` should also pin the order and the amount.
3. Where `trace_ref` is explained, add that traces expire, so the scenario needs enough in it (conditions, fault, versions, a one-line reason) to make sense after the trace is deleted.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
