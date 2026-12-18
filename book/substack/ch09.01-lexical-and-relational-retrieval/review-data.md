# Data engineer review — Don't Search for What You Can Look Up

**Would I finish it?** yes. "Classify the question before you pick a retrieval route" is exactly the argument I make when someone wants to dump the billing table into a vector store.
**Would I share it?** yes, with the platform team and the app team building the support assistant, so they ask for a governed read path rather than a reindex.

## What lands
- "Search proposes candidates. Lookups against the system that owns a fact return answers." That maps cleanly to my world: a document index is a derived dataset, and the source table owns the fact.
- The SQL puts tenant scope and as-of time in the query instead of filtering afterward. That's correct, and I rarely see it in LLM posts.
- "'Not found' ... is not a cue to fall back to search." This is the most useful line in the post.
- Keeping source, score type, and retrieval version attached to each result is provenance, even though the post doesn't use that word.

## Where I got lost or rolled my eyes
- "a keyed, scoped query against the **system of record**." In practice the assistant won't query billing's OLTP database. It'll hit a replica, a CDC copy, or a warehouse table that runs minutes to hours behind. The post calls this path "authoritative state" and never mentions lag, so the freshness question it raises earlier has no answer on the path it recommends.
- `effective_at <= $3 ... ORDER BY effective_at DESC LIMIT 1`. "What governed this decision?" is a bitemporal question. If billing backdates a correction, this query returns today's corrected history, not what the system believed at approval time. It also needs a `recorded_at` column, and a tiebreak on `version` for rows with the same `effective_at`.
- "Treat 'not found' as an answer." Agreed, unless the account was created after the last replication run. Then "not found" means "not loaded yet," and the assistant tells a new customer they don't exist.
- "Apply authorization and metadata filters before candidate generation." Who keeps the index's ACL metadata in sync when permissions change upstream? That's a pipeline with its own lag, and the post treats it as a query flag.

## Missing for me
- One sentence on what this asks of the data platform: a read API or a view with a freshness SLA, tenant scoping enforced in the database (row-level security), and a `version`/`recorded_at` contract owned by the source team.
- Who expires the stale March note from the index? The opening failure is partly an index-retention problem, and the post never comes back to it.
- Cost: per-question lookups against production versus a cached projection.

## Top 3 edits (ranked)
1. Add a short paragraph saying the lookup usually hits a replica or a warehouse copy, so it has to return its own freshness (when it was last synced) alongside `version`, and "not found" has to be distinguishable from "not yet replicated."
2. Fix the as-of query, or note its limit: add `recorded_at` for questions about what was known at decision time, plus a `version` tiebreak.
3. Make guideline 6 name provenance and lineage explicitly, and say that ACL metadata on the index is a synced copy with lag.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
