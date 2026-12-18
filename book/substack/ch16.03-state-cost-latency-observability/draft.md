---
title: "Metrics Say Something Changed. Not Why."
module: ch16.03-state-cost-latency-observability
scheduled: 2027-04-19
mood: professor
---

The cost chart went down the week we shipped a new prompt. Somebody posted it in the team channel with a party emoji. Two weeks later, refund requests were landing in the human support queue at a rate nobody had planned for.

This scenario is invented, but the mechanism is not exotic. The new prompt made one kind of task fail faster. A fast failure is a cheap failure, so average cost per run fell. The dashboard was accurate. It was answering the wrong question.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I followed a single run backward through its **lineage**: the record of which versioned sources, transformations, and policy decisions became which model input and which effect. That is how you explain one case. This post is about the other half: the aggregate numbers that tell you *which* cases to go explain, and why those numbers are evidence for a hypothesis rather than an answer. Both halves are **telemetry**, the traces, metrics, and logs a system emits about itself.

## One trace is not a population

A **trace** is the timed record of one run: each step, how long it took, and what it touched. Traces are great at "what happened to request 4417?" They are bad at "did Tuesday's release make refunds worse?" because no single run can tell you about the distribution it came from.

That second question needs **metrics**: counts, sums, and percentiles computed across many runs and grouped by a few labels. For an AI system I want those labels to describe a **cohort**, a group of runs that should behave alike: the task class (refund, lookup, summarization) and the version of what went into the model. I'll call that second one the **model-input version**: the prompt template, retrieval configuration, and model that rendered the request. When one of those changes, it becomes a new cohort you can compare against the old one.

Four signals earn a place on that dashboard.

**State.** Most production assistants run a workflow: named states like `awaiting_approval` or `refund_pending`, and transitions between them. Record each attempted and committed transition, then watch time in state, invalid-transition attempts, conflicts where two workers tried to write the same state, and how many runs needed a human to unstick them. A workflow quietly piling up in one state is a failure that no single trace will show you.

**Cost, attributed to outcomes.** Count input and output tokens, retrieval, reranking (re-scoring retrieved candidates), tool calls, retries, and human review, and attach all of it to the run's terminal outcome. Then divide by the outcomes that worked. **Cost per success** charges every failed attempt to the successes that paid for it. That is the number my invented dashboard should have shown.

**Latency, by task class and by tail.** Averages hide the runs your users complain about. Track p50, p95, and p99 (the latency that 50, 95, and 99 percent of runs come in under) per task class, and use traces to find the **critical path**: the chain of steps that actually determined how long the run took.

**Policy and source health.** Denied or unexpectedly allowed actions, stale authoritative sources, and transformations that silently lost coverage all show up first as rates that drift.

## Keep labels boring

Here is the mistake I see when a team first wires this up: they put the run ID, the user ID, or the prompt text into a metric label. Each distinct label value creates a new time series. Unbounded values, which engineers call high **cardinality**, can make the metrics backend expensive or unusable, and they buy you nothing a trace doesn't already provide.

Keep labels to a small, fixed set. When you need to get from a number back to a specific run, attach a few run IDs to the measurement as **exemplars**: sample pointers from an aggregate to the traces behind it. Metrics tell you a population changed. Exemplars hand you the case to read.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.03-state-cost-latency-observability) uses invented runs for two task classes and two model-input versions. In this excerpt, `Key` is the complete set of metric labels and `Cohort` is one group's running totals:

```go
// Adding a field here is a cardinality decision: no RunID, no user data.
type Key struct {
	TaskClass    string
	InputVersion string
}

// Charge every attempt, failed ones included, to the outcomes that worked.
func (c *Cohort) CostPerSuccess() (float64, bool) {
	if c.Successes == 0 {
		return 0, false // undefined, not zero: nothing worked
	}
	return float64(c.CostCents) / float64(c.Successes), true
}
```

Run it and the v2 refund cohort shows the opening scenario in miniature. Cost per run falls from 30 cents to 18 because half the runs fail fast. Cost per success rises from about 33 cents to 36. The overall mean latency improves slightly while refund p95 jumps from 1.3 seconds to 6. Two hundred runs collapse into four series, and the regressing cohort's exemplars point at its two slowest timeouts. The tests assert each of those properties, including that the label set stays fixed.

## A budget is a decision, not an alarm

A **budget** is a limit on what one run or task class may spend: tokens, tool calls, retries, or dollars. Once cost is attributed, budgets can do something better than page someone for every expensive run. A budget should produce an observable decision: admitted, degraded, deferred, rejected, or exhausted. Alert on budget violations and on unexpected shifts in the distribution. A costly run may be exactly right for a high-consequence task.

Telemetry has a cost too. Instrumentation, the code that records it, costs money and fails in its own ways. Export asynchronously where it's safe, bound the queues, decide what happens when the **collector** (the service that receives and forwards telemetry) is down, and count dropped telemetry. **Tail sampling** (keeping a trace only after you know it was slow or failed) is useful, but its buffers and rules are operational costs too. The worst outcome is a telemetry outage that silently blocks the production path it was supposed to watch.

## Telemetry is evidence, not a verdict

My invented team had the right data and drew the wrong conclusion. The opposite error is just as common: the refund p95 jumps after a release, so the release caused it. Maybe. Maybe a source got slow that same day. Dashboards and correlations do not establish causality.

The loop I trust looks like this:

![Cohort metrics and exemplar traces feed a failure hypothesis, which is tested by controlled replay or rollout before a release or rollback decision.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.03-state-cost-latency-observability/diagram-1.png)

*Notice that no arrow goes straight from a metric to a decision: every path runs through a controlled test.*

Use the metric to spot the cohort, the exemplar trace to form a hypothesis, then test that hypothesis with a controlled change: replay a versioned set of cases, or roll out to a randomized slice of traffic. Record who was assigned, who was exposed, the outcome, and **guardrail metrics**, the numbers that must not get worse while you chase the one you're improving. Then release, roll back, or keep investigating.

Two cautions. A trace is evidence about what the system did, not the source of truth for domain facts and not an explanation of what the model was "thinking." And telemetry is not permanent: schemas change, stores expire, privacy requests require deletion. Version your telemetry contracts and keep only the durable lineage that audit and reproducibility actually require.

## Guidelines

1. **Label metrics with bounded values like task class and model-input version.** Test that run IDs, user IDs, and prompt text never appear in the label set.
2. **Report cost per success next to cost per run.** Charge failed and retried attempts to the outcomes that worked.
3. **Track p95 and p99 per task class.** Never accept an overall average as evidence that latency did not regress.
4. **Attach exemplar run IDs to each cohort.** Prefer the slowest or failed runs, so every alarming number links to a trace worth reading.
5. **Make budgets emit decisions.** Record admitted, degraded, deferred, rejected, or exhausted, and alert on violations and distribution shifts.
6. **Count dropped telemetry and test collector outages.** Prove the production path keeps working when the telemetry path fails.
7. **Confirm a suspected regression with a controlled replay or rollout** before you release or roll back on a dashboard alone.

Metrics find the slice; traces explain the case; controlled changes earn the conclusion. Next in the [series](https://substack.com/@soypetetech), I'll pick up where this loop ends: what it takes to claim a context change actually made the system better, and why a benchmark score alone can't make that claim.
