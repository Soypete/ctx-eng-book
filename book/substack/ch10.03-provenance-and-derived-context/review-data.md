# Data engineer review — Your Summary Remembers What You Deleted

**Would I finish it?** yes. The opening scenario is a real erasure-request bug I have seen, and the post stays short and concrete.
**Would I share it?** yes. I'd send it to our governance and platform channel, with a note that the retention rule needs a fix first.

## What lands
- "Derivation does not shed purpose, retention, tenant, or disclosure restrictions." This is the rule I keep making ML teams accept about derived tables, and here it is applied to summaries and embeddings.
- The lineage record is a good size. `transform` as a version and `policy_decision` as a pointer, not copied reasoning, is how I'd model it.
- Tombstones that reach grandchildren, plus a test for that case. Most pipelines stop one hop down.
- "Keep secrets and sensitive attributes out of that record". The audit-log warning is correct and people often miss it.

## Where I got lost or rolled my eyes
- "`child.Retention = min(child.Retention, p.Retention)`" and "only for 30 days." Thirty days from when? If retention is a duration, a summary made on day 25 from a 30-day ticket lives until day 55. The child has to inherit the parent's absolute expiry timestamp, not its duration. As written, the guideline breaks the thing it's meant to protect.
- "Most systems stop at a source URL." My systems don't. They have OpenLineage, dbt lineage, and column-level lineage in the catalog. What's actually new here is lineage per record and per item, not per dataset. Say that, or I'll assume the author hasn't seen a catalog.
- "With one, you walk the graph." Fine for one ticket. What about a weekly topic summary built from 40,000 tickets? Do I tombstone the whole aggregate when one parent is deleted, or rebuild it? Does the purpose intersection across 40,000 parents shrink to nothing? Aggregates are the common case in my world, and the post skips them.
- `effective_at` is in the JSON but never explained. Is it event time, processing time, or the time of the source version?

## Missing for me
- Where the lineage index lives and what it costs: a Postgres edge table, a graph store, or columns next to the vectors. How many lineage rows does each derived item produce?
- A sentence connecting this to tag propagation in Unity Catalog, Purview, or similar tools, which already push classifications down to derived tables. That shows the idea is familiar and points at where it breaks for unstructured children.
- What a tombstone means inside a vector index (delete plus marker? a filter at query time?) and how long until the delete takes effect.

## Top 3 edits (ranked)
1. Inherit retention as the earliest parent expiry timestamp, not `min` of durations, and fix the "30 days" example to match.
2. Add one paragraph on aggregate children with many parents: what deletion and purpose intersection do there, and whether you tombstone or recompute.
3. Frame the idea as record-level lineage that builds on dataset-level lineage tools (OpenLineage, catalog tag propagation), not as something most systems lack completely.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
