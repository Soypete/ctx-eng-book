---
title: Your Failure Budget Can't Buy an Unauthorized Refund
subtitle: Set a budget for ordinary failures, keep the unacceptable ones out of it, and decide in advance what each one stops.
module: ch17.04-reliability-metrics-and-failure-budgets
mood: mean
scheduled: 2027-04-30
---

It's day 3. The support assistant is having a great week. It's allowed 100 failed requests over ten days, it has used 15, and the dashboard is green.

Also on day 3, it refunds a customer without permission to do that.

The dashboard stays green. It counted that request as a success: the customer asked for money and the customer got money.

That's an invented example, but the mistake in it is easy to make. You add up every kind of failure, set one target, and stay calm as long as the total is under it. In my last post in this [context engineering series](https://substack.com/@soypetetech), I wrote tests for things that must never break, like refunding someone twice. This post is about what happens after you ship, when real requests arrive and some of them fail.

My argument: **a failure budget is for failures you've agreed to tolerate. The ones you haven't agreed to need their own alarm, and leftover budget never silences it.**

## What a failure budget is

Three terms, all borrowed from running ordinary services:

- An **indicator** is something you measure. Here it's the share of customer requests the assistant completes successfully.
- An **objective** is the level you commit to over a period of time. Here: 99% of requests succeed over ten days.
- A **failure budget** is the gap between that objective and perfect. At 1,000 requests a day, ten days is 10,000 requests, and 1% of that is 100. The assistant may fall short 100 times.

A request spends one from the budget whenever nobody can say it succeeded. That includes requests nobody has judged yet, which will matter.

Those numbers come from my example. Pick yours by asking what a failure costs the person on the other end.

The budget is useful because it turns an argument into a subtraction. With plenty left, ship the risky change. With none left, stop and fix things.

A model score can't do that job. "The model did well on our test set" describes the model on a set of questions. An objective describes what happened to the people using the whole system.

## Ten days, two alarms

![A ten-day timeline. Above the axis, the task budget falls from 95 to 19, with a fast drop on day 6 that triggers a restore. Below the axis, a single unauthorized refund on day 3 stops refunds while 85 of the 100 budgeted failures remain.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.04-reliability-metrics-and-failure-budgets/visual-1.png)

*Notice day 3: the budget is nearly full, and refunds stop anyway.*

**On day 3, the lower alarm fires.** Its limit is zero. Six ordinary requests fell short that day, which is fine. One refund wasn't authorized, which isn't. The success label couldn't show that, and neither could the permission check that let it through. A separate job found it by comparing every completed refund in the payment log with the permission records. A refund with no matching permission sets off the alarm. The assistant stops issuing refunds, those requests go to a person, and someone opens an incident.

Those two failures can't share a budget. If they do, an unauthorized refund costs the same as a clumsy product description, and one good week pays for it. Sort failures by what they do to people, and give each kind its own limit.

A limit of zero doesn't mean the risk is zero. It means one confirmed case is enough to act on.

**On day 6, the upper alarm fires.** On day 5 a new version, v2, started taking half the traffic. Daily spending went from 5 to 15, then to 24. There were still 41 left.

What matters is the speed. A budget of 100 over ten days lasts if you spend about 10 a day. Day 6 spent 24, or 2.4 times that pace. I'll call that the **consumption rate**. At that speed, the remaining 41 last less than two more days. The example's rule says that at twice the even pace, go back to the last good version. Waiting for zero leaves no room to be wrong.

Splitting day 6 by version helps too: v1 fell short on 2 of 500 requests, and v2 on 22 of 500. That tells you where to look first. It isn't an explanation yet.

## The denominator is part of the promise

A success rate is a fraction, and the **denominator** is the bottom of it: the requests you decided to count. This is where it gets sneaky. On day 6, 16 of those 24 requests weren't confirmed failures. Nobody had judged them yet.

| How unjudged requests are treated | Day 6 |
|---|---|
| Counted as not yet successful | 976 of 1,000 = 97.6% |
| Dropped from the count | 976 of 984 = 99.2% |

