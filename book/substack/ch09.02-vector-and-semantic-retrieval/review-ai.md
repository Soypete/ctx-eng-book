# AI engineer review — The Nearest Chunk Is Not the Answer

**Would I finish it?** yes. It's short, the code is real, and "candidates, not answers" is the right frame, even if I've heard it before.
**Would I share it?** yes. I'd send it to teammates shipping their first RAG feature. I wouldn't send it to the people I build retrieval with, because it stops before the hard parts.

## What lands
- "Semantic search generates candidates. It does not decide authority, scope, or freshness." Correct and quotable.
- Hydration as a named step is good. Most RAG stacks skip it, and the withdrawn-FAQ example shows why it matters.
- "Treat the embedding model, preprocessing, chunking rules, distance function, index settings, and corpus snapshot as one versioned retrieval system." This is the most useful sentence in the post.
- The model-mismatch error in the code. Mixed embedding versions are a silent failure I have actually seen.

## Where I got lost or rolled my eyes
- "Apply them as filters before or during the search." With ANN (HNSW especially), filtering is where things break. A restrictive tenant filter makes post-filtering return fewer than k results, and naive pre-filtering can break graph traversal and wreck recall. The post presents this as solved when it's the main failure mode.
- "All three score higher than the correct answer." The vectors are hand-written, so that result was set up. Say so in this paragraph, not only in the example intro, or a skeptic will think the demo is rigged.
- "Hydration against the canonical store drops it." Then you have k−1 candidates. How much do you over-fetch? What does a source lookup per candidate add to p95? The post doesn't say.
- "a very high similarity score" in the opening. Cosine scores aren't calibrated across queries or models. If the post leans on scores, it should say not to threshold on raw cosine.
- "whether the final answer is supported by what was retrieved" is a whole eval problem (groundedness judges, their own error rates) in one clause.

## Missing for me
- One line on rerankers. The candidate framing is retrieve-then-rerank, and readers will ask where the cross-encoder goes. If that's the next post, say so.
- Over-fetch guidance: fetch N > k, filter and hydrate, then cut to k.
- A small table of the judged-workload metrics with one example number each, so "measure candidate recall" becomes something I can run.
- One honest sentence on what's new here. Metadata filtering and candidate generation are standard IR. The contribution is hydration and system versioning, so say that.

## Top 3 edits (ranked)
1. Add a paragraph on filtered ANN: post-filter shortfall, pre-filter recall loss, and per-tenant indexes or partitioning as the usual fixes.
2. Add over-fetch and the latency cost to the hydration section.
3. Move the "hand-written vectors, set up to show this" caveat into the results paragraph, and add a one-line pointer to reranking.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
