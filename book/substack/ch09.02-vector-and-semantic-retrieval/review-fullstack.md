# Full-stack engineer review — The Nearest Chunk Is Not the Answer

**Would I finish it?** yes. The opening bug is one I could ship next sprint, and the post gets to Go code before I lose patience.
**Would I share it?** yes, with the teammate who built our RAG search box on pgvector and stopped at `ORDER BY embedding <=> $1 LIMIT 5`.

## What lands
- The opening. A high similarity score on the wrong version and the wrong customer is a real prod incident, and I can already see the support ticket.
- "Put scope in metadata, not in the vector." That one line changes how I write the query.
- The code snippet is short and readable, and the model-mismatch check is a guard I don't have.
- The diagram caption ("the top-k results are not the prompt") is the takeaway in one line.

## Where I got lost or rolled my eyes
- "if f != nil && (c.Tenant != f.Tenant ...)": a nil filter means no scoping at all. In my service the tenant comes from the session in auth middleware, and it should never be optional. The example shows the unsafe path as the default, which is the exact bug the post warns about.
- "Apply them as filters before or during the search": in practice this matters. With pgvector and an HNSW index, a `WHERE tenant = $2` filter can be applied after the approximate scan, so I get back 2 rows when I asked for 5. Say which one you mean and what happens when it goes wrong.
- "Hydration against the canonical store drops it": that's a second round trip on every request. What does it do to my latency budget? Do I batch-fetch by ID? What happens if the canonical store is down: fail closed, or serve the unhydrated chunks?
- The "Run it with no filter" paragraph packs three ranked results, two passes, and a result into one block of prose. I had to read it twice.
- The judged-workload section reads like theory. "Latency percentiles, stale-result rate, unauthorized-candidate rate" is a good list, but I don't know how to collect the judgments.

## Missing for me
- A small table for the example run: stage (no filter / scoped / hydrated) by top result and why it was dropped.
- One sentence on overfetching: ask for more than k, since filters and hydration drop candidates.
- What "authority" means as a metadata field. It's listed but never defined.

## Top 3 edits (ranked)
1. Make the tenant filter mandatory and sourced from the request's auth context in the snippet or the prose, and name the pre-filter vs post-filter trap (fewer than k results) that real vector indexes have.
2. Add three sentences on the cost of hydration: batch it by ID, overfetch k to cover the drops, and fail closed when the canonical source can't be reached.
3. Replace the "Run it with no filter" paragraph with a three-row table of stage, top result, and drop reason.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
