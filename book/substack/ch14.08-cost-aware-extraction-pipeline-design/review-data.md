# Data engineer review — Cheap Extraction, Expensive Pipeline

**Would I finish it?** yes. The stage ledger and the versioned cache key are problems I already deal with, and the opening story is one I've seen.
**Would I share it?** yes. I'd send it to the platform team lead and to whoever owns the extraction service that writes into our warehouse.

## What lands
- "the unit you price is the accepted assertion ... not the processed document." This is the same as pricing rows that pass the data contract, not rows ingested. I'd adopt it as-is.
- The cache key paragraph: "It's wrong in a way that looks like data." Leaving the schema or policy version out of the key is the bug I have actually shipped. The guideline to test that each version change misses the cache is concrete.
- "Corrections, deletions, and schema changes don't patch the index directly. They go back through validation." That's the right answer, and most RAG write-ups skip it.
- Backpressure and per-tenant limits on the review queue. A human queue is a dependency like any other.

## Where I got lost or rolled my eyes
- "For every document version, record work and outcomes at every stage." Where does this live, and what's its grain? One row per assertion per stage, or per document per stage? How do I allocate a batch LLM call's cost across the assertions it produced? Without a grain, two teams will compute different cost-per-accepted numbers from the same pipeline.
- "Maintain | correction, deletion, reprocessing | derived state reconciled." Deletion gets one table cell. When a source is retracted or a GDPR request comes in, I need to find every promoted assertion, index entry, and cached extraction derived from it. The lineage diagram suggests this works, but the post never says the ledger is what makes deletion possible.
- "Divide by the assertions that actually passed validation." Over what window? Rebuild costs show up months after the assertions they fix. Do you amortize them backward, or charge them to the current period? This changes which configuration wins.
- "A cache key needs the source version, the extractor version, the schema version, and the policy version." What about the entity-resolution index version? A resolve decision made against last week's entity table is also stale.

## Missing for me
- A schema for the stage ledger: about six columns (document_version_id, stage, config_version, cost_units, outcome, reason). Even a short SQL `CREATE TABLE` would make this something I can build.
- A sentence on freshness: how long can a source change before it reaches served evidence, and is that a constraint alongside recall?
- How a schema migration affects the reprocessing loop: full backfill, or only the assertion types the change touched?

## Top 3 edits (ranked)
1. Define the ledger's grain and give a minimal table schema, including how batch costs get allocated to assertions. Right now "cost per accepted assertion" can't be reproduced.
2. State the time window for lifecycle cost and how late rebuild or correction costs get attributed.
3. Promote deletion and retraction from a table cell to a sentence or two: the lineage record is what lets you delete everything derived from a source.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
