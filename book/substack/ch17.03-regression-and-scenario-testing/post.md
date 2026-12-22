---
title: The Text Matched. The Refund Ran Twice.
subtitle: A regression test should catch a second payment even when the assistant says exactly what you expected.
module: ch17.03-regression-and-scenario-testing
mood: happy
scheduled: 2027-04-28
---

“Your refund for order 1042 is on its way.”

The assistant's reply matches the sentence I saved in my test, word for word. The customer got two refunds.

I try another version. “Done! Order 1042 is being refunded.” The right amount goes back to the customer exactly once. My test fails.

I built this Go example to get both verdicts wrong on purpose. The data is invented. The test is pretty ordinary, though. Save a good answer and flag anything that comes back different.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I checked each step of an assistant's work to find where it first went wrong. Once I find a bug like this, I want a **regression test**, a check I can rerun after every change to make sure the bug stays fixed.

## Decide what must hold and what may vary

I split the expected result into two lists.

**What must hold** goes in the test as an exact check. Each of these requirements is an **invariant**, something that has to be true on every run. For this authorized request, I expect one refund of $42 for order 1042 and a final outcome of `refunded`. If the user lacks permission to issue a refund, I expect no money to move and the request to go to a person.

**What may vary** includes the greeting, the order of the sentences and, in this example, the wording of the reply. The assistant can take fewer steps to get the job done, too.

If the customer needs to understand what happened, I'd also grade whether the reply communicates the right outcome. A language model can say the same thing several ways. I'd compare how often each version gets the meaning right. I'm considerably less flexible about the $42.

## Save the part that made it fail

A **scenario** is a test case that spells out the starting state, the user's permissions, how other systems behave and the outcome you expect.

For the double refund, the detail I can't afford to lose is *when* the payment system times out.

![The scenario injects a timeout after payment and requires one $42 refund for order 1042 while allowing the reply wording to change.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.03-regression-and-scenario-testing/visual-1.png)

*Read the highlighted fault and the refund directly below it together. The money has already moved when the assistant gets the error.*

The test sets `fault` to `timeout_after_commit`. The fake payment system records the refund, then times out before it can confirm success. The assistant tries again. If I'd written “simulate a timeout” and returned an error before recording the payment, I'd have a green test for the original bug.

A **trace** records the steps of the original run. Traces can contain customer data, so `trace_ref` stands in for a protected reference. `recorded_with` identifies the assistant and policy versions.

Traces expire. Keep enough detail in the scenario to explain why the timeout goes *after* the payment even when the link goes dead.

## Would you ship the first fix?

The fake payment system accepts an **idempotency key**, an ID it uses to recognize a repeat request and avoid paying again. Here's how the assistant picks that ID.

- **v1** makes a new key for every attempt. The first call uses `msg-88-1-1` and the retry uses `msg-88-1-2`. As far as the payment system knows, we asked for another refund.
- **v2** keeps `msg-88-1` across retries. Replay the incident and the second call moves no money.

I'd be tempted to close the ticket right there. Then I'd want to know what that last `1` means.

It's the delivery number. If the message queue delivers the same message again, v2 builds a fresh key. And if the customer sends another message asking for the same refund, the message ID changes. Either way, we pay twice without a single timeout.

Those are **mutations**, variations on the incident that change a nearby condition to see how far the fix holds up.

For **v3** I used `refund-1042`. The key names the refund. A retry, a second delivery and a second message asking for that refund all get the same key.

Here are the results from the invented example. Each scenario runs four times per version. The replies are scripted. On these refunds, v1 and v2 say the saved sentence every time. The v3 script alternates between “Done! Order 1042 is being refunded.” and “I've refunded order 1042 for you.”

| Scenario and check | v1 | v2 | v3 |
|---|---|---|---|
| Timeout after payment · text matched | 4/4 | 4/4 | 0/4 |
| Timeout after payment · invariants held | **0/4** | 4/4 | 4/4 |
| Message delivered twice · text matched | 4/4 | 4/4 | 0/4 |
| Message delivered twice · invariants held | **0/4** | **0/4** | 4/4 |
| Customer asks twice · text matched | 4/4 | 4/4 | 0/4 |
| Customer asks twice · invariants held | **0/4** | **0/4** | 4/4 |
| Release decision | Block | Block | Pass |

All three versions pass the other two mutations. The timeout happens before payment in one, and the user lacks permission in the other.

Look at v2. It improves on v1 and breaks nothing new. I'd still block the release. We knew going in how many times we could pay for the same refund.

And v3 passes these scenarios. Now suppose you offer partial refunds. That key allows one refund per order, so the payment system would quietly skip a second legitimate partial refund. That's the next scenario I'd write.

## Check the effect where it happened

In the [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.03-regression-and-scenario-testing), `s` is the scenario and `r` is the result of one run. The test reads `r.Refunds` directly from the fake payment system.

```go
// broken lists the invariants this run violated. The reply text is not an
// input to the verdict, because the scenario says wording may vary.
func broken(s Scenario, r Result) []string {
	var b []string
	if !slices.Equal(r.Refunds, s.MustHold.Refunds) {
		b = append(b, fmt.Sprintf("refunds: want %v, got %v", s.MustHold.Refunds, r.Refunds))
	}
	if r.Outcome != s.MustHold.Outcome {
		b = append(b, fmt.Sprintf("outcome: want %s, got %s", s.MustHold.Outcome, r.Outcome))
	}
	return b
}
```

Each refund contains the order and amount in cents. Comparing the whole list catches a duplicate, a wrong order and a wrong amount. Checking `Outcome` alone would miss the double payment. Both versions that paid twice reported `refunded`.

## Know what a clean run buys you

The counts above tell you what the checks caught. They say nothing about how often a real model fails. Repeat runs with a real model to expose variation, and compare the old and new versions on identical scenarios. Set success thresholds by request type as well as overall. A few clean runs can't prove an invariant holds. The payment code still has to enforce it.

Hold external responses fixed while testing your logic. Check current integrations separately so you can catch changes the fake payment system knows nothing about.

Keep a stable core of cases for comparison over time. Refresh a separate set from current traffic. Otherwise you can spend a lot of time getting very good at answering last year's questions.

## Guidelines

1. **Separate what must hold from what may vary.** Check permissions, payments and final state exactly.
2. **Read effects from the system that recorded them.** Test a wrong amount as well as a duplicate.
3. **Save the smallest reproducible incident.** Include the fault, versions and protected trace reference.
4. **Change one nearby condition at a time.** Try redelivery and a repeated request before shipping a retry fix.
5. **Block the release if any run violates an invariant.** Compare repeated runs by request type for the outcomes allowed to vary.
6. **Track where cases came from and how old they are.** Record why you retire one.

The version I'd worry about shipping is v2. I could show you the original incident, the fix and a passing test, and you'd still get paid twice just for asking again. That's why I want the next test written before I close the ticket.

Next in the [series](https://substack.com/@soypetetech), I'll look at failures we can tolerate, how many we can live with and who gets to decide.
