# Data engineer review — The Nearest Chunk Is Not the Answer

**Would I finish it?** yes — "the index is a copy, so point back to the original" is the first RAG post I've read that treats a vector index like a derived table with lineage.
**Would I share it?** yes — with the platform team that just got asked to "stand up a vector DB" and with whoever owns our document retention policy.

## What lands
- "I treat the output of a vector search the way I treat the output of any query against a derived dataset." That's exactly how I'd frame it, and it gives me a reason to own this thing.
- The versioned-system list ("embedding model, preprocessing, chunking rules, distance function, index settings, and corpus snapshot") reads like a real data contract.
- Filtering on tenant and version before ranking is correct. Without it you have a row-level security hole, not a relevance problem.

## Where I got lost or rolled my eyes
- "decide in advance how corrections and deletions reach the index." This is the hardest part and it gets one clause. Is it CDC off the source, a nightly full rebuild, tombstones? This is the part that lands on my team, and the post skips it.
- "Hydration against the canonical store drops it." So every query fans out a lookup to the source system? At what QPS, against which store, and what happens when that store is slow or down? Fail closed or serve stale? The post never says what this costs.
- "Change any of them and the rankings can change." True, but re-embedding a large corpus is a backfill with real compute cost and a cutover window. Do you dual-write two indexes? Blue/green? "Reject queries embedded with a different model" means an outage if the query side ships first.
- "don't put secrets or unrestricted access-control data into an index whose filters can't actually enforce them". I agree, but it's vague. Is ACL metadata copied into the index (now it can go stale), or is it checked at hydration time? Pick one.

## Missing for me
- A per-chunk schema or table: `chunk_id, doc_id, source_version, embedding_model, ingested_at, deleted_at, tenant, acl_ref`. Say which fields are copied and which are looked up at hydration.
- A small ingestion diagram (source -> chunker -> embedder -> index, with a delete/update path) next to the query-time diagram.
- One sentence on freshness SLAs: how far behind the source the index is allowed to fall.

## Top 3 edits (ranked)
1. Add a short paragraph on the update and delete path: how source changes reach the index (CDC or event vs. rebuild), and what hydration does when the source is unavailable.
2. Add the per-chunk metadata schema as a code block or table, marking each field as copied or hydrated.
3. Name the cost of re-embedding and the migration pattern (build a parallel index, then cut over), so "reject mismatched models" doesn't read as "cause an outage."

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
