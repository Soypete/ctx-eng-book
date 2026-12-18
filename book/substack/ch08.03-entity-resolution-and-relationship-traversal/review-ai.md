# AI engineer review — The Right Edge to the Wrong Customer

**Would I finish it?** yes. The roommate opening names a real failure in graph RAG that I've seen, and the per-edge check in the code is the right level of detail.
**Would I share it?** yes. I'd send it to the team building our agent's account-lookup tool, more for the traversal half than the resolution half.

## What lands
- "The edge was correct. The endpoint was wrong." That's the failure mode, said in two lines. Most GraphRAG writing assumes the start node is right.
- "Authorization has to happen *during* expansion... leaked through counts, or triggered remote fetches." This is correct and people rarely say it. Post-filtering is what most retrieval stacks actually do.
- Treating "unresolved" as a valid outcome, and returning exclusions with reasons. That makes empty answers debuggable, which a reranker never gives you.
- The fault-injection list in the eval section (split identity, hub, cross-tenant neighbor) is a test set I could build this week.

## Where I got lost or rolled my eyes
- "Entity resolution... sounds like data cleanup. It isn't." It mostly is, though: record linkage goes back to Fellegi-Sunter, and "link, don't merge" is how MDM already works. Say that once and claim what's new, which is that a false merge now turns into model context and authority. Readers who know the history will think you're relabeling an old idea.
- "find the nodes the question is about, then pull a small neighborhood". This is where agents actually break, and the post skips it. If the model picks the start entity from the question text ("my order from Sam"), the authenticated-start rule doesn't apply. Who builds the `Plan`: the application, or the model through tool-call arguments? If it's the model, `Allowed` and `MaxNodes` can be prompt-injected.
- "Measure false merges and missed matches... path recall, irrelevant paths". That's a list of nine metrics with no ground truth. Where do the labels for path recall come from? A labeled pair set, or an LLM judge? I'd take one metric with a method over nine named ones.
- The code checks `Tenant`, not per-user permission, but the prose promises "authorization checks for nodes, edges, and any source data." Say plainly that the tenant check stands in for an authorization call.

## Missing for me
- One sentence on LLM-as-matcher. Teams are already asking a model "are these two records the same person?" Which tier does that output go in? I'd guess "rank candidates", but say so.
- Where LLM-extracted edges (the `similar_to` example, GraphRAG-style triples) fit in source authority. Your provenance rule should cover edges a model invented.
- A short example of an exclusions log line as the model or operator sees it.

## Top 3 edits (ranked)
1. Add a short paragraph on who constructs the traversal plan and what happens when the model chooses the start entity or relationship types through tool arguments. That's the agent-specific failure the title promises.
2. Acknowledge record linkage/MDM in one sentence, then state the new part: identity errors become authoritative model context.
3. Replace the metric list with one metric and how it's labeled (for example, false-merge rate on a seeded look-alike set), and note that the example's tenant check stands in for real authorization.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
