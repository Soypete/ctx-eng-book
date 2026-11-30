# Data engineer review — Correct, Late, and Still Wrong

**Would I finish it?** yes — the critical-path framing and the required/optional/deferrable split map cleanly onto how I already think about DAG dependencies and SLAs.
**Would I share it?** yes — with the platform team that owns our search index and feature store, because it names obligations they will inherit.

## What lands
- "Retrieval is a lifecycle, not a lookup." Parsing, chunking, refresh, and deletion propagation are the costs I actually pay, and they're usually left out.
- The 97/3 example is concrete and the arithmetic checks out (mean 508 ms, p99 4 s). It's the right argument against an average on a dashboard.
- Recording omissions as provenance ("I didn't check the help center") is lineage for the answer. I'd want that row in my warehouse.
- Putting caller, tenant, and policy version in the cache key, with a test that fails if two tenants collide, is a real control.

## Where I got lost or rolled my eyes
- "Authorization belongs before candidates... are generated or ranked." I agree, but in a vector index, pre-filtering is the slow, expensive path. It can wreck ANN recall or force a brute-force scan. In a post about latency, that tension needs to be named, not skipped.
- "A cache brings invalidation, freshness, tenancy, and policy-version obligations." Then the cache key holds tenant and policy version but nothing about the data itself. If a refund posts or a help article is deleted, what evicts the entry? A data or index version belongs in that key too.
- "policy version (which revision of the access rules is in force)." Who owns that number, where does it live, and how does retrieval learn it changed? Policies drift between the catalog and the index.
- The lifecycle section lists cost stages but gives no numbers and nothing to measure. Every other section has an example, and this one is only a list.

## Missing for me
- One sentence on freshness as a dependency property: a source can respond on time and still be stale. Is stale treated as "missed deadline" for a required source?
- Where the omission and stage-trace records go (a log, a table, a schema), so I can join them to outcomes later.
- A rough per-stage cost table for the lifecycle (ingest, embed, refresh, delete), even with invented numbers.

## Top 3 edits (ranked)
1. Add a data or index version to the cache key discussion, and say what invalidates an entry when source data changes or is deleted.
2. Acknowledge that pre-filtering by permission can cost latency and recall in vector search, and say how to pay for it (partitioning by tenant, filtered indexes, or a measured fallback).
3. Give the lifecycle section one concrete number or measurement so it matches the rest of the post.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
