---
title: Cheap Routes Need Acceptance Tests
subtitle: A cheaper model earns its place only when you can verify its answers, enforce where data goes, and count the recovery work.
module: ch14.04-local-models-and-model-routing
mood: professor
scheduled: 2027-03-24
---

The invoice for the model API goes down. The review queue goes up. The savings slide is already in the deck.

Here's an invented version of that failure: a team moves invoice extraction to a smaller model running on its own hardware. It handles the familiar documents, but mangles invoices in a less common language. Those failures become calls to a more expensive model and human review. The provider bill shrinks because some of the work moved to a different bill.

I want to know whether the cheaper route produces a successful outcome, including what it costs to recover when it doesn't. A cheap call that fails isn't cheap; it's a down payment on the expensive call that fixes it.

The last post in my [context engineering series](https://substack.com/@soypetetech) argued that an extra model call earns its cost only by measurably reducing failures. This one applies the same rule to a different choice: which model gets the call.

## Put the acceptance test before the savings claim

**Inference** is running a model to produce an output. Running it locally still costs hardware, energy, idle capacity, operations, upgrades, monitoring, and incident response. I'll call that **lifecycle cost**. An API transfers some of that work to a provider and introduces its own price, availability, data-governance, and dependency tradeoffs.

The comparison I care about is total cost per successful outcome: count the failed attempts and recovery work as well as the final answer, then divide by successful outcomes. Neither local hardware nor an API wins universally. Utilization and the workload matter.

A **router** is application code that chooses which model handles a task. A **cascade** tries a cheaper model first and moves to another model when the first answer fails a check. That check is the **acceptance test**. The **host**, the application code that controls data and model calls, owns it.

This is where the savings claim gets interesting. Checking that an invoice total parses as a number establishes that it has the expected format. It does not establish that the total matches the invoice. If the check accepts a well-formed wrong answer, the cascade stops there. Calling that a success makes the cost comparison look better without making the extraction better.

My requirement is a test that supports the task's actual quality threshold. Model confidence alone doesn't supply it. Confidence would need to be **calibrated** for this decision: checked against how often those confidence claims correspond to correct answers.

## Decide where the evidence may go

Before choosing a model, the host checks **eligibility**: which model endpoints, the destinations that receive requests, are allowed to process this task. Authorization and data residency, the rules about where data may be processed, constrain that choice.

The task's **context** is everything the model sees, including instructions, source documents, and other evidence. The router needs enough metadata about that context to choose responsibly; that is not permission to send protected evidence to every candidate endpoint. If no endpoint is eligible, make no model call and request an approved route.

When an eligible model fails acceptance, **escalate** by sending the original task and evidence to the next eligible model, while recording the failure. A local failure never makes an otherwise forbidden API eligible. Friday afternoon is not an authorization policy.

![The host checks endpoint eligibility before trying a model, tests each output, and escalates the original task only to another eligible route.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.04-local-models-and-model-routing/diagram-1.png)

*Eligibility controls where evidence goes; the host's acceptance test controls whether the cascade stops.*

## The route in code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.04-local-models-and-model-routing) uses fake local and API models with invented costs. It demonstrates the control flow, not a production model benchmark. Run `go test .` and `go run .` from that directory to exercise the checks and compare workload mixes.

In `Route`, `t` is the original invoice task, `chain` lists endpoints cheapest first, and `rec` records the task's attempts and outcome. `Eligible` removes forbidden endpoints: a task marked `Protected` cannot reach an endpoint whose `AllowsProtected` flag is false. Those flags demonstrate enforcement; they do not establish the provenance or correctness of the classification supplied to the host.

This excerpt omits the early return that records `ineligible` when no route is allowed:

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

`Accept` checks for an invoice ID and a total that parses as a number. This is deliberately a narrow format check. It rejects the fake local model's confident, malformed output; it does not verify invoice accuracy. The example's `accepted` outcome means that this check passed. It is not evidence that a real extraction system meets its quality threshold.

The tests also verify that protected tasks never reach the ineligible API, that no eligible route means no call, and that escalation preserves the original task and records the failed attempt. If the only eligible model fails, the task remains `failed`. The host does not quietly widen permission to finish the job.

## Measure the workload you will actually serve

I would start the comparison with the same representative tasks on the cascade and a single-model baseline. A **slice** is a subset of that workload, such as rare-language documents, malformed inputs, or cases where the correct response is “I can't tell.” Evaluate those slices and the downstream effects of errors, not just the aggregate acceptance count.

The example makes the workload dependence visible: its cascade costs less per accepted outcome on the mostly-English batch and more on the rare-language-heavy batch. In the latter, failed local calls add spend before escalation. These are invented fixtures showing duplicated spend, not measured savings from a deployed model.

For a real comparison, use actual input and output lengths, concurrency, hardware, availability requirements, privacy controls, and latency targets. **Quantization**, storing model weights at lower numeric precision to reduce memory requirements, belongs in that comparison too. Test the precision you will deploy against the same quality threshold.

Treat prior validation results as evidence about the setup and task mix that produced them. Recheck the comparison when that setup or mix changes. Yesterday's success rate is not a guarantee for a changed workload.

Latency needs the same treatment. Escalation adds another attempt, and **cold-start latency** is the wait to load a local model that is not already in memory. Measure **tail latency**, the slow end of request times, against the application's latency threshold. A lower bill doesn't excuse missing that threshold.

## Make the recovery work visible

The example's `Record` groups `TaskID`, `Slice`, `Attempts`, `Outcome`, and `Output`. Each `Attempt` contains the endpoint, acceptance result, failure reason, and cost. That gives the cost calculation a concrete record to inspect: sum all attempt costs, including failures, and divide by accepted outcomes. Remember the limited meaning of “accepted” here.

For deployment, record the model and precision as well. Keep the route decision, acceptance result, escalation, and final outcome together so that fallback work remains attributable to the task. The example does not account for human review or the rest of deployment operations; its invented per-call costs cannot establish your lifecycle cost.

Track quality and policy violations by route alongside escalation rate, tail latency, and total cost per success. Otherwise the dashboard can celebrate lower model spend while the review queue quietly absorbs the difference.

## Guidelines

1. **Define success before comparing costs.** Verify that the acceptance test checks the required outcome, beyond output format.
2. **Enforce eligibility before every model receives context.** Test both forbidden escalation and the no-eligible-route case.
3. **Preserve the original evidence during escalation.** Record the failed attempt before trying another eligible route.
4. **Compare against a single-model baseline on representative slices.** Repeat the comparison when the deployed setup or workload changes.
5. **Check latency under the load you expect.** Include escalation and cold starts when assessing the latency threshold.
6. **Account for every attempt and recovery cost.** Keep per-task outcomes and route records inspectable before claiming savings.

I trust a cheap route when its outcome, security, and latency thresholds are explicit and its lifecycle cost includes the failures. That is the acceptance test for the savings slide, too. Next in my [context engineering series](https://substack.com/@soypetetech): why cost, latency, quality, and risk cannot be collapsed into a single efficiency score.
