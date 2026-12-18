---
title: Your Agent Loop Needs an Exit Policy
module: ch13.04-loops-retries-and-bounded-autonomy
scheduled: 2027-03-15
mood: broken
---

The refund agent found the order on its first try. Then it called the refund tool with an amount the validator rejected. Then it apologized, wrote a confident paragraph about what it had fixed, and made the same call again. And again. Fifty times, until `max_iterations` finally ran out.

That failure is invented, but the shape is not. The loop "worked": it stopped. It just stopped for the wrong reason, after spending its entire allowance on attempts that changed nothing. An iteration limit keeps the bill finite. It does not make a loop productive, and it does not tell you why the run ended.

This is part of my [context engineering series](https://substack.com/@soypetetech). Last time I wrote about durable execution: saving workflow state at checkpoints so a crash doesn't repeat a payment. This post is about what happens between checkpoints, inside the loop itself. My argument: a production loop needs more than `while not done`. It needs a definition of progress, a classification for every outcome, budgets, and a **terminal state** (the named reason a run ended: completed, denied, out of budget) that software chooses, not the model.

## Why "the model will know when it's done" breaks

An **agent** is a model that proposes an action, usually a call to a **tool** (an application function it's allowed to request), sees the result, and decides what to do next, in a loop. The **harness** is the ordinary application code around it: it validates each proposal, runs the tool, records what happened, and decides whether the loop continues.

Loops are where agents get their power. One uncertain model call becomes a sequence of dependent decisions, and feedback from one attempt can improve the next. But loops also compound everything bad: cost, stale context, duplicated actions, and errors made three steps ago.

The obvious design asks the model to judge its own progress. "Keep going until the task is complete." The problem is that the model's sense of "complete" is just more output. A new paragraph is not progress. "I've fixed the amount" is not evidence that the amount is fixed. A model grading its own answer is a signal, not a completion oracle.

So who decides? I don't split it into "easy decisions for software, hard decisions for the model." Some easy-looking decisions carry authority or irreversible effects. I split it by what has to be guaranteed:

| Decision | The model can | Software must |
|---|---|---|
| Choose a tool | Propose an operation and arguments | Validate schema, state, authorization, and risk |
| Retry work | Suggest a different strategy | Classify the failure and enforce retry policy |
| Finish the task | Claim it's done | Check what the task actually requires and set the terminal state |
| Cause a side effect | Prepare the intent | Re-authorize, deduplicate, execute, and record |

Rules that express **invariants**, things that must be true on every run, belong in software. Judgment can belong to the model as long as the result stays a proposal the harness can check. I call that **bounded autonomy**: freedom inside a boundary that doesn't depend on the model remembering where the boundary is.

## Define progress before you repeat anything

Before a loop repeats, decide what observable progress means for this task. For the refund: a required piece of evidence was filled in (the order ID, the approved amount), a validation error went away, or a plan step completed. Write those down as **required outcomes**, the things that must be true before software will call the task done.

Then stop the loop when any of these happens:

- the required outcomes all hold (success);
- a required outcome becomes impossible;
- nothing new has been filled in for a bounded number of steps (the **no-progress window**);
- a budget runs out: steps, time, tokens, or money;
- authorization disappears; or
- a human needs to look.

In the refund story, a no-progress window of three would have ended the run after the third identical rejection, with a state that says *no progress*, not *iteration limit*. That difference matters at 2 a.m. One tells you the loop is stuck. The other tells you nothing.

Context needs a loop policy too. Don't append every prompt and response forever. Keep durable facts, tool results, decisions, and open constraints as structured state, and summarize the narrative separately. Then test that the summary didn't drop something the next decision needs.

## Retry failures, not business decisions

Retries are where loops quietly do the most damage, because "try again" sounds harmless. It's only safe for outcomes you've classified:

- A **transient** failure, like a timeout on a read that's safe to repeat, can be retried with exponential backoff and **jitter** (a random delay so a crowd of workers don't all retry at the same instant).
- An **invalid proposal** goes back for revision. Repeating the same call is the refund bug.
- An **authorization denial** is terminal until someone changes the authority.
- An **ambiguous side effect** (the refund request went out, the response didn't come back) needs **reconciliation**, asking the payment service what actually happened, before any second attempt.
- A **known permanent failure** takes an alternate path or ends the run.

![The harness classifies every step's outcome; only transient failures and measurable progress send the loop back to the model.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.04-loops-retries-and-bounded-autonomy/diagram-1.png)

*Notice that every exit is chosen by the harness, and none of them is "the model said it was done."*

Local retry rules aren't the whole story. If a dependency is struggling and every worker retries at once, you make the outage worse. A **circuit breaker** temporarily rejects or defers calls to a dependency after repeated failures; it complements per-run attempt limits rather than replacing them. Global concurrency limits, backpressure (slowing intake when downstream is saturated), and a retry budget shared across workers matter alongside the per-loop policy.

## Make the exit policy executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.04-loops-retries-and-bounded-autonomy) is a small loop runner. A scripted function stands in for the model and proposes each step; no real model or payment service is involved. After each step, the harness classifies the outcome in this switch (`r` is the run's state, `p` the policy, `record` the progress check):

```go
switch s.Outcome {
case Denied:
	r.State = "denied" // terminal until authority changes
case Ambiguous:
	r.State = "needs_reconciliation" // never retry blind
case Permanent:
	r.State = "failed"
case Transient:
	if r.Transients++; r.Transients > p.MaxTransient {
		r.State = "failed"
	}
	rec.Backoff = backoff(r.Transients)
default: // Success or Invalid: judge progress, not prose
	rec.Progress = r.record(p, s)
}
```

The `record` function only counts newly filled required outcomes as progress, and only it can set `completed`. The tests check the claims in this post: the repeated invalid refund call stops on no progress after three steps instead of fifty; a step where the model claims it's done never completes the run; filling something the task doesn't require isn't progress; denied, ambiguous, and permanent outcomes end after one step; transient retries are bounded; and a productive loop still stops when its budget runs out.

What it doesn't do: durable checkpoints, the reconciliation itself, or circuit breakers across workers. Those live outside one loop.

## Grow autonomy one boundary at a time

Start with one model call inside a fixed workflow. Add typed output when parsing prose fails. Add a tool when the system needs external data or effects. Add durable state when work has to survive a crash. Add authorization when the task crosses data and action boundaries. Add a loop only when feedback from one bounded attempt actually improves the next.

Every layer brings new failure modes: stale state, schema drift, duplicate effects, recovery bugs, and evaluators that get gamed. Instrument the boundary before you expand autonomy past it. The measures I'd watch: task success by terminal state, invalid proposals, no-progress exits, retry success by failure class, duplicate side effects, budget overruns, and human interventions.

## Guidelines

1. **Write the required outcomes before the loop.** A run completes only when software confirms them, never on a model's completion claim.
2. **Stop on no progress, not just on iteration count.** Test that a repeated invalid proposal exits with a no-progress state well before the step limit.
3. **Classify every outcome before retrying.** Retry only transient failures on safe operations, with backoff and jitter, inside a limit.
4. **Reconcile ambiguous side effects before any second attempt.** Treat a missing response as unknown, not failed.
5. **Make authorization denial terminal.** Test that a denied step ends the run instead of feeding the model another try.
6. **Give every loop a budget and record why it ended.** Log the terminal state so "stuck" and "out of money" are different alerts.

The question isn't how autonomous your agent looks. It's whether the system around it can explain what happened, constrain what happens next, and stop for a reason you can name. Once those controls are explicit, the next constraint is money: next in the [series](https://substack.com/@soypetetech), I'll look at token and context economics, and why the number to optimize is cost per successful outcome, not token count.
