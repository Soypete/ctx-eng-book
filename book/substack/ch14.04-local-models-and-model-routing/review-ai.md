# AI engineer review — Cheap Routes Need Acceptance Tests

**Would I finish it?** yes. It's short, the eligibility-before-routing ordering is the right call, and the distribution-shift cost test is a good result to show.
**Would I share it?** yes, with the platform lead who's pitching "move extraction to the local box" next quarter. I wouldn't send it to my evals team, because it doesn't cover the hard part of their job.

## What lands
- "A cheap call that fails isn't cheap; it's a down payment on the expensive call that fixes it." Short enough to put on a slide.
- Putting eligibility before cost and failing closed. Most router writeups skip data residency completely.
- The fake local model that "reports 97% confidence while doing it." A clear demo of why self-reported confidence can't be the gate.
- The cost test where the same cascade loses once the batch shifts. "A claim about a distribution" is the right way to frame it.

## Where I got lost or rolled my eyes
- "`Accept` checks that the invoice ID exists and the total parses as a number." That's a schema check. The failure I actually lose sleep over is a well-formed *wrong* total, and this test passes it. The post calls this the "reliable acceptance test" without ever saying that the cascade's savings depend on how often it falsely accepts a bad answer. A false accept never escalates and never shows up in the review queue, so it's worse than the invoice story the post opens with.
- "**routing regret**: how much worse the chosen route did than the best route would have for that task." How do I measure that in production? I'd need the counterfactual output from every route. Say "run all routes on a sampled shadow set" or drop the metric. As written it's hand-waving about evals.
- "the cascade beats the API-only baseline on cost per success." By how much, and where does it flip? I don't see a single number. Even invented numbers would make the claim checkable.
- None of this is new. Cascades and learned routers (FrugalGPT, RouteLLM) have been around since 2023. That's fine, but say so in one line. Otherwise skeptical readers will think you're presenting it as new.

## Missing for me
- The break-even inequality. A cascade beats API-only when `cost_local + (1 − p_accept) · cost_api < cost_api`, which simplifies to `p_accept > cost_local / cost_api`. One line, and it explains the distribution-shift result better than the prose does.
- A semantic acceptance check in the example, such as line items summing to the total, plus a measured false-accept rate on a labeled sample.
- What calibration looks like in practice (reliability curve, threshold chosen on held-out data), since the post says it's what would make confidence usable.

## Top 3 edits (ranked)
1. Say plainly that a structural acceptance test lets well-formed wrong answers through. Add a semantic check, such as a line-item sum, to `Accept`, and tell readers to measure the false-accept rate on labeled samples, because hidden false accepts are where cascade savings go.
2. Add the break-even inequality and the real (invented) numbers from the cost test, both for the mostly-English batch and the rare-language-heavy batch.
3. Define how to measure routing regret (shadow-run all routes on a sample) and add one sentence crediting FrugalGPT and RouteLLM.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
