# AI engineer review — Your Failure Budget Can't Buy an Unauthorized Refund

**Would I finish it?** yes — the denominator section earns it.
**Would I share it?** yes — with a team that reports one "agent success rate."

## What lands
- 97.6% versus 99.2% from the same logs. I've seen unjudged rows vanish exactly this way.
- Day 3 in the picture: 85 left and refunds stop anyway.

## Where I got lost or rolled my eyes
- "You still need the permission check that prevents it and the log that lets you find it." That's the whole hard part in one line. The dashboard scored this refund a success, so what counted it as unauthorized? If it's the same check that let it through, the lower alarm reads zero forever.
- `case left <= 0: return "PAUSE releases, budget spent"` sits above the fast-rate case. If a bad version burns the last of the budget, this says pause and never says restore, so the bad version stays live. One return value also can't report two alarms at once.
- "All 16 came from v2, so dropping them hides the problem." Or the judge is behind on v2. The rollback fires at 24, and only 8 were confirmed failures. Treating unjudged as failed is defensible, but then a slow labeling queue can trigger a rollback. Say so.

## Missing for me
- Judge error. With a 99% objective, a judge that's wrong a few percent of the time swamps the budget. "Stale judges" covers drift, not a judge that was never precise enough.

## Top 3 edits (ranked)
1. Add two sentences to the day 3 section on how the refund was caught: an independent comparison of completed refunds against the permission records, separate from the check that ran before the refund.
2. Make the code and text handle both alarms. Either put the fast-rate case before the empty-budget case, or return a list of actions, and say why.
3. In the denominator section, note that 8 of day 6's 24 were confirmed, and that counting unjudged requests as failures means labeling delay can trip the alarm. Add one line to "Stale judges": the judge's own error rate has to be well below the failure rate you're trying to measure.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
