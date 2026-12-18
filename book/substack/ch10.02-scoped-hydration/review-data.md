# Data engineer review — Authorize Before You Rank

**Would I finish it?** yes. The Acme/Globex crowd-out opening is a failure I can picture on a shared index, and the post stays concrete.
**Would I share it?** yes. I'd send it to the platform team that owns our shared search/vector index and to whoever is planning "add RAG over the warehouse."

## What lands
- "Nothing unauthorized reached the model. Unauthorized data still decided what the model saw." That's the right way to put inference leakage, and it's the line I'd quote in a design review.
- The per-store enforcement list. "A search or vector index can filter during retrieval only if scope metadata was indexed. ACL changes and deletions have to propagate into it" is the one claim here that puts work on my pipeline, and it's correct.
- The pooled-connection trap with session attributes. Anyone who has run Postgres RLS behind PgBouncer has been bitten by this.
- Putting policy version in the cache key. That's how I'd version any derived dataset.

## Where I got lost or rolled my eyes
- "ACL changes and deletions have to propagate into it." This gets one clause and then the post moves on. Propagation is a pipeline: CDC from the source of truth for permissions, a re-index or metadata-update job, and a lag SLA. A stale ACL is a freshness bug, and the post never says who owns it or how stale is too stale.
- "how fast revocation propagates." This is listed as a metric with no target and no way to measure it. I need to know what counts as the start (revoked in the IdP? in the wiki?) and what counts as the end (gone from the index? from the cache?).
- "Invalidate on ... source deletion." Deletions also have to reach the embeddings, the summaries, and any derived chunks. The post points at provenance next time, but deletion lineage belongs here.
- The search-store bullet doesn't cover cost. Pre-filtering high-cardinality tenant/ACL metadata in an ANN index can hurt recall or force per-tenant partitions. That tradeoff is the real decision a data team makes.

## Missing for me
- A schema sketch of the scope metadata on an indexed chunk: tenant_id, acl principals or groups, classification, policy_version, source_updated_at, indexed_at.
- A small diagram of the ACL propagation path (source permissions -> CDC -> index metadata -> cache invalidation) with the lag marked.
- One line on partition-per-tenant vs. a shared index with filtered search.

## Top 3 edits (ranked)
1. Expand "ACL changes and deletions have to propagate" into a short section: the propagation pipeline, its owner, and a staleness SLA. Add a `stale` example to the test list that ties back to the slot outcomes.
2. Show the indexed chunk's scope-metadata schema, so data teams know exactly which fields their ingestion has to write.
3. Name the filtered-ANN vs. per-tenant-partition tradeoff (recall, cost) in the search bullet.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
