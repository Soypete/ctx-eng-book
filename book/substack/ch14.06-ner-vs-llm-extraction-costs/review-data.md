# Data engineer review — Price the Assertion, Not the Call

**Would I finish it?** yes. "Cost per accepted assertion" is unit economics I can actually put in a warehouse table, and the post stays short.
**Would I share it?** yes, with the platform lead and the analytics engineer who keeps getting "just use GPT for extraction" tickets.

## What lands
- "Store raw evidence and extractor versions with every assertion. Test that you can rebuild derived data after switching methods." That is lineage plus replayability, and it is the most data-platform sentence in the post.
- The assertion contract reads like a data contract: types, provenance, schema. `Rank` returns an error when the contracts differ, which is the same move as failing a dbt contract check instead of quietly coercing.
- The horizon idea, with the volume and the number of schema changes stated up front, is how I already argue build-vs-buy.

## Where I got lost or rolled my eyes
- "if the schema changed, you still have to reprocess history." This is the biggest line item for my team, and it gets one clause. Backfilling a year of documents through an LLM costs volume times inference, every time the schema changes. `maintenance_and_migration` should spell that out.
- "error_and_recovery" mentions "rebuilding everything derived from it" but stops there. Downstream consumers (dashboards, retrieval indexes, other models) are where a wrong accepted assertion gets expensive. Who gets notified, and how do you find the affected rows?
- "A tagger that labels organization spans... a ruler with a surveyor." Cute, but I would rather see the two output records side by side.
- The `PerAccepted` snippet returns 0 when nothing is accepted. In a ranking, 0 looks like the cheapest candidate. A data person reads that as a bug: it should be infinity or an error.

## Missing for me
- A concrete assertion record: the columns (subject, predicate, object, qualifier, doc_id, span, extractor_version, contract_version, review_status, accepted_at). One table schema would make the contract and lineage advice concrete.
- Freshness. When does an assertion get re-extracted because the source document changed? This is the post's provenance argument applied over time.
- Governance: the extraction sends documents to a hosted model. Data residency and access policy belong in the contract or in the cost.

## Top 3 edits (ranked)
1. Add a short example assertion record (a table or JSON) with provenance and version columns, so "assertion contract" and "store extractor versions" become a schema I could write.
2. Expand the schema-change and backfill cost into its own concrete line: reprocessing history multiplies inference cost by the backlog volume, and that changes which method wins on a moving schema.
3. Fix or explain the `accepted == 0` return value. Return `math.Inf(1)` or an error so a candidate that accepts nothing can't rank first.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
