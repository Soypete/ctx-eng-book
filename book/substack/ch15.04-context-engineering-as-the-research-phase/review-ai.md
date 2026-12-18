# AI engineer review — Your Diagnosis Should Outlive the Model

**Would I finish it?** yes — it's short, the opening failure mode is one I've lived, and "training doesn't give that action authority" is the line I came for.
**Would I share it?** yes — with the PM or team lead who keeps asking "can't we just fine-tune it?", not with my eval folks, who will want more rigor.

## What lands
- The refund-window opener. Fixes that live only in weights and get lost on a base-model swap are real and under-discussed.
- "You can't cite a weight, version it per customer, or delete one record from it." That's the clearest RAG-vs-fine-tune argument I've seen in one sentence.
- "Check the grader" comes first. Most teams skip it.
- The gate as code, with tests for the four outcomes. It makes "don't blame the model yet" something you can check.

## Where I got lost or rolled my eyes
- "If your evaluator ... doesn't agree with authoritative judgments": agree how much? There's no agreement metric (Cohen's kappa, percent agreement), no sample size, no threshold. For a post that's about evidence, this part hand-waves.
- `if e.Moved(tol)`: what is `tol`, and where does it come from? On a held-out set of 50 cases, one ablation can move a 10% failure rate by noise alone. Without a noise floor, "the failure moved" doesn't tell you anything.
- "If the failure moves when one of those changes, you found a system boundary, and the fix belongs there." A partial move doesn't mean the whole cause is in the system. If pinning the source cuts failures from 12% to 7%, the remaining 7% might really be the model. The gate code returns on the first boundary that moves, so it never asks about the residual.
- "Change one boundary at a time": one-factor-at-a-time ablation misses interactions. For example, stale retrieval plus the missing tier rule may only fail together.
- Lexicon / Semantics / Pragmatics reads like renamed jargon for "sources, schema, policy." If the terms earn their keep later in the series, say so. If they don't, drop them here.
- "Keep changing facts out of the weights" is common advice in 2026. It's correct, but don't frame it as the insight.

## Missing for me
- A worked evidence packet with real-looking rows: what changed, expected move, before and after rates, n, and confidence interval.
- How the packet turns into a regression suite when the next base model ships. That's the payoff the title promises, and the post never shows it.
- Failure modes I haven't seen. What does a contaminated held-out set look like here? Or an evaluator that agrees with humans overall but is blind on one slice?

## Top 3 edits (ranked)
1. Make the eval rigor concrete. Give a minimum agreement threshold for the evaluator, a held-out size, and say what `tol` means (a noise floor or confidence interval), in both the prose and the code.
2. Handle partial moves. Say that a failure that drops but doesn't vanish leaves a residual you re-test after the boundary fix. Show it in the gate.
3. Show the packet being reused on a model swap. Spend one paragraph on rerunning the same packet against the new base model, so the title's claim is shown rather than just stated.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
