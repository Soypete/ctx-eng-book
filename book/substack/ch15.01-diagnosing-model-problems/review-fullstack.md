# Full-stack engineer review — Prove It's the Model Before You Fine-Tune

**Would I finish it?** yes — the $250/$500 refund bug is a ticket I have seen, and the intervention table is something I can actually run.
**Would I share it?** yes — with the PM and the teammate who keep asking for "just use a bigger model."

## What lands
- The opening. "Someone else notices that a bigger model gets it right. Ship it?" is exactly how this goes in our standup.
- The intervention table. Each row is an experiment I can do in an afternoon, and the right column tells me which layer of my service to open.
- "A wrong label makes every model look broken." It is the same lesson as a flaky test, and I'd forgotten it applies here.
- "Do not train a model to enforce authorization, spending limits..." Good. That belongs in middleware, and it's nice to see it said outright.

## Where I got lost or rolled my eyes
- "changing the model is the residual decision." I had to read this twice. Just say "changing the model is the last thing you try."
- The Lexicon / Semantics / Pragmatics bullets. "where does a model's proposal end and an allowed effect begin?" is too abstract for me. Rows two and three of the table explain it better than the labels do.
- The Go snippet. `rep.Experiments[:len(system)]` and `rep.Experiments[len(system)]` only make sense if I already know what `system` is and that the model comparison is appended last. Show the `Intervention` struct or the slice literal, not just the loop.
- "enough compute still leave a stable error pattern." What compute? Reasoning tokens? Retries? A bigger GPU? This is the one spot where I can't tell what knob to turn.

## Missing for me
- **What a run manifest looks like.** Give me a 10-line JSON example. Where do I log it: with the request trace, in a table? What does it cost to store the full assembled context for each request?
- **The actual fix.** The ending says "a ranking fix," but the post never shows it. Prefer the newest `effective_date`? Dedupe policy versions before ranking? A 5-line diff would turn the story into something I can ship on Monday.
- **How many runs count as "reproduced."** Five? Fifty? At what temperature? Repeated runs cost money and latency, and I need a number to put in the ticket template.

## Top 3 edits (ranked)
1. Close the refund story with the concrete retrieval fix (dedupe or rank by effective date) as a short code or query diff.
2. Add a small JSON run-manifest example right after the paragraph that defines it.
3. Make the Go snippet stand on its own: show how `system` and the model comparison are built, or add a one-line comment saying the model comparison is always the last element.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
