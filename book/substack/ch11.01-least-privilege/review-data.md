# Data engineer review — Grant the Task, Not the Assistant

**Would I finish it?** yes — the four-scope envelope is the same shape as the access policies I already write, and the post is short enough to get through.
**Would I share it?** yes — with our data platform and governance folks, as a "this is what the AI team should be asking us for" link.

## What lands
- "Read-only is not a grant. It is one-quarter of one." That's the argument I have with every team that asks for a read-only warehouse role.
- The four scopes map onto things I already run: principal = role, resource = tenant/table/column policy, temporal = token TTL. Tying an AI feature to vocabulary I already know is useful.
- "pagination that keeps going well past what the task needed" is the real extraction risk on a data platform, and almost no one writes it down.
- Pointing back to the provenance post works: lineage tells you where something came from, a grant tells you who can use it.

## Where I got lost or rolled my eyes
- "Enforce in the host, the resource server, or the database." For data, it has to be *and*, not *or*. If the host checks the envelope but the connection runs as a broad service account, one bypassed tool or one raw SQL path puts us right back at the opening scenario.
- "which tenant, records, fields, paths" and "maximum calls, rows, bytes": the code only checks a resource ID and counts calls. Fields and rows are where my policies actually live (column masking, row-level security), and they're the ones the example skips.
- "when the grant expires": what expires? The grant does, but the summary it produced doesn't. That output lands in a cache, a vector store, or a conversation log, and keeps living with no grant attached.

## Missing for me
- What happens to **derived data** after the envelope expires: summaries, embeddings, cached tool results. Does the output inherit the source's tenant and access policy?
- A database-side example: a scoped role or row-level security policy keyed on the envelope's principal and tenant, so the check holds even if the host has a bug.
- Pre-built retrieval indexes. If the vector store was embedded by an all-tenant service account, a resource-scope check at query time is only as good as the metadata filter on each chunk.
- The audit log as a dataset: where it goes, its schema, how long it's kept. "Not persisted" is fine for a demo, but say what the real version needs.

## Top 3 edits (ranked)
1. Add a short section on derived context: an output carries forward the tenant and policy of its inputs, and expiry has to cover caches and indexes, not just the token.
2. Change guideline 3 to "and the database," and give one concrete line (a scoped role or RLS) so database-side enforcement doesn't read as optional.
3. Either show field or row limits in the code, or narrow the scope list to what the example actually checks and say the rest is left to the data layer.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
