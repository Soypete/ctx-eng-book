# AI engineer review — Similar Is Not Connected

**Would I finish it?** yes — the "a path is a candidate too" section and the RRF-rewards-agreement demo are the parts most GraphRAG posts skip.
**Would I share it?** yes — with the team that wants to bolt a graph onto our RAG stack "for explainability."

## What lands
- "Dense search finds what is similar. Traversal finds what is connected." Clean, correct, and not hype.
- Treating a path as a candidate with its own failure modes (entity resolution, wrong edge type, `mentions` read as `depends_on`) is the right skepticism.
- "If two retrievers read the same stale source, fusion will happily agree with itself." A failure mode I have shipped and did not have a name for.
- The ablation against "lexical plus dense plus a reranker", plus "a lift someone else reported bundles their corpus, their queries, and their edges." That is the honest eval stance.
- The miss taxonomy at the end is directly usable in a postmortem.

## Where I got lost or rolled my eyes
- "Then ask what shape its evidence takes." Who asks? An LLM router, a classifier, rules? The whole thesis rests on this step, and its failure mode (a relationship question misrouted to dense only, so the graph never runs) is missing from the miss taxonomy, which covers only misses inside the graph route.
- "Fuse all three lists for this relationship question and the postmortem ranks first." That is your own invented toy data, so it reads as built to make the point. Say it shows the mechanism and proves nothing about magnitude.
- "...a restricted service never appears, along with anything reachable only through it." Is that the policy you want? If I'm allowed to see `checkout` but not the intermediate `payment-api`, pruning hides a real dependent I'm cleared for. That is a correctness trade-off presented as a safety win. Name it.
- "gaps in the ranks, counts, and positions tell a curious user that something was there." Only if you expose ranks or counts. I want the concrete leak, for example a reranker or LLM seeing the restricted candidate before the filter runs.

## Missing for me
- How entity resolution is actually done: exact ID match, an alias table, embedding plus threshold, or an LLM? What happens when it's ambiguous: ask the user, or fan out?
- How a path is put into the context: the serialization format, its token cost, and whether the model sees the provenance.
- Where this sits next to GraphRAG/community-summary approaches. Readers will ask whether this is new; one sentence saying "this is typed traversal, not LLM-summarized graphs" heads that off.
- Provenance for LLM-extracted edges: do you filter by extraction confidence at traversal time?

## Top 3 edits (ranked)
1. Say how evidence-shape routing is implemented, and add "misrouted question" as the first entry in the miss taxonomy.
2. Name the pruning trade-off: dropping everything reachable only through a restricted node can hide authorized results. Say when that's the right call.
3. Frame the RRF demo as an illustration on constructed data, and add a sentence on how path candidates get serialized into context.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
