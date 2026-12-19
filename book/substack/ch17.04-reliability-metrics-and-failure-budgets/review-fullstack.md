# Full-stack engineer review — Your Failure Budget Can't Buy an Unauthorized Refund

**Would I finish it?** yes — the day 3 story and the timeline carry it.
**Would I share it?** yes — with our on-call lead and the PM who owns the success-rate dashboard.

## What lands
- The picture. Two alarms on one axis explains the argument without the text.
- The 97.6% / 99.2% table. I have written the query that skips empty labels.
- "The first case never looks at `left`." Good way to read code.

## Where I got lost or rolled my eyes
- "16 of those 24 requests weren't confirmed failures. Nobody had judged them yet." So only 8 failures were confirmed, which is under the even pace of 10 a day. The rollback fired mostly on unjudged requests. In my service, *today's* requests are always the least judged, so this rule could roll back a healthy release because reviewers are behind. The post treats counting them as plain honesty and never mentions that cost.
- "One refund wasn't authorized, which isn't." Who noticed? The dashboard counted it as a success and the permission check evidently let it through. `d.Unauthorized` shows up in the code as a number someone already has. Getting that number is the hard part.

## Missing for me
- How `Unauthorized` gets counted: what is compared with what, and by which job.
- How long a request may stay unjudged before it counts against the budget.

## Top 3 edits (ranked)
1. After the denominator table, say that 8 of the 24 were confirmed and that the restore on day 6 depended on counting the other 16. Then give a rule for normal labeling delay, such as a judging deadline, or comparing v1 and v2 at the same age.
2. In the day 3 paragraph, add two sentences on detection: a check separate from the assistant compares each refund in the payment log with the permission records, and any refund without a match adds one to `Unauthorized`.
3. Explain `o.Rate(d)` and `o.FastRate` in the sentence before the code. Tie them to "2.4 times" and "twice the even pace" so I don't have to guess.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
