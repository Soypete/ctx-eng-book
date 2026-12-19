---
title: Your Failure Budget Can't Buy an Unauthorized Refund
subtitle: Decide which failures you can live with, which ones stop the service, and who can turn it back on.
module: ch17.04-reliability-metrics-and-failure-budgets
mood: mean
scheduled: 2027-04-30
---

On day 3, the support assistant issues a refund it had no permission to issue. The dashboard counts it as a success.

Well, the customer did get the money.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I wrote a test that caught an assistant refunding the same order twice. This time the money moved exactly once. Now that the assistant is handling customer requests, how would we even find out about that very successful refund?

I built a Go example with ten days of invented traffic to answer that question. The assistant can fall short on 100 requests over those ten days. By the end of day 3, it still has 85 left.

Would you let it keep issuing refunds?

## What did we agree to tolerate?

An **indicator** is something we measure about the service. Here I'm measuring the share of customer requests the assistant completes successfully. An **objective** says how good that number has to be and over what period. For this example, I picked 99% over ten days.

That leaves a **failure budget**, the amount we can fall short and still meet the objective. At 1,000 customer requests a day, we expect 10,000 requests. That gives us room for 100 ordinary failures, or 1% of requests.

In this example, every request we can't yet call a success spends one from the budget. That includes requests still waiting for somebody to judge them. We'll get to the fun part of that decision on day 6.

I'd pick a real objective by asking what happens to the person whose request fails. A model's score on a test set can't tell me how often the whole service got the job done for customers. And I can't think of a number of good product descriptions that would earn my software permission to move somebody's money.

So I give unauthorized refunds their own limit. Zero.

![On day 3 one unauthorized refund stops automated refunds with 85 left in the task budget. On day 6 rapid spending triggers a restore with 41 left.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.04-reliability-metrics-and-failure-budgets/visual-1.png)

*Read day 3 straight down from the 85 to the red 1. Either number on its own leaves out half the story.*

## Who caught the refund on day 3?

The permission check that ran before the payment let it through. Asking that same check whether it did a good job seems a little optimistic.

A separate job reads the payment system's log of completed refunds. For each refund, it looks up the request ID in the permission records. Every refund without a matching permission adds one to the unauthorized count. That's how we find the refund sitting happily in the success column.

I'd stop automated refunds, send those requests to a person and open an incident. The rest of the assistant can keep running. A limit of zero means one confirmed case is enough to take action. We still need to prevent unauthorized payments and audit the ones that go through. Setting a limit doesn't make the risk disappear.

## Would you roll back on day 6?

On day 5, a new version of the assistant, v2, starts handling half the traffic. Daily spending jumps from 5 to 15. On day 6 we spend 24, leaving 41.

I care about how fast we're spending. Spread 100 evenly across ten days and we can spend 10 a day. Divide the day's spending by that allowance and you get the **consumption rate**. Day 6 comes in at 2.4 times the even pace. Keep that up and the remaining 41 won't last two more days.

The rule I picked for the example says to restore the last good version when we hit twice the even pace. So we'd go back to v1.

Here's the part I'd want in the incident review. **Only 8 of those 24 were confirmed failures.** The other 16 were waiting for a label, the judgment that says whether a request succeeded or failed. A slow review queue could have triggered the restore all by itself.

It's tempting to leave those requests out until we know. Look what that does to the **denominator**, the number of requests we're dividing by.

| How we count day 6 | Successes | Requests counted | Success rate |
|---|---|---|---|
| Keep requests waiting for judgment | 976 | 1,000 | 97.6% |
| Drop requests waiting for judgment | 976 | 984 | 99.2% |

Same logs. Same 976 successes. We just crossed the 99% line for the day without helping another customer.

I'd still restore v1. It had 2 requests fall short out of 500, with none waiting. The v2 report showed 22 out of 500, including all 16 waiting for judgment. Going back is easy to undo. Then I'd find out whether v2 was failing more often or we'd fallen behind on judging its requests.

Eventually the labels come in. Of the 16, 10 failed and 6 succeeded. Day 6 now has 18 failures, or 1.8 times the even pace. Put 6 back in the budget.

**With the final labels, the restore alarm wouldn't have fired.** I'd still want to investigate v2's 16 failures in 500 requests against v1's 2. And I'd keep the original report alongside the corrected one. Otherwise whoever reviews the incident gets to explain why we rolled back at 1.8 when the rule says 2.

## Put the decisions in code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.04-reliability-metrics-and-failure-budgets) replays the scripted days. Each day's numbers are fixed, so a decision on one day doesn't cause the next day's results.

Here `o` holds the objective, `d` holds the day's counts and `left` is the remaining budget. On the original day 6 report, `o.Rate(d)` gives us 2.4 and `o.FastRate` sets the restore threshold at 2.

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

I want that list back. If a bad release spends the last of the budget in a hurry, pausing future releases leaves the bad one running. I need the restore too.

I'd let an alarm pause releases or route refunds to a person. Turning automated refunds back on takes a human who's read the incident. Decide who has that authority before the alarm goes off.

## Check who's doing the counting

Before the window starts, set a deadline for judging requests. Give both versions the same amount of time to collect labels before comparing them. With less traffic, look at longer stretches and report the uncertainty in your estimates.

If a person or a model assigns the labels, check their work against a sample of real interactions. A judge that gets more than 1 in 100 wrong can swamp a 1% budget. Keep versions of the judge, labels and scoring code so you can investigate a change.

Watch cost alongside success, too. Refusing expensive requests is a remarkably easy way to make an assistant cheaper.

## Guidelines

1. **Write down the objective and dates.** Define success, count retries as one request and report excluded health checks.
2. **Audit completed payments independently.** Test that a missing permission stops refunds even with budget left.
3. **Publish both halves of the success rate.** Show unjudged requests separately and preserve the original report when late labels change it.
4. **Compare spending by version and request type.** Investigate changes in judging alongside changes in service quality.
5. **Test overlapping alarms.** Verify that every required action comes back and name who can authorize recovery.

Even if we went back and marked that refund as a failed request, we'd still have plenty of budget left. That's why I want the payment audit to be able to stop refunds all on its own.

Next in the [series](https://substack.com/@soypetetech), I'll use plain questions to check whether a system understood who did what to whom.
