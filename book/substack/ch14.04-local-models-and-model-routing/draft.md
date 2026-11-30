---
title: Cheap Routes Need Acceptance Tests
module: ch14.04-local-models-and-model-routing
scheduled: 2027-03-24
mood: professor
---

The invoice for the model API goes down. The review queue goes up. Nobody connects the two for a month.

Here's an invented version of a story I keep seeing in different forms: a team moves document extraction from a large API model to a smaller model on its own GPU. The provider bill shrinks, the first-attempt dashboard looks fine, and the savings slide gets made. Meanwhile the local model quietly mangles one slice of the documents (say, invoices in a language it rarely saw), and those land in fallback calls and human review that nobody counted as model cost.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything the model sees when it runs: instructions, retrieved data, tool results. The last post compared one-shot calls, loops, and delegated workers, and argued that an extra call earns its cost only by measurably reducing failures. This post applies the same rule to a different choice: *which model* gets the call.

My argument: running a model locally removes a provider invoice, not the cost of inference. And routing between cheap and expensive models is reliable only when two things are observable: which endpoints are allowed to see the task, and whether the cheap answer actually passed.

## Local is a different bill, not no bill

**Inference** is the work of running a model to produce an output. An API provider sells it to you per token. When you run it yourself, you still pay for it, just in different line items: hardware bought or rented, energy, capacity that sits idle at 3 a.m., operations, upgrades, observability, and the incident when the box falls over. I'll call all of that **lifecycle cost**. An API takes part of that burden off you and hands you other tradeoffs instead: price changes, availability, data governance, and a dependency you don't control.

Neither one wins in general. Low utilization can make owned capacity expensive. Steady high utilization can make it look great. So benchmark candidates on *your* workload: real input and output lengths, concurrency, latency target, availability requirement, regions, privacy controls, and the quality bar the task has to clear. Then compare **total cost per successful outcome**, not price per token. A cheap call that fails isn't cheap; it's a down payment on the expensive call that fixes it.

## Capability belongs to a slice, not a model category

"Small models are fine for extraction" and "you need a frontier model (one of the largest, most capable models) for planning" are both vibes. Capability is a measured property of a specific model, prompt, output schema, and distribution of tasks. Measure it on the slices that matter: rare languages, malformed inputs, cases where the right answer is "I can't tell," and what happens downstream when the output is wrong.

**Quantization** (storing a model's weights at lower numeric precision so it fits in less memory and runs faster) makes this sharper. It changes the resource curve. It doesn't exempt you from the quality test. Compare the precision, context lengths, concurrency, and hardware you will actually deploy on the same representative slices. A lower-memory version of the model that loses rare-language recall, valid structured output, or refusal behavior is not cheaper if it creates review and recovery work.

## A router is a prediction, so make it testable

A **router** is the code that decides which model handles a task. It's predicting which route can do the job at lower expected cost, using inputs like task type, risk, language, context size, required tools, and how this kind of task has gone before.

The router runs inside the **host**: the application code that owns the data, enforces permissions, and decides what actually gets sent where. That ordering matters. Some context isn't allowed to leave approved infrastructure, because of data residency rules, contracts, or authorization. So before the router picks the cheapest route, the host checks **eligibility**: which endpoints may process this task at all. If none can, fail closed or ask for an approved route. Never "just this once" send protected context to the API because the local model struggled.

The common pattern is a **cascade**: try the cheaper route first, and move to a more expensive one only if the first answer fails. That only works if you have a reliable **acceptance test**, a check the host runs on the output, such as typed fields that parse and values that pass policy rules. The model's own confidence doesn't count unless you've calibrated it, meaning you've checked that its stated confidence matches how often it's actually right on this exact decision. When the test fails, **escalate**: send the *original* task and evidence to the next route, and record the failure, instead of silently swapping in the second answer.

![A task passes an eligibility check, tries the cheapest eligible route, and either passes the host's acceptance test or escalates with the original task until no eligible route is left.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.04-local-models-and-model-routing/diagram-1.png)

*Notice that eligibility is checked before any model is chosen, and the acceptance test, not the model, decides what counts as done.*

## The cascade in a few lines

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.04-local-models-and-model-routing) uses two fake models (a "local" one and an "API" one) and invented costs. Nothing calls a real model. Each task is an invoice to extract; `Accept` checks that the invoice ID exists and the total parses as a number. In the core of `Route` below, `t` is the task, `chain` is the list of endpoints ordered cheapest first, and `rec` is the per-task record:

```go
routes := Eligible(t, chain) // drop endpoints not approved for this task
for _, e := range routes {
	out := e.Run(t) // always the original task, never the last answer
	err := Accept(out)
	a := Attempt{Endpoint: e.Name, Accepted: err == nil, Cost: e.CostPerCall}
	if err != nil {
		a.Failure = err.Error() // recorded before escalating
	}
	rec.Attempts = append(rec.Attempts, a)
	if err == nil {
		rec.Outcome, rec.Output = "accepted", out
		return rec
	}
}
```

The fake local model returns garbage on the rare-language slice and reports 97% confidence while doing it. The tests check that protected tasks never reach the ineligible API endpoint, that a confident malformed answer fails acceptance, and that escalation gets the original task plus a recorded failure.

The fun test is the cost one. On a mostly English batch, the cascade beats the API-only baseline on cost per success. Shift the batch toward the rare-language slice and the same cascade costs *more* per success than just calling the API, because almost every task now pays for both calls. Same code, same models; the workload changed. That's why "the cheap model works" is a claim about a distribution, and why you need a single-model baseline to compare against.

## Routing has its own failure modes

A router adds things that can break: misclassifying tasks, the task mix drifting away from what you measured, paying twice during escalation, cold-start latency (the wait while a local model that wasn't in memory gets loaded), and inconsistent behavior across models answering the same kind of question.

So record, for every task: the route decision, the model and its precision, the acceptance result, any escalation, and the final outcome. Track quality and policy violations by route, escalation rate, tail latency, total cost per success, and **routing regret**: how much worse the chosen route did than the best route would have for that task. Without those records, a cheap route can look successful while its failures hide in fallback work, which is exactly the invoice-down, queue-up story we started with.

## Guidelines

1. **Compare cost per successful outcome, not per token.** Include failed attempts, escalations, and human review in the numerator.
2. **Benchmark on your workload's slices.** Test the deployed model, precision, and hardware on rare inputs, malformed inputs, and "I can't tell" cases before calling it sufficient.
3. **Check eligibility before routing.** Test that protected context never reaches an unapproved endpoint, and that no eligible route means no model call.
4. **Accept on a host-owned test, not model confidence.** A confident malformed answer must fail.
5. **Escalate with the original evidence and a recorded failure.** Never silently replace the cheap answer.
6. **Keep a single-model baseline and log every route decision.** Track escalation rate, routing regret, and tail latency by route.

The cheapest reliable route is conditional: it meets explicit thresholds for outcome, security, and latency at the lowest expected lifecycle cost, and routing helps only when those thresholds and costs are observable. Next in the [series](https://substack.com/@soypetetech), I'll take that one step further: once cost, latency, quality, and risk are all on the table, why "context efficiency" can't be collapsed into a single score.
