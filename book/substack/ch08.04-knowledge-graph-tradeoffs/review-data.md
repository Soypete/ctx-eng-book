# Data engineer review — Make Your Knowledge Graph Earn Its Keep

**Would I finish it?** yes. "it is **derived state**" is the sentence I'd paste into every graph proposal, and the post backs it up instead of just waving at it.
**Would I share it?** yes. I'd send it to the platform and architecture review channel the next time someone pitches a graph database for "AI context."

## What lands
- "Every copied node and edge needs synchronization, deletion propagation, provenance ... and a way to rebuild." That is the real cost, and most graph pitches leave it out.
- The opening stale-graph scenario is accurate. Our stale tables fail the same way: the numbers look clean, so nobody questions them.
- The failure-injection step ("delete a source record, apply a correction, rebuild") is a test I would actually put in CI.
- "freshness would depend on a fragile duplicate pipeline" belongs on the list of reasons not to build a graph.

## Where I got lost or rolled my eyes
- "The existing interface is a two-hop SQL-style join." A few paragraphs earlier you say "Recursive SQL handles a modest dependency graph" and "compare against good retrieval ... not a strawman." Then the example's baseline is a strawman. A `WITH RECURSIVE` CTE would get the deep chain right, and the claim that "the graph wins" would go away.
- "Nobody rebuilt the graph." Rebuilt how? The post never says whether the projection is a full batch rebuild, an incremental CDC feed, or a scheduled job, and it gives no freshness SLA. Rebuild cadence is where the cost actually lands, and the pilot doesn't measure it.
- "stamp every projection with a source version." Which version? A projection built from a service catalog, a deploy log and an IAM export has three watermarks, not one. I need per-source (or per-edge) versions.
- In `Decide`, `afterRebuild.Precision < pilot.Precision` compares the rebuild against the pilot, not against the baseline. The rule also never checks whether the pilot's precision fell below the baseline's. A pilot that gains recall by returning junk still gets adopted.
- The ontology/SPARQL paragraph reads like a detour. I skimmed it.

## Missing for me
- A sentence on how the projection gets built: CDC from the source tables, tombstones for deletes, and the table and edge it came from recorded on each edge. That last one is lineage, and catalogs already track it.
- Who owns the projection's data contract when the upstream schema changes.
- On authorization: does row-level security from the source carry over to the edges, or does it have to be rebuilt in the graph?
- Even a rough cost estimate: storage, rebuild compute, on-call hours.

## Top 3 edits (ranked)
1. Make the example's baseline a recursive CTE, or say plainly that two-hop is a deliberate weak baseline. As written, the example breaks the post's own "strong baseline" rule.
2. Name the sync mechanism and add rebuild lag as a pilot metric, measured from the source commit to the projection, with per-source watermarks instead of a single "source version."
3. Add a precision check against the baseline to `Decide`, so higher recall bought with junk paths can't pass.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
