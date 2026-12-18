# AI engineer review — An Empty Result Is Not a Failed Query

**Would I finish it?** yes — typed absence is a useful interface boundary with a crisp motivating failure.
**Would I share it?** yes — with teams building context assemblers and tool result envelopes.

## What lands
- “A generated summary is a transformation of source material, not a fresh independent authority.” This is an important safeguard against authority inflation through summarization.
- The explicit distinction between effective time and retrieval time makes the source inventory more than a connector checklist.

## Where I got lost or rolled my eyes
- “It treats a successful empty order lookup as evidence of no matching orders within the query's scope”: this additionally requires a complete, valid lookup for that scope. A bounded or partial query can succeed while yielding no visible rows; the envelope has no completeness or truncation field. Pagination tests are mentioned later, but the claim needs its precondition here.
- “The model can only work with the distinctions the application preserves.” Preserving distinctions is necessary, but the draft never shows whether the model respects them when optional evidence is unavailable or retrieved text contains conflicting instructions.

## Missing for me
- One actual assembled context object and expected answer for `orders=ok`, `history=timeout`.
- A distinction between transport success, valid response, and complete results, with a policy for partial data.
- An explicit instruction/evidence boundary for untrusted source text; permitted role in a table does not itself enforce it.

## Top 3 edits (ranked)
1. Qualify the empty-result inference with completeness and validation requirements; show how partial or truncated results are represented.
2. Add one model-facing result envelope and an assertion that an unavailable optional source cannot support a negative factual claim.
3. Explain how source authority is represented in context and test conflicting instructions inside retrieved evidence.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
