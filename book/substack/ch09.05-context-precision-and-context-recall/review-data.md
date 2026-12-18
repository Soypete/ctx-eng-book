# Data engineer review — Recall Needs a Denominator

**Would I finish it?** yes. "Measure at each boundary" is how I already test pipelines, and the refund example shows the gap in four sentences.
**Would I share it?** yes. With the data platform team that owns the search index and the people building our eval tables.

## What lands
- "If you have no judged set, you have no recall number. Not zero, not one. No number." This is the null-vs-zero rule I enforce in dbt models. It's the best line in the post.
- Measuring before and after the assembler. The assembler is a transform step, and nobody tests transforms with metrics computed upstream of them.
- "Report numerator and denominator, not just the ratio." Ratios can't be re-aggregated, but counts can. This should come before the dashboard advice.
- Splitting results by task class "so a regression in refund questions doesn't hide inside a global average." That's the Simpson's paradox warning, in plain words.

## Where I got lost or rolled my eyes
- "write down four things: the judgment unit, the cutoff, the corpus snapshot, and the task." Write them down where? That's a schema, and the post never shows one. A "corpus snapshot" means one thing to an index owner (index build ID, source table version, chunker version) and something else to a reviewer.
- "`judged` is the reviewers' set of relevant unit IDs." What makes a unit ID stable? If I re-chunk the policy docs or the source document gets edited, every judgment silently points at nothing, and recall drops for reasons that have nothing to do with retrieval. That's the schema evolution problem, and the post skips it.
- "a duplicate chunk from a second retriever counts as a 'relevant' hit." `Recall` dedupes but precision apparently doesn't. That rule is inconsistent, and the post presents the inconsistency as an insight. Choose one rule and give the reason.
- "Serve a stale index" shows up only as a failure to inject. Freshness is a boundary I'd be paged for, and the post doesn't say which metric should move when the index goes stale.

## Missing for me
- A table sketch: one row per (run, task, boundary, unit_id, judged_relevant, included), with snapshot and judgment-set versions as columns. With that, every metric in the post is a `GROUP BY`.
- How judged sets age. The refund policy changes, so the judgments expire. Who owns them, how are they versioned, and what's the cost of keeping them current?
- Lineage from the included unit back to the source row, so I can see why the exception got dropped.

## Top 3 edits (ranked)
1. Add a short section on stable evidence-unit IDs and versioned judgment sets, tied to the corpus snapshot. Without that, recall isn't comparable "release to release," which is the claim the post makes.
2. Show the four required fields as a concrete record or table schema, not as a sentence.
3. Settle the duplicate-counting rule so it's the same for precision and recall, and say why.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
