# Data engineer review — Similar Is Not Connected

**Would I finish it?** yes. The opening dependency question is one I field every week, and the post treats retrieval as a data-movement problem rather than as magic.
**Would I share it?** yes, with the platform and analytics engineers who are being asked to "just expose the catalog to the agent."

## What lands
- "Deduplicate by canonical ID ... not by text" and the lineage list ("which retrievers ... at what rank, through which graph path, under which filters and index versions"). That is a data contract, and I can enforce it.
- Edge provenance: "a declared dependency from one a model guessed." That is the distinction I care about most, and I'm glad it gets named.
- "If two retrievers read the same stale source, fusion will happily agree with itself." Correlated upstreams are a real failure, and almost nobody mentions them.
- The miss taxonomy. Giving each failure a different owner is how incident review actually works.

## Where I got lost or rolled my eyes
- "Limit depth, relation types, time validity, and cost." Time validity gets six words. The graph is a derived table. Who builds it, how often, and what happens to `depends_on` when a service is decommissioned on Tuesday and the graph reloads nightly? Freshness of edges matters more here than freshness of documents.
- "The lazy version runs lexical, dense, graph, and a SQL lookup." This is the only time SQL appears. Most of my dependency data already lives in a warehouse or catalog, and a recursive CTE over an edges table *is* a bounded traversal. Without that line, readers will think they need a graph database before they can try any of this.
- "under which filters and index versions." Which index versions? Embedding model, graph snapshot, ACL snapshot? If I can't name the version, I can't replay the retrieval.
- "`checkout` ... lands last, tied with the billing FAQ." I believe it, but I want to see the numbers. As written, I'm taking it on trust.

## Missing for me
- One sentence or a small diagram on where edges come from: deploy manifests, the lineage tool, an extraction job. Plus `valid_from`/`valid_to` and an edge-source column.
- An example lineage record (a struct or JSON) so I know what schema to land.
- A three-row RRF table for the fusion example.
- Schema evolution: what happens to old paths when someone adds or renames a relation type?

## Top 3 edits (ranked)
1. Add a short paragraph on building and refreshing the graph. Cover where edges come from, how they carry validity windows, and the fact that a stale edge is a pipeline bug before it is a retrieval bug.
2. Show one lineage record, with concrete fields, including the graph snapshot and index versions, so "keep the receipts" becomes a schema.
3. Name the warehouse path: a typed edges table plus a recursive CTE with a depth limit is a legitimate first graph retriever. Then show the RRF scores behind "checkout lands last."

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
