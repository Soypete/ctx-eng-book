# AI engineer review — Don't Search for What You Can Look Up

**Would I finish it?** yes. The Acme opener and the `ERR-4012` tokenizer result are concrete enough to keep me reading, even though the main thesis is familiar.
**Would I share it?** yes, with teammates building their first support or RAG bot who put everything into one vector index. Senior folks will read it as a well-made refresher.

## What lands
- "A high rank tells you a passage resembles the query. It does not tell you the passage is authoritative." This is the right frame, and "candidate generators" is a useful label.
- The `ERR-4012` example. The analyzer splits it, and a chat log beats the runbook. I've shipped this bug. It's the best part of the post.
- "Take scope from the session, not the model" is correct and easy to say in a design review.
- "Not found is an answer, not a cue to fall back to search." Good, and rarely written down.

## Where I got lost or rolled my eyes
- "Classify what a question needs before you pick how to retrieve it." The whole post rests on this step, and it never says who does the classifying or how. Is it rules, a small classifier, or the LLM choosing a tool? In an agent, the router is the model picking `get_entitlement` or `search_notes`, so the "model only proposes search terms" rule pulls against how tool calling actually works. Misrouting is the failure mode I'd expect, and the post doesn't mention it.
- "Its tests pin down four claims." These are unit tests on invented data. They show the toy example behaves as described, not that the approach holds up in production. The wording suggests more evidence than there is.
- "Scores ... can't be compared or added without a fusion step." Name one, such as reciprocal rank fusion, or this reads as hand-waving.
- The evaluation section lists query types but gives no metric. Recall@k per route? Routing accuracy? Without one, the "Evaluation" question in the five-question list has nothing to point to.

## Missing for me
- Entity resolution for the lookup key. "What plan is Acme on?" has to become `account_id = $2` somehow. If "Acme" matches two accounts, or none, the lookup's "not found" hides a resolution failure, not a real absence. That's the failure I haven't seen covered.
- A short routing sketch: a tool schema or decision table that shows lookup vs. search as separate tools with scope injected server-side.
- What happens to the March note. It's stale for "current tier" but useful for "is Acme planning to upgrade?" Showing both uses would make the routing point sharper.

## Top 3 edits (ranked)
1. Add a section on how routing actually happens and how you evaluate it. Cover the router as a tool choice or classifier, the misroute failure, and routing accuracy as a metric.
2. Cover resolving a natural-language entity to a key before the lookup, and how ambiguous or failed resolution differs from "not found."
3. Name a fusion method (RRF) and one retrieval metric, and describe the companion tests as a demonstration, not evidence.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
