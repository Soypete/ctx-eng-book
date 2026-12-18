# Data engineer review — A Green Span Is Not a Receipt

**Would I finish it?** yes. The five-way split of "why wasn't the doc in the prompt" is the first LLM observability argument I've read that sounds like a data quality checklist.
**Would I share it?** yes, with the platform team that owns our catalog and lineage tooling, because it shows what the LLM team will ask us for next.

## What lands
- "keep **candidate generation** ... separate from **admission**". That is a filter-stage audit log, and it's the right framing. I'd want the same thing for any downstream consumer that drops rows.
- "A lineage store that duplicates production data is a second database with worse access controls." Correct, and it's the argument I lose most often. Glad it's in writing.
- The digest caveat ("a hash of a short, guessable value like an account number is not a secret") is precise and governance people will notice it.
- Keying by operation rather than process is the outbox and exactly-once lesson, applied correctly.

## Where I got lost or rolled my eyes
- "**Lineage** says which versioned inputs became which outputs". To me, lineage means OpenLineage, dataset-to-job graphs, and column lineage in the catalog. The post never says whether this is the same thing or a per-request variant that lives beside it. I'd guess the second. Say so, or I'll assume someone wants to push every prompt into Marquez.
- "it came back, but the copy was older than your freshness limit". Older by which clock? Source `updated_at`, ingestion time, or index build time? Those can be days apart, and picking the wrong one is how a stale doc passes the check.
- "Store references to the source records". A reference to a mutable row doesn't help replay. It has to pin a version: a snapshot ID, a table version (Iceberg or Delta time travel), or a document revision. And when retention or a deletion request removes the source, the reference dangles. What does replay do then?
- "record an outcome for every candidate, not only the winners". The cost is never mentioned. Eight-plus candidates per call, every call, add up to real volume. How long is it kept, and is it sampled?

## Missing for me
- An example manifest row or table schema: columns, keys, and how it joins to source versions. I'd model that table before writing any code.
- One sentence on who owns the freshness SLA: the retrieval team or the data producer.
- How counterfactual replay gets point-in-time inputs when the sources have changed since the call.

## Top 3 edits (ranked)
1. Require version-pinned references in the manifest section (snapshot or revision ID, not just a record ID), and say what happens when a source is deleted under retention rules.
2. Add one paragraph placing request-level lineage next to dataset lineage (OpenLineage and the catalog): what's shared and what isn't.
3. Name the timestamp behind "stale", and add a line on the storage and retention cost of logging every candidate.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
