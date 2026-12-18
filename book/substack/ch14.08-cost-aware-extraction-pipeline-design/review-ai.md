# AI engineer review — Cheap Extraction, Expensive Pipeline

**Would I finish it?** yes — the "constraints filter, cost ranks" loop and the frontier fallback are the parts I'd actually steal.
**Would I share it?** yes — with the teammate who keeps posting tokens-per-dollar wins for our extraction job.

## What lands
- Pricing the accepted assertion instead of the processed document is the right reframe, and the opening shows the cost moving downstream.
- "It's wrong in a way that looks like data" is the failure mode I've actually hit with stale extraction caches.
- Rejections keep their reason, and the code reports the frontier instead of a blended score. That is better eval hygiene than most release processes I've seen.

## Where I got lost or rolled my eyes
- "**Recall** on a slice is the share of its correct assertions the pipeline actually finds." Every constraint is a recall floor. No precision constraint anywhere. And the denominator rewards volume: a config that accepts more ungrounded assertions lowers its cost per accepted assertion. That is exactly how the metric gets gamed.
- "The fix is boring, which is how you know it works." Boring isn't evidence. Cut it, or point to the companion test.
- "when no configuration satisfies every constraint, the code reports the **frontier**". A frontier of configs that all fail something? Frontier on which axes: cost against each slice's recall? It's unclear what a human is meant to pick from.
- The cache key lists "extractor version" but doesn't say whether that covers the prompt, the model snapshot, and decoding params. With LLM extractors, those change more often than the code does.
- "Add up the cost of every ledger stage, including ... rebuilds". How do you charge one rebuild across assertions from many runs? That attribution is the hard part, and the post skips it.

## Missing for me
- One results table from the Go example: four configs, extract cost, lifecycle cost per accepted assertion, slice recall, and the verdict. The claim that the cheapest extractor costs the most per assertion needs numbers in the post.
- How big the evaluation set is, and how you tell an ablation result from noise when the extractor is nondeterministic (repeated runs, intervals).
- A precision or grounding-rate slice next to recall.

## Top 3 edits (ranked)
1. Add a precision/grounding constraint and say outright that cost per accepted assertion is only meaningful once precision is fixed. Otherwise the headline metric rewards accepting junk.
2. Show the example's output table so the "cheapest extract stage, most expensive per assertion" result is evidence, not assertion.
3. Define the frontier's axes and what the human decides from it, and widen "extractor version" to include prompt, model snapshot, and decoding settings.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
