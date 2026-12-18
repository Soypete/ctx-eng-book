# Data engineer review — Fast Is Not Fresh

**Would I finish it?** yes. The opening (cache says `Basic`, billing says `Premium`) is a bug I've been paged for, and the post moves quickly.
**Would I share it?** no, not yet. Once the freshness check is fixed, yes: I'd send it to the platform team and the app team that reads our tables.

## What lands
- The five timestamps. Event, effective, snapshot, indexed and retrieval time are bitemporal modeling, and "Retrieval time is the one everybody logs, and the least useful" is true in every warehouse I've run.
- "Name one authority per gating field" is a system-of-record rule. I can map it straight onto our data contracts.
- The outcome table. Keeping `empty` separate from `timeout` and `denied` is exactly what we fight for in DQ checks, where a null and a failed load look the same.
- "Querying five of them in parallel does not give you a coherent snapshot." Correct, and it rarely gets said.

## Where I got lost or rolled my eyes
- "Freshness is judged on when the value became true, not when we fetched it." Then the code runs `Now().Sub(authority.Effective) > in.MaxAge`. That measures how old the fact is, not how far behind the source is. An upgrade that took effect two days ago and is still true is correct current state. Under Guideline 1 ("a value fetched now but effective two days ago is rejected for a task with a one-day policy"), every long-lived entitlement fails. Staleness is about lag: how far the copy's watermark trails the authority's latest change.
- "indexed or transformed time" appears in the list and then never gets used. That is the field that would actually catch the stale cache.
- "`conflict` | sources disagree under the authority rule". If an authority exists, the authority wins and nothing is in conflict. The table and the incident-report section seem to define conflict differently.

## Missing for me
- What this asks of my platform: expose effective time and a high-water mark or CDC offset on every derived copy, and put both in the contract. Right now the post assumes sources "can defend" times without saying who publishes them.
- Cost and load. "Read the authority" for every gating field means billing takes read traffic from every assistant request. Should that go to a read replica? And what is its lag?
- Schema evolution. `invalid` gets one row. What happens when billing adds a tier value the pipeline doesn't know?

## Top 3 edits (ranked)
1. Fix the freshness definition and the code. Compare the copy's watermark or indexed time with the authority's latest change, or bound replication lag, not `Now() - Effective`. Rewrite Guideline 1 and the matching test to match.
2. Add a short "what your data platform must expose" paragraph: effective time, watermark or version per source, and an owner for each one.
3. Make `conflict` mean one thing: disagreement among sources with no authority. Move the case where an authority beats a cache under "resolved".

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
