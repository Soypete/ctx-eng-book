# Data engineer review — Your Ontology Is Not a Prompt

**Would I finish it?** yes — accept/review/quarantine is a pattern I already run on ingest, so I read it as "the same thing, but the producer is a model," and it holds up.
**Would I share it?** yes — with the platform team being asked to "just load the LLM extractions into the graph."

## What lands
- "the model's output should be treated as a proposal" is a staging-table mindset, and it's the right one.
- Quarantine "with the reason kept for debugging" is a dead-letter queue with an error column. I recognize it, and I trust it.
- "a version, tied to the ontology version it came from" plus "record which contract version produced each fact" is lineage, done properly.
- "Decide never adds a relationship type" shows the author understands that schema evolution is a governed change, not a side effect.

## Where I got lost or rolled my eyes
- "Require the exact **source span**". A span string isn't provenance. I need a document ID, a document version or hash, character offsets, the model and prompt version, and an extraction timestamp. `strings.Contains(source, x.Span)` also passes when the span shows up twice in the document, and it fails after any whitespace normalization upstream.
- "Priya is no longer reporting to Sam" gets treated purely as an error to catch. To me it's a temporal fact: it should end-date an existing `reports_to` edge. The post says required qualifiers include time and then never shows valid_from/valid_to on an edge. Without them the graph can't answer "who did Priya report to in March?"
- "extraction contract" sits right next to the data contracts my team already owns. Is this the same thing or a different one? Say which.
- "how much of the review queue turns out to matter". Who owns the queue? What's the SLA? What happens to a candidate that sits in review for three weeks while the note's facts go stale?

## Missing for me
- A schema for the candidate and decision records: a table, columns included, that I could actually build.
- What happens on a contract version bump. Do I re-run extraction over the backlog? Do accepted facts from v1 get re-validated or grandfathered?
- Any cost number at all: tokens per document, review minutes per hundred candidates.

## Top 3 edits (ranked)
1. Expand "source span" into a real provenance record (doc ID and hash, offsets, model and contract version, timestamp), and fix or flag the `strings.Contains` weakness.
2. Show negation and time as edge validity (end-date the old `reports_to`) instead of only routing it to review.
3. Add a short paragraph on what happens to candidates and accepted facts when the contract version changes: backfill, revalidation, and who owns the review queue.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
