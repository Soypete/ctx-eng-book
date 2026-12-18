# Data engineer review — Validated Is Not the Same as True

**Would I finish it?** yes. The six gates are basically a data contract plus a quality check on a pipeline I already understand, and the decision record is lineage under another name.
**Would I share it?** yes, with the platform team that owns our ingestion contracts and with whoever on the ML side wants to write LLM output straight into a shared table.

## What lands
- "a proposal, meaning a candidate statement nobody has checked yet." This is staging vs. prod. I'd keep it.
- Quarantine as "a holding area normal retrieval never reads" is a dead-letter table, and keeping rejects so you can see "which extractor, document type, or relation is failing" is exactly how we debug bad loads.
- The decision record includes extractor version *and* rules version. Most people forget the second one.
- "a fact missing from the graph is not evidence that it is false" is the open-world point, made in one plain sentence.

## Where I got lost or rolled my eyes
- "does the new statement replace the old, or do both stand with dates? Decide that explicitly." This is the hardest part for me and it gets two sentences. That is a slowly changing dimension problem (valid_from/valid_to, or overwrite) and it interacts with freshness. When the ticket is three months old, is the statement still current?
- "the same document delivered twice" turns up only in a list of test cases. Idempotency and dedup keys are a gate-level concern. Is a redelivered document a new proposal, or a no-op?
- "whether a later statement replaced it" in the record. Replaced by what mechanism? Is the record append-only? Who can retract an accepted statement, and does retraction cascade to anything derived from it?
- No word on what this costs. An entailment check on every proposal, plus human review, at batch volume. What does it cost per thousand proposals, and how big does the review queue get?

## Missing for me
- A sketch of the decision record as a table schema (columns, keys, partitioning), so I can picture where it lives and how lineage queries hit it.
- How a gate behaves when the rules version changes. Do I re-validate already-accepted statements (backfill), or only new ones?
- Where gates run: inline in the ingestion job, or as a separate promotion step that reads from staging?

## Top 3 edits (ranked)
1. Expand the conflict rule into a short paragraph: choose between overwrite and bitemporal (valid time plus recorded time), and tie it to source freshness, since stale sources are already in your counterexample list.
2. Show the decision record as a concrete schema, or as a struct in the Go example, and say it is append-only.
3. Add one line on reprocessing: when the rules version changes, what happens to statements already in the graph, and how a redelivered document is deduplicated.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
