# Full-stack engineer review — Your Summary Remembers What You Deleted

**Would I finish it?** yes — the deleted-ticket opener is a bug I could actually ship, and the Go snippet showed up before I got bored.
**Would I share it?** yes — with the teammate who owns our support-bot summarizer job and our RAG search box.

## What lands
- The opener. "The ticket is gone. The summary someone generated from it is not." I have a `summaries` table with no foreign key to anything. That line made me check.
- "A summary of a restricted ticket is still restricted ticket content, just shorter." The whole idea in one sentence.
- The inheritance loop is short enough to read in a code review: intersect purposes, `min` retention, error on mixed tenants. `ErrMixedTenants` is the kind of failure I can act on.
- The diagram caption ("deletion follows lineage edges, not table names") is the most useful line in the post.

## Where I got lost or rolled my eyes
- `"parents": ["ticket:18#p4", "order:91@v7"]` — I guessed `@v7` is a version. What is `#p4`? Paragraph? Partition? Undefined notation in the one JSON sample I'm going to copy.
- "Here `p` is the current parent and `child` is the new item" — the snippet starts mid-loop with `if i == 0`. Show the `for i, p := range parents` line; it costs one line and makes it read as real code.
- "When a source is deleted, each descendant gets a tombstone" — then the post says the example "does not purge a real search index." The search index is exactly where my bug lives. A tombstone row in Postgres does nothing if pgvector still returns the old embedding.
- "rebuilding the exact context a past request put in front of the model, when policy permits" — "when policy permits" is doing a lot of work and I don't know whose policy or what it checks.
- The metrics paragraph is five metrics in one sentence. I skimmed it.

## Missing for me
- Where the restrictions get checked. The post computes the child's purposes at write time but never says the retriever has to filter on `purpose` at query time. Without that, the billing assistant still finds the summary.
- A Postgres shape: a `context_items` table plus a `lineage(parent_id, child_id)` table, and the recursive CTE that finds all descendants for a delete. That is my Monday change.
- What a tombstone does downstream: delete the vector, invalidate the cache key, re-run the summary without the deleted parent?
- When derivation runs: an async job after write, or inline in the request? It changes where I put the inheritance code.

## Top 3 edits (ranked)
1. Add one short "where this runs in your service" step: lineage table plus a recursive descendant query, a purpose filter at retrieval, and what a tombstone triggers in the vector index and cache.
2. Define the `ticket:18#p4` / `order:91@v7` notation and `effective_at` right under the JSON.
3. Show the `for` line in the Go snippet, and turn the metrics sentence into a three-item list.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
