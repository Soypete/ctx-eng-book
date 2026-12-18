# Data engineer review — Candidate Recall Went Up. The Answers Didn't.

**Would I finish it?** yes. The opening, where two bugs trade places behind a flat average, is the same thing I see when two upstream defects cancel out in a row count. I wanted to see how the author pulls them apart.
**Would I share it?** yes, with the platform team that owns our search index and the analytics engineers who keep building "RAG quality" dashboards off one metric.

## What lands
- Splitting candidate recall from admission recall. That's a funnel metric with a named drop-off stage, and I can build that.
- "it should show up in the report as a blocked candidate, not vanish." That's the right instinct for access policy. Silent filtering is how lineage breaks.
- "Treat a provider's success response as a claim, not a result." That's reconciliation, which every pipeline owner already does for loads.
- Reporting labels as **unjudged** instead of counting them as negatives. This is honest handling of nulls.

## Where I got lost or rolled my eyes
- "The old wiki copy of the refund policy is relevant. It is also wrong." So how does the system know that? Authority is a metadata problem: source system, effective date, a superseded-by link. The post names it and then drops it. The Go `switch` has no authority stage at all, so the wiki copy can't be flagged as the first failure.
- "Pool candidates from several routes and from human search when you build the labels." Where do these labels live, and who versions them? If the corpus changes and the judgments don't, your recall numbers drift without anyone noticing.
- "after the call, read the state back." From where? If I read from a replica or a warehouse table that lags the source, a correct refund fails the postcondition. Say to read from the system of record, or allow a bounded retry window.
- The authorization filter runs at query time, but ACLs in the index usually sync on a schedule. Permission lag is a freshness problem, and it isn't mentioned.

## Missing for me
- The trace as a schema: case_id, run_id, config, stage, candidate_id, status (admitted / blocked / unjudged / dropped). Then "first failure by stage" becomes a GROUP BY I can put on a dashboard.
- One sentence on the cost of running ablations on every candidate config. Running oracle + each route + the combination multiplies the eval spend.

## Top 3 edits (ranked)
1. Make authority a scored stage. Say which metadata decides it (status, effective date, canonical source), and add it to the code's stage list or explain why it isn't there.
2. Say where the postcondition reads from (the system of record, not a lagging copy) and how the check handles eventual consistency.
3. Show the trace or report as a small table of rows so data readers can see that it can be queried and versioned along with the relevance labels.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
