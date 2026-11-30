# Data engineer review — Route the Assertion, Not the Document

**Would I finish it?** yes. "Parse the XML, don't prompt for it," per-field contracts, and provenance on every row are how I already think about ingestion, so it kept me reading.
**Would I share it?** yes, with the analytics-engineering channel and whoever owns our document-ingestion jobs. It gives "just send it to the LLM" a clear counterargument.

## What lands
- An assertion contract per type (span, allowed labels, abstention, consequence) is a data contract, and I can enforce one like a dbt test.
- "The reason is stored on the assertion along with the extractor version and the version of the routing policy." That is lineage at row grain, which is what I'd need to answer an audit question.
- Named validation failures ("wrong label" vs "made-up evidence") instead of one `invalid` flag. I could build a dashboard from those.
- "Two extractors reading the same mangled PDF text can agree on the same wrong answer." Upstream-parse correlation is the failure mode I'd actually hit.

## Where I got lost or rolled my eyes
- "written to the store your system later reads context from." Which store? Is it a table, a vector index, or a graph? What is the grain and the key? "Promoted" sounds like a state transition, but I don't see a schema, a staging table, or a quarantine table for rejected rows.
- "a supplier changes their date format and your regex fails the same way on every invoice." That's true, but it's a schema-evolution problem, and the post never says how I'd *detect* it: no drift metric, no alert, no rising abstention rate.
- `ModelMeets` / `LLMMeets` are booleans "set by evaluation." Who sets them, how often, and what happens to assertions already promoted when re-evaluation flips one to false? That's a backfill question, and the post skips it.
- The metrics list ("coverage, precision and recall, abstention rate, review rate, latency, and cost per accepted assertion") reads like a checklist. Where is it computed, and against which labeled set?

## Missing for me
- A sample promoted-assertion row: columns for value, span offsets, document id/hash, route, reason, extractor_version, policy_version, validation results, promoted_at. Showing a row would make the provenance argument concrete.
- One sentence on re-extraction: when the policy version bumps, do I reprocess history or only new documents?
- Where the human-review queue lives and how its decisions flow back as labels.

## Top 3 edits (ranked)
1. Add a short schema or example record for a promoted assertion (and a rejected one) so "promoted," "provenance," and "policy version" have a concrete shape.
2. Add two sentences on what changes when a contract or `AutoCeiling` changes: re-evaluation cadence and whether promoted rows get re-validated or backfilled.
3. Tie format drift to a measurable signal (for example, a per-type abstention or validation-failure rate alerting by source) so the rules-drift warning becomes something I can monitor.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
