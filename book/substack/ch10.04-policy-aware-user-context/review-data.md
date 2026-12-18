# Data engineer review — Access Is Not Permission for Every Use

**Would I finish it?** yes. The opening story is the bug I already worry about in our warehouse, a column that is fine for one job and gets copied into a mart for another, and the post stays short.
**Would I share it?** yes. I'd send it to our governance lead and the platform team that owns the feature store, along with the line "this is purpose-based access control, applied to the LLM as one more consumer."

## What lands
- "Access says the record may leave the store. It says nothing about the **purpose**." This is the gap between our grants and our data-use agreements, and I haven't seen it put more cleanly.
- Adapters that report *enforced / unsupported / failed* is something I can build. "'Unsupported' is not permission" is a good rule for any connector, not only for LLM ones.
- Pushing the decision down into stores as "row policies, filtered indexes, API scopes" shows the author knows that no single gateway sits in front of everything.
- The revocation section, "caches, search indexes, summaries, and evaluation datasets", names the copies that deletion requests actually miss.

## Where I got lost or rolled my eyes
- "Each field's policy lists which purposes may use it": where does that policy live? In the catalog, as column tags, in dbt meta, or in a sidecar table? `p.Version != b.PolicyVersion` implies a versioned policy store, but nothing says who owns it or how it gets distributed. That's the part that lands on my platform.
- "Each derived value needs its own permitted purpose, a record of its sources... an expiration". Agreed, but does a derived field's purpose inherit from its sources, intersect with them, or get set by hand? If the address only allows `support`, what may a segment built from it allow? That propagation rule is the hard problem, and the post skips it.
- "revocation latency, and deletion completion": how would I measure deletion completion without an inventory of every copy? That's lineage, from last week's post, but the post never connects the two.
- "Minimize two things separately" doesn't mention cost, though retention classes tied to storage tiers and TTLs would sell this to my team.

## Missing for me
- One concrete policy record, as YAML or a table row: field, purposes, uses, retention class, version. That shows me the schema I'd have to host.
- A sentence on schema evolution: what happens to policies when a column gets renamed or split.
- How this maps to tools I already use (Unity Catalog / Lake Formation tags, Postgres RLS, OPA) so it doesn't read as a new system to buy.

## Top 3 edits (ranked)
1. State the propagation rule for derived values (for example, "a derived field's purposes are at most the intersection of its sources' purposes") and tie it to the lineage from the previous post.
2. Show a sample field-policy record and say where it lives and who versions it.
3. Name one or two existing enforcement mechanisms per store type in the "Push the decision into the stores" section.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
