---
title: Metrics Say Something Changed. Not Why.
subtitle: Group state, cost, and latency by task and version to find the runs worth investigating, then use traces and lineage to test your explanation.
module: ch16.03-state-cost-latency-observability
mood: professor
scheduled: 2027-04-19
---

The cost chart went down after we shipped a new prompt. Somebody posted it in the team channel with a party emoji. Later, refund requests started piling up in the human support queue.

This scenario is invented. The failure is simple: the new prompt made some refund attempts fail faster. A fast failure is a cheap failure, so average cost per run fell. The dashboard was accurate. The celebration was premature.

I want aggregate numbers to tell me that something changed and which runs deserve investigation. I want the records of those runs to tell me whether my explanation holds up. Confusing those jobs is how a cheaper failure becomes a performance win.

## Find the cohort before explaining the case

A **trace** is the timed record of one run: its steps, their duration, and what they touched. **Lineage** connects that run to its versioned sources, transformations, model input, and policy decisions. Together, they help explain a selected case. They cannot establish how the whole population behaved.

That needs **metrics**: counts, totals, and percentiles across many runs. Labels group those measurements into a **cohort**, a set of runs with shared characteristics. Task class, such as refund or lookup, is one useful label. A **model-input version**, identifying the version of the input assembled for the model, is another.

Keep the source and representation versions available too. A representation is a transformed form of source material used by the system. A new model-input version is a place to start investigating; it does not establish whether the prompt, a stale source, or a transformation caused the change.

I want the dashboard to answer a concrete question: did refund runs using this version get worse? An overall improvement can hide that cohort's regression.

## Give the numbers something to point at

**State tells me where work gets stuck.** A workflow has named states, such as `awaiting_approval`, and transitions between them. Emit an event or span—a timed step within a trace—for each attempted and committed transition. Include the run ID, prior and next states, workflow version, expected and committed state versions, policy-check result, and failure class.

Derive time in state, invalid-transition attempts, conflicting state writes, recovery outcomes, and operator interventions from those records. Now a growing queue of stuck refunds has both a population signal and individual transition records to inspect. The count identifies the pileup; the records help explain it.

**Cost needs an outcome denominator.** Count input and output tokens, retrieval, reranking (re-scoring retrieved candidates), transformations, policy checks, tool calls, retries, storage, serving compute, human review, and recovery. Attribute that work to the task class, version cohort, and terminal outcome—the recorded result when the workflow ends.

Cost per run divides spending by attempts. **Cost per success** charges the spending on failed attempts to the outcomes that worked. Show them together. Cheap attempts are not enough if fewer attempts succeed.

But what qualifies as success? In the invented refund story, does it mean the workflow ended, the model said “processed,” or the refund actually happened? Who verifies it? How long can a support escalation arrive after completion, and how will that change the cohort's outcome? Where will late human-review costs land?

Those are questions your metric definition must answer. I would not treat the workflow's success label as proof of the domain result. A trace records what the system did; it is not the source of truth for every domain fact.

**Latency needs the tail and the task class.** Track p50, p95, and p99: the latency thresholds covering 50, 95, and 99 percent of runs. Record queue time, source access, retrieval, transformations, context assembly, required dependencies, model time to first token, generation, policy validation, tools, and persistence.

Use traces to identify the **critical path**, the chain of required steps that determined the run's duration. A cohort's p95 increase says to investigate. It does not say “the model got slower.” Source access or another required dependency may be the explanation. Where does your dashboard compute that percentile, and which runs are included?

Source health belongs in that investigation. Track cache age, stale-source outcomes, and degraded transformations alongside state, cost, and latency. If a refund cohort changes, which source version did it use, and what freshness requirement was that source supposed to meet? Lineage gives you the version to inspect instead of leaving “maybe stale data” as a permanent theory.

## Keep labels boring and evidence reachable

Do not put run IDs, user IDs, prompt text, URLs, or arbitrary error messages into metric labels. **Cardinality** is the number of distinct label combinations; unbounded values can make the metrics backend costly or unusable.

Keep the dimensions bounded. Use **exemplars**, selected pointers from an aggregate measurement to individual runs, to reach the detailed evidence. A run ID belongs in that pointer, not in the grouping key.

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.03-state-cost-latency-observability) aggregates invented, completed workflow records by task class and model-input version. Its `Cohort` type stores each group's totals. This method shows the denominator I care about:

```go
// CostPerSuccess charges every attempt, failed ones included, to the
// outcomes that actually worked. It is undefined with no successes.
func (c *Cohort) CostPerSuccess() (float64, bool) {
	if c.Successes == 0 {
		return 0, false
	}
	return float64(c.CostCents) / float64(c.Successes), true
}
```

The boolean distinguishes a defined result from a cohort with no successes. Nothing worked; reporting zero cost per success would be a strange victory lap.

Run the program with `go run .` from its directory. Start with the refund success counts, then compare cost per run, cost per success, and p95 across versions. The invented records produce cheaper attempts and more expensive successes while an overall latency improvement hides the refund tail.

The example has limits worth reading before copying it. Success means the record's outcome equals `succeeded`; it does not verify refunds or reconcile delayed outcomes. Its exemplars retain the slowest unsuccessful runs. Those pointers help investigate timeouts, but they miss the fast failures in the opening story. For that hypothesis, ask which failed-run references would let you inspect the cheap attempts too. The example demonstrates aggregation, not a complete evidence pipeline.

## Follow the hypothesis back to evidence

**Telemetry** is the metrics, traces, and logs a system emits about itself. It can be incomplete: monitor dropped telemetry and define what happens when a collector, the service receiving it, is unavailable. A missing record is not evidence that nothing failed.

The loop I trust keeps the explanation separate from the alert:

![Cohort metrics and selected run references lead to trace and lineage evidence, a failure hypothesis, and a controlled test before a decision.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.03-state-cost-latency-observability/diagram-1.png)

*Notice that metrics identify the cohort; trace and lineage evidence inform the hypothesis before a controlled test supports a decision.*

Investigate the selected runs, then evaluate a controlled change against a versioned set of cases or a randomized rollout where appropriate. Record assignment—what a run was selected to receive—and exposure—what it actually received—alongside outcomes. Track **guardrail metrics**, the measurements that must remain acceptable while you pursue an improvement.

Preserve enough evidence to revisit that conclusion. Version the telemetry contract: the schemas and meanings of the records your investigation relies on. Stores expire data, access policies change, and privacy requests require deletion. Keep only the minimum durable lineage needed for audit and reproducibility. Keeping everything forever is not the plan.

## Guidelines

1. **Group state, cost, and latency by bounded dimensions such as task class and model-input version.** Keep run IDs and prompt text out of metric labels.
2. **Emit attempted and committed state-transition records.** Make stuck-state metrics lead back to inspectable runs.
3. **Report cost per success beside cost per run.** Define the success criterion and ask how delayed outcomes and review costs affect it.
4. **Inspect latency tails within each task class.** Follow the critical path before naming the slow component.
5. **Choose run references that address the suspected failure.** Check whether slow-run selection hides fast failures, and inspect source versions and freshness.
6. **Check the evidence pipeline.** Monitor dropped telemetry, version record definitions, and limit retained lineage.
7. **Test the hypothesis with a controlled change.** Record assignment, exposure, outcomes, and guardrails before calling the change an improvement.

Metrics tell me where to look. Traces and lineage let me check the explanation against what happened; controlled changes test whether that explanation holds beyond the selected case. That is the standard I want before celebrating the chart. Next in the [context engineering series](https://substack.com/@soypetetech): what it takes to claim a change actually improved the system.
