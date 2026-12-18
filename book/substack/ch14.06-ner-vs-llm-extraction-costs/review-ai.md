# AI engineer review — Price the Assertion, Not the Call

**Would I finish it?** yes. It's short, the unit of cost is right, and the "different contracts return an error" rule is the part I'd steal.
**Would I share it?** yes. I'd send it to the tech lead who keeps posting per-token price slides in the build-vs-prompt thread.

## What lands
- "the unit of cost is an **accepted assertion**". Cost per *usable output* is old total-cost-of-ownership (TCO) thinking, but tying it to an explicit contract is what makes it usable for extraction.
- `Rank` refusing to compare span-only NER with relation extractors. Most comparisons I've seen fail at exactly this step.
- "There is no universal break-even volume." That's correct, and it's rare to see someone say so.

## Where I got lost or rolled my eyes
- `if accepted == 0 { return 0 }`. A candidate that accepts nothing comes out at zero cost, so it ranks *cheapest*. That reads like a bug in the one code block you show. It should return `+Inf` or an error.
- "some of it gets accepted and later turns out to be wrong". So the divisor counts accepted-but-wrong assertions too. Is the unit "accepted" or "accepted and correct"? `error_and_recovery` covers the cleanup, but wrong outputs still lower the unit price. Pick one and define it.
- "With the invented numbers, three things fall out, and the tests assert each one". Tests that assert the outcome of invented inputs prove the arithmetic, not the claim. Without the numbers on the page, "the second-cheapest call (a small model with no review)" is a riddle.
- "Treat confidence as an input to review routing". Fine, but "predicts correctness well enough" is hand-waving. LLM confidence (logprobs or a self-reported score) is often badly calibrated. Name the check: a reliability curve or expected calibration error per slice.

## Missing for me
- A small table of the three candidates (call price, accept rate, review rate, cost per accepted assertion at each horizon), so I can see the crossover rather than take it on trust.
- A sensitivity line: which input flips the winner? My guess is accept rate or review cost, not inference price.
- Forced migration as a cost: a hosted model gets deprecated, outputs shift between versions, and you pay to re-evaluate. That is the LLM-specific failure mode, and the post only covers it in general terms under "maintenance_and_migration".
- What the evaluation set costs. Getting an accept rate means paying for gold labels.

## Top 3 edits (ranked)
1. Fix `PerAccepted` so that zero accepted means infinite cost or an error, and define "accepted" as accepted *and correct*, or say why it isn't.
2. Add the three-candidate table with both horizons and name the input the ranking is most sensitive to.
3. Make the confidence guideline concrete: say how to check calibration per slice before routing on it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
