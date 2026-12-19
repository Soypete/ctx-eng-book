# Data engineer review — Your Failure Budget Can't Buy an Unauthorized Refund

**Would I finish it?** yes — the denominator section is the best thing here for anyone who owns metrics.
**Would I share it?** yes — with the analyst who writes `WHERE label IS NOT NULL`.

## What lands
- "Someone writes a query that skips empty labels, and the hardest requests to judge quietly leave the math." I've reviewed that query.
- 97.6% against 99.2% from the same logs.
- The picture: two alarms on one axis, and day 3 is obvious.

## Where I got lost or rolled my eyes
- "Day 6 spent 24, or 2.4 times that pace." Later I learn "16 of those 24 requests weren't confirmed failures." So only 8 were confirmed, which is under the even pace of 10. The restore may have been triggered by a labeling backlog, and the post never connects the two.
- "Here they count against you until someone judges them." Then what? Labels arrive late. Does day 6 get restated, and does the budget go back up? The chart shows one final number per day.
- `case left <= 0: return "PAUSE releases, budget spent"` comes before the fast-rate check. If the budget is empty *and* v2 is burning fast, the function pauses releases and never says to restore. The bad version keeps its traffic.

## Missing for me
- Where `d.Unauthorized` comes from. The dashboard called that refund a success, so something else had to catch it. I'd want refunds joined to the permission log.

## Top 3 edits (ranked)
1. In the denominator section, connect the 16 unjudged requests back to the day 6 alarm: 8 confirmed, 16 waiting. Say why restoring is still the right call, and that the first thing to check is whether v2 is failing or the judging is behind.
2. Add a sentence on late labels: when a request is judged, restate that day and its budget, and keep the number you acted on at the time.
3. Say how day 3's refund was detected (compare completed refunds with the permission log), and note that `decide` returns one action, so an empty budget hides a needed restore. Or swap those two cases.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
