# AI engineer review — Metrics Say Something Changed. Not Why.

**Would I finish it?** yes. The cheap-because-it-failed-fast opener is a failure I have actually shipped, and the post moves fast.
**Would I share it?** yes. I'd send it to the eval/platform channel at work, mostly for cost per success and the "no arrow from metric to decision" diagram.

## What lands
- "A fast failure is a cheap failure." Cost per success, returning "undefined, not zero" when nothing worked, is the most useful idea here.
- Using the model-input version (prompt template + retrieval config + model) as a cohort label. Most teams only label by model.
- Budgets that emit admitted/degraded/deferred/rejected/exhausted instead of just paging someone.

## Where I got lost or rolled my eyes
- "Cost per success rises from about 33 cents to 36." That works out to success dropping from ~90% to 50%. That collapse is the regression, and the post buries it under a 9% cost change. Show the success rate.
- "attach all of it to the run's terminal outcome." This is where the eval work gets waved away. Who labels success? In the opener, the failures only showed up two weeks later in the support queue. An agent that confidently says "refund processed" logs as a success. A run's terminal state is not its outcome.
- "the regressing cohort's exemplars point at its two slowest timeouts." The opening failure was *fast*, and slowest-run exemplars would never surface it. Guideline 4 has the same blind spot.
- Keep Labels Boring, exemplars, and tail sampling are standard SRE/OpenTelemetry practice. Fine, but say so, and say what is actually LLM-specific. Otherwise it reads like old ideas with new names.

## Missing for me
- LLM-specific latency: time to first token versus total time for streamed responses, and queueing at the provider.
- Cost details: prompt-cache hits, and reasoning tokens billed but never seen.
- Version pinning: a model alias like `-latest` changes under you, so the model-input version needs a dated snapshot.
- Replay under nondeterminism: how many samples per case, and what difference counts as real. "Replay a versioned set of cases" is doing a lot of work here.
- A delayed outcome signal (refund escalations, user corrections) joined back to the run ID.

## Top 3 edits (ranked)
1. Lead the example with the success rate (90% → 50%) and define what "success" means and who decides it, including delayed outcomes that arrive after the run ends.
2. Fix the exemplar choice: sample failed and unusually *fast* runs, not just the slowest, so the exemplars would actually catch the opening failure.
3. Add one paragraph on what is LLM-specific beyond standard OTel: time to first token, cached and reasoning tokens, model snapshot pinning, and nondeterministic replay.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
