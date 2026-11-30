---
title: Your Agent Loop Needs an Exit Policy
subtitle: A production loop needs observable progress, classified outcomes, budgets, and software that decides when to stop.
module: ch13.04-loops-retries-and-bounded-autonomy
mood: broken
scheduled: 2027-03-15
---

The refund agent found the order, submitted an invalid amount, and got rejected. Then it apologized, explained what it had fixed, and submitted the same invalid amount again. It kept going until `max_iterations` ran out.

That failure is invented. The loop “worked”: it stopped. It just spent its allowance on attempts that changed nothing. An iteration limit keeps the bill finite. It does not make a loop productive or explain why the work failed.

Last time in my [context engineering series](https://substack.com/@soypetetech), I wrote about durable execution: saving workflow state at checkpoints so work can recover after a crash without blindly repeating a payment. Now I want to talk about what happens between checkpoints. A production loop needs a definition of progress, a classification for every outcome, budgets, and a **terminal state**: the named reason a run ended. Software must choose that state.

## A completion claim is still a proposal

An **agent** uses a model to propose actions, observe their results, and choose another action. A **tool** is an application function it can request. The **harness** is the application code around the model that validates proposals, invokes tools, records results, and decides whether to continue. That's where this policy lives, including in a Node or TypeScript service.

“Keep going until you're done” leaves the model judging its own work. “I've fixed the amount” is not evidence that the amount passed validation. I treat a model's self-assessment as a signal, not a completion check. If I use a quality evaluator, I need to validate it for the task before its score can justify stopping.

I assign decisions according to **invariants**: things that must hold on every run.

| Decision | The model can | Software must |
|---|---|---|
| Select evidence | Propose relevant information | Enforce scope, provenance, freshness, and budget |
| Choose a tool | Propose an operation and arguments | Validate schema, state, authorization, and risk |
| Retry work | Suggest a different strategy | Classify the outcome and enforce retry policy |
| Finish | Claim completion | Check what the task requires and choose the terminal state |
| Cause a side effect | Prepare the intent | Re-authorize, deduplicate, execute, and record |

That's **bounded autonomy**: freedom inside a boundary that doesn't depend on the model remembering where it is.

## Write down what can change

Define **required outcomes**, the conditions software must confirm before declaring completion, in application policy. For refund preparation, those might be a verified order and an approved refund amount. Preparing a refund is different from executing it; an execution workflow also needs evidence of the payment outcome.

Define progress separately: which observable change brings those outcomes closer? A required evidence field filled, a validation error resolved, or a plan dependency completed can qualify. A fresh paragraph cannot.

For the small Go example below, I use a narrower rule: only newly filled required evidence fields count. Correcting an amount counts when validation establishes the required amount field. Repeating an already accepted order ID doesn't count. Nor does supplying information the task never required.

The **no-progress window** is the bounded allowance for steps without such a change. This isn't a universal setting for every agent. Research and coding tasks may need exploration before an outcome is satisfied. Give those tasks explicit progress conditions, such as a completed dependency or uncertainty reduced according to a specified measure, and a window appropriate to that work. Don't silently equate “read another file” with progress.

Stop when the required outcomes hold, an outcome becomes impossible, the no-progress window expires, a resource budget runs out, authorization disappears, or operator review becomes necessary. Keep step, time, and spending limits alongside the progress check. Productive work can still be too expensive.

## Classify before trying again

Backoff and retry limits are familiar reliability engineering. The agent-specific boundary is that the model can propose another attempt but cannot authorize it or declare the task finished.

Every observed outcome needs a policy:

- **Success:** accept the usable result, then check progress and completion. A successful tool call doesn't necessarily finish the task.
- **Transient failure:** retry a safe-to-repeat operation within a limit. Use exponential backoff, increasing the delay between attempts, and **jitter**, randomizing that delay so workers don't retry together.
- **Invalid proposal:** return it for revision or fail validation. Repeating the rejected call is the refund bug.
- **Authorization denial:** stop until authority changes. More persuasive model output is not new authority.
- **Ambiguous side effect:** the refund request went out, but its response never arrived. Require **reconciliation**, checking what actually happened, before deciding whether another attempt is safe.
- **Known permanent failure:** take an allowed alternate path or end the run.

For effects already attempted, preserve an **idempotency key**, a stable identifier used to prevent duplicate execution of the same operation. Keep it with the pending work and observed result so reconciliation has a specific attempt to investigate. A missing response means unknown, not failed.

![The harness classifies outcomes, checks required evidence and budgets, and chooses whether to continue or exit.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.04-loops-retries-and-bounded-autonomy/diagram-1.png)

*Notice that completion and every other exit belong to the harness, not the model's claim.*

The diagram uses the example's evidence-field progress rule. Across workers, local limits also need dependency protection: a **circuit breaker** temporarily rejects or defers calls after repeated failures, while shared retry and concurrency limits keep individual loops from collectively overwhelming the dependency.

## Make progress executable

The [full runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.04-loops-retries-and-bounded-autonomy) uses scripted steps instead of a real model. `Policy.Required` is a list of required field names in application code. `Step.Filled` lists fields satisfied by a step, and `Run.Filled` tracks those already accepted. In this excerpt, `p` is the policy, `s` the step, and `r` the run:

```go
// record counts progress and decides completion. A completion claim alone is
// not progress; only newly filled required slots are.
func (r *Run) record(p Policy, s Step) bool {
	progress := false
	for _, slot := range s.Filled {
		if isRequired(p, slot) && !r.Filled[slot] {
			r.Filled[slot] = true
			progress = true
		}
	}
```

The rest of the function resets the stalled-step counter on progress and increments it otherwise. It sets `completed` when all required fields are filled, or `no_progress` when the window expires. The outcome classifier handles denial, ambiguity, permanent failure, and bounded transient retries before this check.

The tests exercise repeated invalid proposals, unsupported completion claims, irrelevant fields, terminal failures, bounded retries, and budget exhaustion during productive work. These are control-policy tests, not evidence that a model can reliably validate refunds.

The example trusts its scripted `Filled` values. In production, the harness must derive those values from accepted tool results and validation decisions, not copy the model's assertions. Preserve **provenance**, the source of the evidence, with the observation. Enforce freshness and authorization when using it; an earlier order lookup is not automatically sufficient evidence for a later payment.

The example also records a backoff delay without waiting, checks spending between steps, and leaves reconciliation outside the runner. Its spending check stops subsequent work; it doesn't guarantee an in-flight step stays within the remaining allowance.

## Give the exit an owner

A terminal state ends this loop, not necessarily the business process. For `needs_reconciliation`, preserve pending work and the attempted effect for recovery or operator review. Report that the outcome needs attention. For `denied`, require an authority change; for `no_progress`, report that the run is stuck. Neither should quietly become another identical attempt.

Make that handoff inspectable. Each iteration should record its starting state and plan version, proposal and validation decision, tool outcomes, changed progress condition, resources consumed, and next allowed state. Keep evidence and unresolved constraints as structured state. Those records let an operator distinguish stale evidence, repeated invalid arguments, and exhausted resources without trusting the final apology.

## Guidelines

1. **Define required outcomes in application policy.** Test that a model's completion claim cannot satisfy them.
2. **Measure progress explicitly.** Test that repeated invalid proposals and already-filled evidence cannot reset the no-progress window.
3. **Validate evidence before counting it.** Check its source, freshness, scope, and authorization before accepting an outcome.
4. **Classify every outcome before retrying.** Bound transient retries and verify that denial stops the run.
5. **Reconcile ambiguous effects before another attempt.** Preserve the attempted operation and its idempotency key for that check.
6. **Enforce budgets and record the exit.** Test that productive work still stops at its configured boundary and that the handoff preserves why it stopped.

I want a loop that can explain what changed, what remains unresolved, and why it stopped. That's a more useful target than an agent that sounds autonomous. Next in the [series](https://substack.com/@soypetetech), I'll turn to token and context economics: what that controlled work costs per successful outcome.
