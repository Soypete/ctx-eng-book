# AI engineer review — Make Your Knowledge Graph Earn Its Keep

**Would I finish it?** yes. The stale-graph opening is a failure mode I have actually shipped, and the post gets to a testable adoption rule quickly.
**Would I share it?** yes. With the teammate who keeps proposing GraphRAG for our internal docs agent.

## What lands
- "A stale graph can be more persuasive than an unavailable one." This is the real point, and most graph-RAG pitches skip it.
- "compare against good retrieval (embeddings plus keyword search plus a reranker), not a strawman." Good. Most graph-vs-vector benchmarks fail exactly here.
- The Allemang & Sequeda citation is scoped honestly ("not a reasoner in every graph"). I trust the author more because of it.
- Deleting a source record and rebuilding as an eval step is something I can steal for tomorrow.

## Where I got lost or rolled my eyes
- `if pilot.Recall-baseline.Recall < minGain`. The gate looks only at recall. A pilot that finds every dependency and also returns a pile of false paths still passes the first check. The post's own stale-graph case is high recall with dropped precision, so the rule as written would let the opening scenario through until the rebuild check. The rebuild check also compares against `pilot.Precision`, not the baseline's precision.
- "Measure path precision and recall." Against which ground truth? How many labeled questions? A tiny gold set makes `minGain` noise. A sentence on eval set size and how you label paths would fix this.
- "A knowledge graph earns its cost only when..." This is sound data-architecture advice, but it is not new. That's fine. Just don't present it as a fresh take.

## Missing for me
- **LLM-built graphs.** Today the AI reader's default isn't a hand-modeled graph. It's GraphRAG-style extraction, where a model writes the edges. That brings in hallucinated edges, which is a different failure from a stale one. One paragraph naming it would make the post current.
- **What happens at the context window.** Who decides traversal depth when an agent calls a graph tool? How do paths get serialized into the prompt? Unbounded traversal flooding the context is a failure mode I'd expect here, and it isn't covered.
- A concrete failure-cost number, even an invented one, for "compare that bill with the failure cost."

## Top 3 edits (ranked)
1. Fix `Decide` so it also gates on precision against the baseline (or on F1 / a precision floor), and say why. Right now the code contradicts the opening.
2. Add a short paragraph on LLM-extracted graphs (GraphRAG and similar) and hallucinated edges as a separate risk from staleness.
3. Say how big the competency-question eval set is, and how path answers get labeled, so "set the adoption margin" means something.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
