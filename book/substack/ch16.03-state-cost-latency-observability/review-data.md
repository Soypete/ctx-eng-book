# Data engineer review — Metrics Say Something Changed. Not Why.

**Would I finish it?** yes. The opening (the cost chart dropped because failures got cheaper) is a denominator bug I have shipped myself, and the post stays short.
**Would I share it?** yes. I'd send it to the analytics engineers who build our LLM cost dashboards, and to the platform team that keeps putting `user_id` in Prometheus labels.

## What lands
- "Cost per success charges every failed attempt to the successes that paid for it." That is a metric definition I can put in a dbt model and defend in a review.
- The cohort key, task class plus model-input version, is a grain I recognize. "Adding a field here is a cardinality decision" is the right comment for that struct.
- "Undefined, not zero: nothing worked" handles the null case correctly. Most dashboards get it wrong.
- "Count dropped telemetry" matters to me because telemetry is a pipeline, and a pipeline that can't report its own losses can't be trusted.

## Where I got lost or rolled my eyes
- "attach all of it to the run's terminal outcome." In the opening, the outcome (a refund request in the human queue) shows up *two weeks later*. When does a run become terminal, who writes the outcome, and what happens to cost per success for runs that are still open? Without that, the metric at release time quietly excludes the failures that haven't landed yet, which is the opening bug again.
- "Track p95 and p99 per task class." Percentiles don't roll up. You can't average the p95s of two versions into a task-class p95. Store histograms, or say which layer owns the percentile.
- "Policy and source health ... show up first as rates that drift." Stale sources and lost coverage are my job, and they get one sentence. Measured against what freshness SLA, and keyed to which source version?
- "keep only the durable lineage that audit and reproducibility actually require." Who decides that, and how does it square with deletion requests when traces hold prompt text? This is a retention policy squeezed into half a clause.

## Missing for me
- A small schema: one row per run (run_id, task_class, input_version, outcome, outcome_at, cost by component) next to the metric series built from it. That would show me where the data lives and how the join works.
- A sentence on late-arriving costs like human review, and whether they restate past cohorts.
- How the model-input version is minted and kept immutable. To me that's a data contract.

## Top 3 edits (ranked)
1. Define "terminal outcome" and handle late outcomes. Say how long a cohort stays open before its cost per success is final. Otherwise the main metric repeats the opening mistake.
2. Add one line that percentiles must come from histograms or raw events, not averages of per-series p95s.
3. Expand source health into a concrete signal, such as the share of runs that used a source past its freshness SLA, per cohort.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
