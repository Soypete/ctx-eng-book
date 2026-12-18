# AI engineer review — Candidate Recall Went Up. The Answers Didn't.

**Would I finish it?** yes. The "two bugs traded places" opening is a failure I have shipped, and the first-failing-stage switch is something I can steal today.
**Would I share it?** yes, with the eval channel on my team, mainly for the candidate vs. admission recall split and the postcondition section.

## What lands
- Splitting candidate recall from admission recall. Most RAG dashboards I've seen report recall@k from the retriever and never measure what actually reached the prompt.
- "Blocked" and "unjudged" as reported categories instead of being folded into "irrelevant." That's the TREC pooling problem, put in practical terms.
- "A provider saying '200 OK' is not proof the order is refunded." The fake that acknowledges and changes nothing is the best example in the post.
- Stopping the switch at the first stage that broke is easy to read and easy to copy.

## Where I got lost or rolled my eyes
- "That one run ends the 'maybe we need a bigger model' conversation." The model is "a deterministic stand-in that answers correctly only when the required evidence was admitted," so the oracle pass is true by construction. It shows the harness works, not that the model reads fine. Say that, or claim less.
- "The blog post scored higher than the current policy." Scored by what? Lexical and vector scores aren't on the same scale. If you merge them by raw score, that's a fusion bug, and the usual fix is a reranker or RRF, which the post never mentions. Readers will ask why it isn't just "add a cross-encoder."
- The pairwise/adaptive sampler paragraph feels dropped in. It has no example and no link back to the refund case.
- "Two passages of room" is fine for a toy, but real admission limits are token budgets. Where a passage lands in the prompt (lost-in-the-middle) is a second admission failure the post leaves out.

## Missing for me
- One sentence admitting that this split is recall@k vs. recall-in-context under new names, then explaining why the new names matter. Skeptical readers will think it anyway.
- Where a reranker sits in the diagram: before or after the authorization filter, and is it scored separately?
- How to read back a postcondition when the only read path is the same provider that just lied to you.
- Multi-step tool calls: does "first failure" still work when step 3 fails because step 1 had bad arguments?

## Top 3 edits (ranked)
1. Name the fusion/reranker question outright. Say how the blog post outranked the policy (mixed score scales vs. a real ranking error) and whether a reranker fixes it or only moves the failure again.
2. Qualify the oracle claim. With a deterministic stand-in, the oracle run tests the harness. With a real model, the oracle run is what tells you whether a bigger model would help.
3. Add one line placing this next to recall@k and TREC pooling so it doesn't read as old ideas under new labels. Then cut or shorten the pairwise/adaptive paragraph.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
