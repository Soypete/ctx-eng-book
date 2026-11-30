# AI engineer review — A Search Result Is Not a Source

**Would I finish it?** yes — the discovery-vs-evidence split and the typed exclusions are the parts of web RAG people actually skip, and the post is short enough to finish.
**Would I share it?** yes — with teammates wiring a search tool into an agent for the first time. I would not send it to anyone who already runs a grounded-citation pipeline, because the hard part is missing.

## What lands
- "Treat all four as routing metadata." Calling title/URL/snippet/rank routing metadata, not context, is the cleanest version of this rule I've read.
- Four failure modes, four typed reasons. "A pipeline that silently drops all four just looks like a short answer" is the real failure mode, and I've debugged it more than once.
- "Being able to navigate a graph of documents does not mean you can enumerate it completely" is good. Agents doing "list every X" through link traversal is a real, under-discussed bug.
- Being upfront that `Supports` is a phrase match. That earns trust.

## Where I got lost or rolled my eyes
- "`Supports` is a phrase match standing in for a real check that a passage actually entails the claim." That real check is the whole problem, and the post says nothing about it. NLI models, an LLM judge, quote-span verification? Each has its own failure modes (judges that agree with confident text, paraphrase, numbers). Without this, the pipeline's main gate is a placeholder.
- "Strip active content, present page text to the model as quoted data." Quoting does not stop injection. Models follow instructions inside delimiters all the time. The stronger advice comes later in the same sentence (limit tool capabilities, no side effects), so lead with that and say outright that delimiters only reduce the risk.
- "Then track the rates: … injections that changed behavior." How do I measure that in production? I need a planted-injection eval set, not just a list of metrics.
- Most of this is old IR and provenance practice (source grading, W3C PROV-style records). That's fine, but say which part is new for LLMs: the model treating retrieved text as instructions, and answers that attach citations to claims the cited page never makes.

## Missing for me
- A sketch of claim-level evaluation: how claims are split out of an answer, what the judge sees, and one example where the judge got it wrong.
- What the assembly manifest looks like: a few lines of JSON for the three candidates in the example.
- Where reranking fits. The 8-step list fetches "the pages you selected," but I would select them with a reranker, so how does reranker score relate to "rank is not truth"?
- Cost and latency: fetching every candidate on every query is expensive. When do you stop?

## Top 3 edits (ranked)
1. Add a paragraph on how to replace `Supports` (entailment model, LLM judge, or quote-span check) and one way each can fail.
2. Rewrite the injection advice so capability limits come first, and say plainly that quoting is mitigation, not prevention.
3. Show a short assembly-manifest example (evidence plus typed exclusions) so the payoff of the diagram is concrete.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
