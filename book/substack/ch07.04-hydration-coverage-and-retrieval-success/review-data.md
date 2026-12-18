# Data engineer review — Every Call Succeeded. The Context Didn't.

**Would I finish it?** yes — the 4/4 calls vs 2/3 required split is the same mistake as "the job ran green, so the table is fine," and I've been burned by that one.
**Would I share it?** yes — with my platform team and the app team that keeps calling our warehouse "the RAG source."

## What lands
- "A response that merely arrived doesn't count." This is a data contract check applied per request. It reads like dbt tests for context, and I can sell that to my team.
- The typed outcomes list. Keeping `empty`, `not_found`, `denied`, and `stale` apart is exactly what our freshness and access dashboards try to do, and almost nobody does it downstream.
- The assembly manifest. That's lineage for one model call. Counting from what reached the model, not from the network, is the right grain.
- Plan versioning with split charts. That's schema evolution handled honestly.

## Where I got lost or rolled my eyes
- "fresh enough". Fresh against what? Event time, ingest time, or the time the replica last synced? If "authority=fulfillment" is really a CDC copy in my warehouse lagging 20 minutes, the slot passes and the order state is still wrong. The post never says where the timestamp comes from.
- "`empty`: a valid query established that no matching data exists." From my side, an empty result and a pipeline that hasn't landed the rows yet look the same. Without a watermark or completeness signal from the source, `empty` can't be told apart from `stale`.
- "authority (the system of record)". Most apps read a cache, a search index, or a warehouse copy, not the system of record. Does a replica count as the authority, or as a different slot source?
- "Aggregate by task type and source." Aggregate the pairs how? Summed numerators over summed denominators, or the share of requests with full required coverage? Those give different charts, and the "never a blended percentage" rule gets fuzzy at the dashboard level.

## Missing for me
- Who owns a slot contract: the app team or the data owner of the source? That decides whether a schema change on my side breaks their gate silently.
- What a manifest row looks like (fields, retention, PII in it) and what it costs to store one per request.
- How `denied` connects to existing access policies, so it isn't re-implemented in app code.

## Top 3 edits (ranked)
1. Define "fresh enough" in one or two sentences: name the timestamp the check uses (source `updated_at` or a replication watermark) and say a replica's lag counts against the slot.
2. Add one line separating `empty` from "not landed yet": `empty` needs a completeness or watermark signal from the source, or it should be treated as `stale`.
3. Show a sample manifest row (plan version, slot, source, outcome, as-of timestamp, included or excluded) so I can see what my platform has to emit and store.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
