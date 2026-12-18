# Data engineer review — Memory Is Not an Authorization Model

**Would I finish it?** yes. It's short, and the opening tenant leak is the exact bug I'd expect from a lookup keyed on user ID alone.
**Would I share it?** yes. I'd send it to our data governance and platform team, and to the app team that wants to point an agent at our customer tables.

## What lands
- "Same internal user ID, different **tenant**." That's a composite-key bug, and every data person has seen it. Guideline 2 ("Filter on tenant and subject together") is right.
- "That inference is new data. It should not escape the restriction on the data it came from." This is lineage and policy inheritance on derived datasets, the same rule we apply to dbt models built from PII sources. It's good to see it applied to LLM context.
- "Read permission is not use permission." Purpose-based access is how catalogs tag data. Mapping `purpose` in the envelope to a purpose tag on the fact makes sense to me.
- The decision record ("whose data, for which purpose, under which policy version") is an audit log I could actually query.

## Where I got lost or rolled my eyes
- "the store's retrieval adapter checks each candidate fact against it." Candidate facts have already left the store. If the filter runs in Go after the fetch, the rows were already read, logged, and maybe cached. I want to know whether the tenant and subject predicates are pushed into the query (row-level security, a WHERE clause) or applied to results afterward. At warehouse scale that difference matters for both safety and cost.
- "`f.Purposes`", "`f.SupersededBy`", plus expiry. These fields carry all the weight, and the post never says who populates them. Is it the producing pipeline, a consent service, or a manual tag? If `SupersededBy` is set by a nightly job, there's a freshness window when the old address still passes.
- "lets old context expire." Expire where? A TTL on the fact, on the cached context, or on the conversation transcript? Each one is owned by a different system.
- "Every call returns a decision record." That record holds subject IDs and purposes, so it's personal data too. What's its retention policy?

## Missing for me
- The fact schema itself, as a table or JSON record: `tenant`, `subject`, `purposes`, `origin` (stated/inferred), `source`, `superseded_by`, `expires_at`, `policy_version`. That's the data contract this whole post depends on, and I'm the one who has to produce it.
- One sentence on how revocation reaches derived copies like embeddings, search indexes, and feature tables, even if the details wait for the next post.

## Top 3 edits (ranked)
1. Show the fact record schema next to the envelope and say who writes each policy field. Readers can see the request side but not the data contract it's checked against.
2. Say whether the adapter filters in the query or after the fetch, and recommend pushdown where the store supports it.
3. Add a line on propagation and retention: how fast a superseded or revoked fact stops passing in each copy, and how long decision records are kept.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
