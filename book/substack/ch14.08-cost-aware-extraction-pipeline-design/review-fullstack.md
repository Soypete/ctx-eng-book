# Full-stack engineer review — Cheap Extraction, Expensive Pipeline

**Would I finish it?** yes. The opening story matches a bill I've watched move to another team, and the post keeps getting more concrete.
**Would I share it?** yes. With the backend lead who owns our ingestion worker, and with whoever approves the LLM budget.

## What lands
- "the unit you price is the accepted assertion ... not the processed document." This changes what I'd put on the dashboard, which is exactly what I want from a post.
- The cache-key section is the most useful part for me. "It's wrong in a way that looks like data" is a bug I've shipped. Guideline 3 even names the test to write.
- The backpressure paragraph. "you're just producing a backlog faster" is how I already think about queues.
- The Go loop is short and reads well: filter on constraints first, then sort by cost. I could port that to TypeScript in ten minutes.

## Where I got lost or rolled my eyes
- "Keep a stage ledger ... For every document version, record work and outcomes at every stage." Where does this ledger live? A Postgres table, logs, traces? I don't know what a row looks like, so I can't tell how much work Monday is.
- "Add up the cost of every ledger stage, including human review, investigating false positives..." How do I turn a reviewer's time or a weekend rebuild into a number per assertion? This is the hard part, and the post skips it.
- `d.Frontier = frontier(runs, cs)`: the frontier is defined in prose, but I never see what the human actually gets. Is it a table of configs? An example with two or three rows would make it real.
- "Remove the reranking pass that reorders retrieved results." Reranking is a retrieval step, but this post is about extraction. I couldn't tell whether ablations cover the serve stage too.
- The last section ("I'd start small...") stays abstract next to everything before it.

## Missing for me
- A sample ledger schema or one example row (document_version, stage, cost_usd, reviewer_seconds, outcome, reason). That's my Monday task.
- A worked number: config A costs $0.002/doc to extract but $0.40 per accepted assertion, config B costs $0.01/doc but $0.12. One line of arithmetic would sell the whole argument.
- A cache-key snippet, e.g. `hash(sourceVersion, extractorVersion, schemaVersion, policyVersion)`.

## Top 3 edits (ranked)
1. Show one concrete ledger row or table schema, and say where it lives (a table keyed by document version is fine).
2. Add a small worked example with numbers comparing cost per document to cost per accepted assertion for two configurations, including a frontier output.
3. Explain briefly how to put a cost on human review and rebuilds (for example, reviewer minutes times a loaded rate, and rebuild compute amortized over the assertions it touched).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
