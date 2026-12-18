# Data engineer review — Trace the Pipeline, Not the Model's Mind

**Would I finish it?** yes — the refund policy dying at assembly is a failure I recognize from dropped rows, and walking the boundaries in order is how I debug a DAG.
**Would I share it?** yes — with the platform team that owns our trace backend and the analytics engineers who keep asking us to "just log the prompts."

## What lands
- Separating candidates from admitted context. That's the difference between source rows and rows that survived the filter, and most LLM logging I've seen squashes the two together.
- `refund-policy@v7#303874d7`, where ID, version, and hash together make a real lineage key. The v6-vs-v7 test is the stale-snapshot check I'd want.
- "Don't put the database in the trace." Yes. A second, weakly governed copy of production is exactly what my governance team would flag.
- "No trace found is not it didn't happen." This is the same point as "null partition isn't zero rows."

## Where I got lost or rolled my eyes
- "Keep them in durable systems of record and link them from telemetry." This is the sentence that lands on my platform, and it gets one line. Link by what? Trace ID stored in a warehouse table? A run ID on both sides? And traces usually get a 7–30 day retention while records last years, so a link from telemetry might point at nothing.
- "The refund policy changed a week ago." Then the post assumes retrieval had v7. In my world the more likely failure is that the index was still serving v6 a week later. Freshness (when was the source updated, and when did the index catch up) never shows up as a span attribute.
- "a short content hash": a hash of what? The raw source or the transformed chunk? If transformation changes the bytes, the hash at retrieval won't match the one at assembly, and `Diagnose` will blame the wrong boundary.
- "(an ID, a version, and a short content hash), A `Sampled` flag": comma splice with a capital A. Reads like a dropped period.

## Missing for me
- A small table of the attributes each span carries (name, type, example). That's the data contract for the telemetry, and I'd hand it to whoever builds the dashboards. The post says semantic conventions are versioned but never shows its own schema.
- Cost of recording every excluded candidate per request: cardinality, storage, and what tail sampling's buffering costs at volume.
- One line on who mints the source version: the catalog, the ingest job, or the app?

## Top 3 edits (ranked)
1. Expand "link them from telemetry" into a short paragraph: the shared join key (run ID / trace ID), where the domain record lives, and what happens when trace retention expires before record retention.
2. Add freshness to the retrieval span (source updated_at, index ingested_at), and say in one sentence that a stale index is a retrieval failure the version check catches.
3. Say what the hash covers, and show the per-span attribute schema as a small table. Also fix the comma splice before `Sampled`.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
