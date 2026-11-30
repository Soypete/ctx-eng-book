# Data engineer review — The Best Match Was the Old Policy

**Would I finish it?** yes — the refund opener is a data-freshness bug, and the post blames the right layer.
**Would I share it?** yes — with the platform team that owns our document index and the app team that keeps asking us for "a vector DB".

## What lands
- "Ranking measures similarity, not authority" is the sentence I've wanted to send to every RAG team. Authority and supersession are metadata, and metadata is my job.
- "Keep the lineage" with per-retriever ranks and pre-/post-rerank lists. That's row-level lineage for context, and it's the only way to debug a regression.
- "Don't compare raw scores across retrievers... arithmetic on different units." This is a units problem, and the post says so plainly.

## Where I got lost or rolled my eyes
- "this check runs on every candidate before fusion." Before fusion, yes, but after retrieval. If BM25 returns top-20 and 18 are superseded, the filter leaves 2 and the plan reads `insufficient` even though the current policy sat at rank 25. Put the filters in the retrieval query where you can (metadata filters on the index), not only on the candidates it returns. The post never mentions that tradeoff.
- "that this user isn't allowed to see the enterprise contract terms." The intro raises principal-level access, but `eligible()` only checks `p.Sources` and `SupersededBy`. I see no row-level ACL, so readers will assume source scope covers it, and it doesn't.
- "a single 'superseded by' field." Who writes it? When? The post admits it's simplified but never says that someone has to populate `SupersededBy` and `Authoritative` at ingest, from a system of record, under a contract. Without that, the gate is only as good as a field nobody owns.

## Missing for me
- A sentence on where eligibility metadata comes from: the owning system (billing CMS, contract DB), synced on change, with effective dates rather than a supersession pointer, so a policy dated for next month isn't treated as current today.
- Index freshness as a first-class failure: the new policy exists upstream but hasn't been re-embedded yet. "stale indexes" appears once, in a list.
- Cost and retention for lineage logs. Per-request ranked lists add up quickly, and they can hold user queries with PII.

## Top 3 edits (ranked)
1. Add two or three sentences on pre-filter vs post-filter: push eligibility into the index query when you can, because filtering a top-k list can leave a required slot empty when the right document was retrieved too deep.
2. Close the principal gap. Either add a principal/ACL check to `eligible()` or say outright that the example scopes by source only and row-level access is a separate check.
3. Name the data contract: `Authoritative`, `SupersededBy`, and effective dates come from the system of record at ingest, and someone owns them. One line would do.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
