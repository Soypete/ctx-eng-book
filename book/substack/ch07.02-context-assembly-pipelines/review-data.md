# Data engineer review — Concatenation Is Not a Pipeline

**Would I finish it?** yes. "A failed lookup looks exactly like a lookup that found nothing" is the null-versus-missing-partition bug I chase every quarter, so I'm already on the author's side.
**Would I share it?** yes. I'd send it to the platform team that owns our retrieval indexes, and to whoever is building the assistant on top of them.

## What lands
- Typed outcomes (`ok`, `empty`, `timeout`, `stale`, ...) are a data contract for each read. Without them, "empty" and "failed" get collapsed into `[]`. I already write that rule for my DAGs.
- "Those are four different bugs with four different owners." That's the reason lineage exists, and here it's said in one line.
- Budgeting by role, with authorization applied before ranking, is the correct order. Filter first, then rank.
- Testing the pipeline with fixtures and no model works the same way dbt tests do. That will convince my team.

## Where I got lost or rolled my eyes
- `entry["excluded"].append({"index": i, ...})`: `i` is the record's position in that one result set, which isn't a stable ID. Guideline 4 promises the manifest "says which one" was cut. A position in a result list can't tell me which ticket, at which version, from which index build. Rerun the query tomorrow and the same `i` points to a different record.
- "its timeout and freshness limit": fresh measured against what? The document's effective date, the last index refresh, or the CDC lag from the source system? `stale` only means something if the freshness clock is defined, and a policy can sit in an index for a week after legal superseded it.
- "the policy version": is that the refund policy document's version or the version of the assembly rules? Both belong in the manifest, and the sentence reads as if they were the same field.
- "a hash of the final context": that's good for detecting drift. But if the manifest is my audit record, where does it live, how long do I keep it, and does it hold customer data? The post never says whether the manifest is a log line, a table, or an event stream.

## Missing for me
- A short manifest schema: stable record ID, source snapshot or index version, the freshness timestamp used, and the inclusion or exclusion reason. A field table would do it.
- One sentence on where manifests go (a warehouse table partitioned by date is the obvious answer) and who can query them.
- Cost. Every source line has a token budget, but nothing covers the retrieval spend per call or the storage cost of keeping manifests.

## Top 3 edits (ranked)
1. Record a stable record ID and source version in `included` and `excluded`, not a list position, and show those fields in the JSON example. Without that the manifest can't be replayed or joined back to the source.
2. Define the freshness limit: which timestamp, compared against what.
3. Add one line on where the manifest is stored, how long it's kept, and whether it contains PII, plus a short schema.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
