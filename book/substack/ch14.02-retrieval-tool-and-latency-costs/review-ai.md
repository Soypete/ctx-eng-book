# AI engineer review — Correct, Late, and Still Wrong

**Would I finish it?** yes. The required/optional/deferrable split and the `Assemble` switch are concrete enough to steal, and the post is short.
**Would I share it?** yes, with the platform people on my team who still budget latency as a sum of averages. I would not send it to the retrieval specialists, because it skips their hard parts.

## What lands
- "A correct result delivered after its deadline is not reliable." That is the right frame, and the opening scene earns it.
- The p50/p99 numbers check out (97 x 400 ms + 3 x 4 s gives a 508 ms mean). It is also worth saying that p95 is still 400 ms in that sample, so even p95 misses those three customers. That makes the case for p99 stronger.
- Omission as provenance ("I didn't check the help center") is the best idea here, and I rarely see it in RAG write-ups.
- Authorization inside the retrieval boundary, with the policy version in the cache key, is correct and often skipped.

## Where I got lost or rolled my eyes
- "A tool the model chooses after reading the order record cannot start until that record arrives." In an agent loop the critical path is not fixed. The model decides it at run time, and each tool turn adds another time-to-first-token. The post treats the DAG as known ahead of time. With tool calling, it usually isn't.
- "Authorization belongs before candidates... are generated or ranked." Right, but pre-filtering in an ANN index has a known cost: filtered HNSW search can lose recall or fall back to brute force when the allowed set is small. That tradeoff is the actual latency question here, and the post doesn't mention it.
- "Smaller chunks do not always improve precision." True, but it's stated with no evidence, and "tune against judged tasks" doesn't say how many tasks, how they are judged, or what makes a difference significant. That is the hand-waving about evals I look for.
- "ten reads... cost 10.5 invented units. One refund... costs 25." I can't check either number without the inputs. Show the arithmetic or drop the figures.

## Missing for me
- Hedged or speculative requests, and streaming a partial answer before slow tools return. These are the standard tail-latency tools, and leaving them out makes the fix list look thin.
- What the model actually sees when an optional source is omitted. Is the omission in the prompt? Does an eval check that the answer admits it?
- One line on reranker cost scaling with candidate count, since the reranker is usually what sets the critical path.

## Top 3 edits (ranked)
1. Address model-chosen tool sequences: the critical path changes at run time in an agent loop, so budget per turn, and each turn adds time to first token.
2. Add the pre-filter recall/latency tradeoff to the authorization section, so the rule doesn't read as free.
3. Show the inputs to the 10.5 vs 25 tool-cost comparison, and say what "judged tasks" means (size, judging method, pass criteria).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
