# Full-stack engineer review — Authorize Before You Rank

**Would I finish it?** yes. The Acme/Globex opener is a bug I could actually ship, and the `Hydrate` snippet shows me the fix in code.
**Would I share it?** yes, with whoever on my team owns our RAG search box and the multi-tenant Postgres setup.

## What lands
- "The filter worked perfectly. It removed all three results." That is a prod incident in two sentences.
- Denied vs. empty is the most useful idea here. Our assistant says "I couldn't find that" for both, and I hadn't thought of that as a bug.
- The pooled-connection trap. "A pooled connection still carrying the previous principal" is exactly the PgBouncer bug I would hit.
- I stopped at the diagram, and the caption ("filtering happens before ranking") tells me what to look at.

## Where I got lost or rolled my eyes
- "A search or vector index can filter during retrieval only if scope metadata was indexed." With pgvector and an HNSW index, my `WHERE tenant_id = $1` can still run *after* the approximate scan, so I get back fewer than k rows. That is the Acme bug again. The post implies that indexing the metadata is enough. Tell me it isn't.
- "Those only work if the session identity is trusted." Trusted how? Give me one line: `SET LOCAL app.tenant_id` inside the transaction, and an RLS policy that reads it.
- `if !s.Caps().FiltersTenant`. The capability contract has four parts, but the code checks one. Where does purpose get enforced? Inside `Search`? I'd like to see it.
- "Then measure: how often unauthorized candidates are generated or included..." This is a list of six metrics with no idea of how I'd collect any of them. Either pick one and show it or cut the paragraph.

## Missing for me
- A Postgres example: one RLS policy, a `SET LOCAL`, and a pgvector query that filters before ranking. Most of us run that stack.
- The cache key as code. The prose lists six fields. A struct or `fmt.Sprintf` would make it stick.
- What the model is told for each outcome. If a slot is `Denied`, what text goes in the prompt so the model says "you don't have access" and not "doesn't exist"?

## Top 3 edits (ranked)
1. Add a short Postgres/pgvector snippet showing tenant scope applied during the ANN query, and warn that a plain `WHERE` on an HNSW index can still post-filter. This is the Monday change for most readers.
2. Show how a `Denied` slot is rendered into the prompt. Otherwise "denied is not empty" stops at the assembler and never reaches the user.
3. Replace the "Then measure" list with one concrete test: seed a second tenant with 10x more matching docs and assert your tenant's doc is still top-1.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
