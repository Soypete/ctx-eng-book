# Data engineer review — Cited Is Not the Same as Traceable

**Would I finish it?** yes. The deletion opening is the GDPR ticket I actually get, and the 6/6 vs 2/6 output lands the point fast.
**Would I share it?** yes. I'd send it to the platform team that owns our RAG ingestion, and to whoever thinks the `source_url` column counts as lineage.

## What lands
- "A citation is a pointer, not a lineage." This is the line I'd quote in a design review.
- A provenance contract per item type reads like a data contract for context items. Per-type required fields is how I already think about dbt model contracts.
- "Always report the numerator and denominator... Not one blended percentage." Yes. Blended DQ scores hide broken sources in every warehouse I've owned.
- Breaking coverage down by adapter and transformation version is the right grain. That's where silent schema drift shows up.
- Keeping governance fields apart from lineage fields. Different owners, different SLAs.

## Where I got lost or rolled my eyes
- "Excluded and blocked items still feed the coverage numbers" vs. `item provenance coverage = conforming included items / included items`. If the denominator is included items, excluded and blocked items drop out of it. Which one is it? I'd want a candidate-level denominator stated explicitly.
- "the snapshot or version you read." From where? Postgres rows don't carry a snapshot ID. Is it an Iceberg/Delta snapshot, a CDC LSN, an `updated_at`? This is the field that's hardest to populate, and the post moves past it.
- "Then someone asks... which cached summaries... were built from that row?" No mention of OpenLineage, column-level lineage, or the catalog I already run. Is this a new system or a new consumer of the one I have? Without that, it reads like reinventing lineage on the app side.
- "a deploy fails when the per-type numbers regress." Regress against what baseline, and how much tolerance? A gate with no threshold is just a flaky CI job.

## Missing for me
- A concrete row-type contract with real field sources: `record_key` from the primary key, `snapshot_id` from the table format, `read_at` from the adapter.
- Cost and retention of assembly manifests. Logging per-request lineage is a new high-volume table. And the manifests contain derived data, so they also fall under deletion.
- Deletion reach: embeddings in the vector store, caches, backups. "Delete when the parent is deleted" needs to say which stores that covers.
- Contract versioning: what happens to old manifests when a contract adds a required field?

## Top 3 edits (ranked)
1. Reconcile the coverage formula with "excluded and blocked items still count." Either define a candidate denominator or change the claim.
2. Add one sentence on where the snapshot/version field actually comes from (table snapshot ID, CDC offset), and say that the existing lineage tooling (OpenLineage, catalog) can feed it.
3. Name the stores that deletion propagation has to reach (vector index, caches, manifests themselves), and note the storage cost of manifests.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