Same day, same logs. One misses the 99% objective. The other looks like a pass. Nobody has to be dishonest. Someone writes a query that skips empty labels, and the hardest requests to judge quietly leave the math.

Counting them has a cost too. Only 8 failures were confirmed on day 6, which is under the even pace of 10. The restore fired because of the other 16, and a slow judging queue could cause the same thing. I'd still restore: all 16 came from v2, v1 had none waiting, and going back is easy to undo. But the first question is whether v2 is failing or the judging is behind.

In the example, the labels arrive later: 10 of the 16 failed and 6 were fine. Day 6 becomes 18, or 1.8 times the pace, and 6 go back to the budget. On the final labels, the alarm wouldn't have fired. v2 still fell short on 16 of 500, against v1's 2. Restate the day, and keep the number you acted on next to it.

So write down how you count before the period starts:

- **Which requests count?** Every customer request does here. Automated health checks don't, and the report says how many were left out.
- **How do retries count?** One request is one outcome, however many attempts it took.
- **What happens to missing labels?** Here they count against you until someone judges them. Set a deadline for judging, and compare versions at the same age, because today's requests are always the least judged.

Then publish the top number, the bottom number, the dates, and the exclusions together.

## Report every alarm

Here's the decision from the [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.04-reliability-metrics-and-failure-budgets). `o` is the objective, `d` is one day's counts, and `left` is the remaining budget. `o.Rate(d)` is the consumption rate, 2.4 on day 6, and `o.FastRate` is the limit of 2:

```go
// decide returns every alarm that fired, so one can't hide another.
func decide(o Objective, d Day, left int) []string {
	var act []string
	if d.Unauthorized > 0 { // never looks at the budget
		act = append(act, "STOP refunds, open incident")
	}
	if o.Rate(d) >= o.FastRate {
		act = append(act, "RESTORE last good version")
	}
	if left <= 0 {
		act = append(act, "PAUSE releases, budget spent")
	}
	return act
}
```

The first check never looks at `left`. Take the unauthorized refund out of day 3 and nothing fires, which is what a single shared budget would have told you.

It returns a list because alarms overlap. If a bad version spends the last of the budget, you need to pause releases *and* take that version down.

The ten days are scripted, so stopping refunds on day 3 doesn't cause day 4's numbers. The example also acts on one day of data. With less traffic, one bad day may be noise, so look at longer stretches and show how uncertain the number is.

Decide ahead of time who can pull each lever. I'm comfortable letting an alert pause a release or send refunds to a person. Turning refunds back on should take a human who has read the incident.

## Two ways a healthy budget still fools you

**Cost.** An assistant gets cheaper if it refuses the expensive requests or looks at fewer documents before answering. Put cost next to the success number, so doing less work doesn't look like a win.

**Bad judges.** If a person or another model decides what counts as success, that judgment can drift. It can also be too rough from the start: a judge that's wrong more than 1 time in 100 can drown a 1% budget. Keep versions of the labels and the scoring code. Every so often, read real conversations and check that the number still agrees.

## Guidelines

1. **Write the objective as a sentence** with who counts, what success means, the percentage, and the dates.
2. **Give failures you won't tolerate their own limit.** Never let them share a budget with ordinary ones.
3. **Find zero-limit failures with a separate check,** such as completed refunds against permission records.
4. **Act on the consumption rate,** not only on an empty budget.
5. **Publish both halves of the fraction,** plus exclusions and unjudged requests. Restate it when late labels arrive.
6. **Name the action and the person for each alarm** before it goes off, and report every alarm that fires.
7. **Split results by version and type of request** before you decide what went wrong.

A budget tells you how much ordinary failure you've agreed to live with. It doesn't make all of it acceptable. It also trusts that someone judged "success" correctly, and that's a lot of trust. Next in the [series](https://substack.com/@soypetetech): checking whether a system understood who did what to whom, by asking it plain questions.
