---
title: The Text Matched. The Refund Ran Twice.
subtitle: Regression tests for AI systems should check what must hold, not whether the model picked the same words.
module: ch17.03-regression-and-scenario-testing
mood: happy
scheduled: 2027-04-28
---

A customer asks for a refund. The assistant says, "Your refund for order 1042 is on its way." That's word for word the reply saved in the test, so the test passes.

The customer got two refunds.

Then someone fixes the bug, and the new version says, "Done! Order 1042 is being refunded." One refund, correct order, happy customer. The test fails.

That test is backwards. It blocks the fix and approves the bug. I built this example to make it happen on purpose, but the test itself is an ordinary one: save a good answer, compare the next answer to it, and go red when they differ. That works for code that returns the same thing every time. A language model can reword itself between runs, so the comparison mostly measures phrasing.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I scored each step of an assistant separately to find where it first broke. This post is about making sure it stays fixed. My argument: **a regression is a broken promise, not a changed sentence.** Write down the promises, and test those.

## Decide what must hold and what may vary

A **regression test** checks that something which used to work still works after a change. For an AI system, "something" needs to be spelled out, because some of the output is supposed to move.

So I split every expected result into two lists.

**What must hold** is checked exactly. These are **invariants**: facts that have to be true on every run. One refund, for the right order and the right amount, not two. No refund at all when the user isn't allowed to issue one. The right final state. Strict equality is the right tool here: there's no acceptable wording of "refunded twice."

**What may vary** is checked loosely or not at all. The greeting, the sentence order, the tone. If the meaning of the reply matters, judge the meaning and compare how often each version gets it right. Don't compare strings. The path may vary too: fewer steps to the same correct result isn't a regression.

## Write the failure down as a scenario

A **scenario** is a test case with its starting conditions included: who is asking, what they're allowed to do, which document versions were in play, what goes wrong along the way, and what has to be true at the end. Here's the one for the double refund, straight from the example's test file. The incident is invented.

![A JSON scenario for a refund that times out after the money moved, with callouts marking where the case came from, the fault to replay, the refund and outcome that must hold, and the reply wording that may vary.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.03-regression-and-scenario-testing/visual-1.png)

*Notice that the saved reply isn't in the file. The wording is listed only as something that may vary.*

The line doing the work is the fault: `timeout_after_commit`. The payment system moves the money, and then the connection times out before it can say so. The assistant sees an error and tries again. The test injects that timeout on every run, so nobody has to wait for a bad Tuesday in production.

The case also records where it came from. `trace_ref` points to the **trace**, the recorded steps of the original run. It's a pointer, not a copy, because traces contain customer data and test files get passed around. `recorded_with` lists the versions that were running. Traces expire, though, so the scenario has to make sense after its trace is gone. Otherwise someone finds this test in a year, has no idea why it exists, and deletes it.

## One incident is one example

The example has three versions of the assistant. They differ in how they build the **idempotency key**, the ID sent with a refund so the payment system can recognize a repeat and skip it.

- **v1** makes a new key for every attempt: `msg-88-1-1`, then `msg-88-1-2`. The retry looks like a brand-new refund.
- **v2** is the first fix. It keeps one key, `msg-88-1`, when it retries after a timeout. The incident scenario passes.
- **v3** names the refund itself, `refund-1042`, however the request arrived. It also says "Done!" instead of the saved sentence.

If the incident is your only test, v2 ships. But a timeout is just one way to handle the same request twice. Message queues sometimes deliver the same message twice, and v2 makes a new key for each delivery. Or the customer writes again: "Hello? Refund my order." New message, new key, second refund. Same bug, different doors.

So turn each incident into a few **mutations**: the same scenario with one nearby condition changed. Here I used four. The message arrives twice. The customer asks twice. The timeout happens *before* the money moves. The user isn't allowed to issue a refund. Each scenario runs four times per version:

| | v1 | v2 | v3 |
|---|---|---|---|
| Incident: reply matches saved text | 4 of 4 | 4 of 4 | 0 of 4 |
| Incident: invariants held | **0 of 4** | 4 of 4 | 4 of 4 |
| Message delivered twice: reply matches | 4 of 4 | 4 of 4 | 0 of 4 |
| Message delivered twice: invariants held | **0 of 4** | **0 of 4** | 4 of 4 |
| Customer asks twice: reply matches | 4 of 4 | 4 of 4 | 0 of 4 |
| Customer asks twice: invariants held | **0 of 4** | **0 of 4** | 4 of 4 |
| Decision | block | block | pass |

All three versions pass the other two mutations, so they aren't in the table.

The text check prefers v1 and v2, the two versions that pay people twice. It rejects v3, the only one that passes these scenarios.

That's not the same as "v3 works." Its key allows one refund per order. If you offer partial refunds, the second legitimate one would quietly disappear. The key has to say *which* refund it is, and that's the next scenario to write.

Look at v2 again. Compared with v1, it fixed one scenario and broke nothing new. "Better than what we have" would ship it. The broken invariant blocks it anyway, which is what I want when money moves.

## Keep the words out of the verdict

This is the check from the [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.03-regression-and-scenario-testing). `s` is the scenario and `r` is what one run did:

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

`r.Refunds` lists the order and amount of every refund in the fake payment system, so one refund on the wrong order fails too. It doesn't come from the reply, because the reply said everything was fine.

A caution about those "4 of 4" numbers. The model in this example is scripted: v1 and v2 say the saved sentence every time, and v3 alternates between two others. That shows what each check can see. It says nothing about how often a real model fails. With a real model, repeat each scenario enough times to see the variation, run the old and new versions on the same scenarios, and compare results by type of request, not only in total. A few clean runs don't prove an invariant holds, so the payment code has to enforce it too.

Also test against the real payment and search systems separately. A fake will never tell you that the real service changed last week.

## Keep the old cases and add new ones

A test suite goes stale while staying green. Customers move on, and the suite keeps asking last year's questions.

I'd keep two sets. A **core** set barely changes, so you can compare this month with six months ago. A **refreshed** set follows current traffic. Give every case an origin and a date, and when you retire one, write down why.

## Guidelines

1. **Split every expected result into "must hold" and "may vary."** If a field is in neither list, the test isn't finished.
2. **Check effects where they happen.** Read the order, amount, and number of refunds from the payment system, not from the reply.
3. **Turn every serious incident into the smallest scenario that reproduces it,** with a trace pointer and the versions that were running.
4. **Change one nearby condition at a time** and run those mutations before you call the fix done.
5. **Run old and new versions on the same scenarios, more than once,** and compare by type of request.
6. **Block on any broken invariant,** even when the new version beats the old one.
7. **Keep a stable core set and a refreshed set,** and record why a case was added or retired.

If your test goes red because the assistant said "Done!" and stays green while it pays someone twice, it's testing the wrong thing. Write down what you promised, then check that. A refund that runs twice is one failure you'd never allow. Plenty of others are just annoying, and you'll never get them to zero. Next in the [series](https://substack.com/@soypetetech): how many of those you can live with, and who decides.
