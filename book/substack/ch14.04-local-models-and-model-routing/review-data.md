# Data engineer review — Cheap Routes Need Acceptance Tests

**Would I finish it?** yes. The opening (the invoice goes down, the review queue goes up) is a cost-attribution bug I have shipped myself, so I kept reading to see the fix.
**Would I share it?** yes. I'd send it to the platform/FinOps channel and to whoever owns the extraction pipeline that feeds our warehouse.

## What lands
- "Total cost per successful outcome" is basically the metric I wish we had. It's a cost model with the denominator chosen correctly.
- Checking eligibility before routing is data governance framed the right way. "Fail closed or ask for an approved route" is the same posture as a column-level access policy, and I'd defend it the same way.
- The per-task record (route, model, precision, acceptance result, escalation, outcome) is a lineage record. Good.
- The batch-mix test, where the same cascade loses once the distribution shifts, shows the author understands that "it works" is a claim about a distribution.

## Where I got lost or rolled my eyes
- "Include failed attempts, escalations, and human review in the numerator." How? Human review usually lives in a ticketing tool, not in the inference logs. Without a join key from the review queue back to the task, this guideline can't be computed. That join is the whole problem in the opening story.
- "how this kind of task has gone before". So the router reads history. From where, and how fresh? A router feature that's a day old after a model upgrade is a stale-feature bug.
- "routing regret: how much worse the chosen route did than the best route would have for that task." You only see the route you took. Getting the counterfactual means shadow-running or sampling both routes, which costs money. The post doesn't say this.
- "Accept checks that the invoice ID exists and the total parses as a number." That's a schema check. A total that parses but is wrong still goes through. I'd want a reconciliation check (line items sum to total) at minimum.

## Missing for me
- A concrete schema for the per-task record: columns, keys, and where it lands (a table, an event stream). Even a short DDL or Go struct would do.
- The join path: task_id carried through escalation, fallback, and human review so cost per success is a query and not a spreadsheet.
- Where eligibility labels come from. Is "protected" a tag on the source data, propagated through retrieval? If it's set by hand at the router, it will drift.
- A line on versioning: when the model, quantization, or acceptance test changes, records need a version field or the trend lines lie.

## Top 3 edits (ranked)
1. Add a short section or sidebar showing the per-task record as a table schema with a task_id that survives escalation and human review, and a one-line query for cost per success. This turns the thesis into something a data platform can own.
2. Say that eligibility should come from data classification labels propagated with the context, not from router config.
3. Admit that routing regret requires sampling the counterfactual route, and give a rough cost of doing so (for example, shadow 1 to 5 percent of traffic).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
