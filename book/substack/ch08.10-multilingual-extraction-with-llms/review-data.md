# Data engineer review — Your Accuracy Score Speaks One Language

**Would I finish it?** yes — the "$1.200" opening is a locale bug I have personally shipped, and "too few cases takes the same fallback path as failed" is a rule I can enforce in a pipeline.
**Would I share it?** yes — with the analytics engineers who own our extraction tables and the person who keeps quoting one accuracy number in the quarterly review.

## What lands
- "Store the source-language text and the character offsets of the passage beside the normalized identifier, not instead of it." That is provenance, stated the way I'd write it in a data contract.
- Language-neutral IDs with labels attached (`ex:locatedIn`) map cleanly onto a dimension table with a labels child table.
- The release gate is a plain group-by with a min-count check. I could write it in dbt as a test, and that is a compliment.
- Recording detector version, route, model and schema versions with each fact is the right lineage list.

## Where I got lost or rolled my eyes
- "push those corrections through to every index that copied the fact." This is the hardest part of the post and it gets one clause. How? Do you have a fact ID and lineage to each downstream copy, or are you re-running a backfill? From my side, that sentence is a whole project.
- "please refund the $1.200 que me cobraron dos veces" is never fixed. The post diagnoses it and then moves on to per-slice scoring. Is the fix locale-aware parsing before promotion, carrying a locale column, or sending every ambiguous separator to review? Readers will remember the opening and wonder what happened to it.
- "A slice is one of those combinations you care about." Language × script × field × doc type × consequence grows fast. Who decides which slices exist, and what happens to the cases that fall into a slice nobody defined?

## Missing for me
- A sketch of the promoted-fact row: `fact_id, concept_id, value_normalized, source_text, offsets, source_langs[], detector_version, route, model_version, schema_version, slice_key, review_status`. Five lines of DDL would tell me exactly what this asks of my platform.
- How the review set is sampled. Stratified by slice? Refreshed how often? Who pays for the human labels? That's where the cost is.
- What a fallback looks like as data: a queue table, a status column, a quarantine schema?

## Top 3 edits (ranked)
1. Add a short schema for a promoted fact (columns above) so "keep the evidence" and "record versions" turn into something a data team can build.
2. Close the loop on "$1.200": one or two sentences on where locale normalization belongs and which slice would have caught it.
3. Make the correction step concrete: say that corrections need a stable fact ID plus lineage to downstream indexes, or admit it means a backfill.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
