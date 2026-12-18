# Data engineer review — An Extracted Fact Is Only a Proposal

**Would I finish it?** yes — "derived state needs a schema, a link back to where it came from, a version, and a lifecycle" is my job description, so I read to see if the post backs it up.
**Would I share it?** yes — with the platform team that owns our ingestion jobs and the analytics engineers who keep asking for "just the entities" out of the doc store.

## What lands
- Calling extraction output **derived state** with a lifecycle. That framing lets me treat it like any other derived table: contracts, lineage, backfills.
- The proposal record. `extractor_version`, `source_span`, and `validation_status` as columns are the right instinct.
- "A missing edge is an ingestion defect, and its fix belongs in the extraction pipeline." Right owner, right layer.
- "Compare extractor versions over the same retained sources before you swap one in." That's a shadow run, and I'd do the same for a dbt model change.

## Where I got lost or rolled my eyes
- `"source_document": "doc-481", "source_span": [120, 178]`: offsets into which version of doc-481? When the memo is edited or re-OCR'd, every span shifts and the validator would reject good records as "generated." I want a content hash or document version next to the span.
- "Rebuild derived records and indexes from retained documents when the extractor changes." Rebuild everything? This is the expensive part (model calls times corpus size), and the post skips idempotency, incremental reprocessing, and what happens to records a human already promoted by hand.
- "The richer record ... stays Dana's statement." So the *correct* record also ends up in quarantine? Then quarantine is doing two jobs: holding errors and holding valid claims. Those need different tables and different consumers.
- Quarantine with no owner. Who drains it, on what SLA, and what does the model see while records sit there?

## Missing for me
- A state diagram for `validation_status` (proposed → promoted / quarantined / rejected / superseded), including what happens when the source is deleted or retracted. Retraction matters more to me than promotion.
- One sentence on the stores: is "promoted" a table, a graph, a vector index, or all three, and which one is the source of truth?
- Where access policy lands. A promoted record built from a restricted doc has to inherit that doc's ACL.

## Top 3 edits (ranked)
1. Add a document version or content hash to the provenance record and the span check, and say why: spans are only stable against an immutable source.
2. Split "quarantine" into *rejected/needs review* and *kept as an attributed claim*, so the post's best record doesn't look like a failure.
3. Add two sentences on reprocessing cost and supersession when `extractor_version` changes: re-extract incrementally, mark old records superseded, never silently overwrite.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
