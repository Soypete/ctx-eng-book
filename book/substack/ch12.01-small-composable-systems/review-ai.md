# AI engineer review — A Diagram Is Not a Contract

**Would I finish it?** yes — the empty-list-on-timeout opening is a failure I have shipped, and the contract-test output shows it caught in code.
**Would I share it?** yes — with the team lead who wants to "just swap in" a new embedding model or vector DB behind our retriever interface.

## What lands
- "An empty list means something else downstream: 'I searched and found nothing.'" Best line in the post. Most RAG failure writeups blame the model. This one blames the seam.
- The three-retriever test output is concrete. `payroll-q3: source "hr" outside request scope` shows a scope leak that every type check misses.
- The honest limits paragraph ("its 'embeddings' are word counts") makes me trust the rest.

## Where I got lost or rolled my eyes
- "Composition moves complexity into contracts." This is design by contract plus consumer-driven contract testing (Pact and similar), relabeled. That's fine, but say so. Otherwise I assume the author doesn't know the prior art.
- "normalizes scores" to [0,1]. Clamping or min-max scaling does not make a cosine score mean the same thing as a BM25 score. A threshold tuned on the old retriever still won't transfer. The contract should say what a score *means* (calibrated? rank-only?), not just its range. Right now the fix reads as cosmetic.
- "reports an incomplete search as an error." Always? In hybrid retrieval, one leg timing out while the other returns is normal. Failing the whole request is often worse than passing partial results with a `complete=false` flag the prompt can surface. The draft frames it as binary.
- "version skew (components quietly running incompatible versions of a shared format)" is defined twice, word for word.

## Missing for me
- What the contract test does *not* catch: a recall or relevance regression. `vector-contract  replaceable` passes on invariants while possibly retrieving worse documents. Say that the contract suite is necessary but not sufficient, and name the eval that covers the gap (labeled query set, recall@k, downstream task accuracy).
- "compare downstream task results" in shadow mode needs one sentence on how: which metric, and who judges it.
- Where rerankers and fusion (RRF) sit in the diagram. Those are the seams I actually swap most often.

## Top 3 edits (ranked)
1. Add a short "what this test won't catch" note: invariants pass, relevance can still regress. Pair the contract suite with a retrieval eval.
2. Replace "normalizes scores" with a contract on score semantics (calibrated vs rank-only), and acknowledge that thresholds don't transfer between scorers.
3. Treat partial results as a third outcome next to success and error (an explicit completeness flag). Then fail-closed is a policy choice, not a rule. Cut the duplicate version-skew definition.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
