# AI engineer review — A LoRA Adapter Is a Release, Not a Shortcut

**Would I finish it?** yes — the leakage-unit section and the gate ordering ("check the evaluation's validity before you look at its result") are things I've watched teams get wrong.
**Would I share it?** yes — with a PM or a team about to fine-tune for the first time. Less with ML folks who already run eval gates.

## What lands
- "Split by the leakage unit, not by row," plus the concrete 18-of-20-customers number from the example.
- Making "no training" go through the same evaluation as the two training options. Most posts skip that baseline.
- "Fine-tuning can reduce how often the model proposes something invalid, but it can't enforce a spending limit." Says it in one line.
- Listing adapter, base, data hash, config, contract, and eval set as one release.

## Where I got lost or rolled my eyes
- "Full fine-tuning updates every parameter the training procedure selects." That's circular. Either it's every parameter or it's a selection.
- "Several adapters on one base can conflict with each other." Conflict how? When they're merged, when they're stacked, or only when they share a serving slot? With no mechanism this reads as hand-waving.
- The gate takes an unweighted mean across slices and compares to a fixed `tolerance`. No confidence intervals, no minimum sample size per slice. A 40-example refund slice will drop by noise alone and block every release. Or someone loosens `tolerance` to stop that and the gate means nothing. This is the failure mode I'd expect in practice, and the post doesn't mention it.
- "Is this actually new?" Mostly no. It's standard ML release practice with LLM vocabulary. That's fine, but say it once instead of letting it read as novel.

## Missing for me
- How the slice scores get produced: exact match, schema validation, LLM-as-judge? If a judge model is used, it's another versioned dependency for the release record.
- Serving realities: merged weights vs. hot-swapped adapters (multi-LoRA serving), and whether a QLoRA-trained adapter behaves the same on the quantized base you serve.
- Contamination of the *base* model: your held-out set may already be in its pretraining data, so the base-versus-adapted delta can be skewed.
- What shadow traffic can actually measure without user feedback or labels.
- One line on preference tuning (DPO etc.), even just to scope it out.

## Top 3 edits (ranked)
1. Add a paragraph on slice noise: minimum slice size, confidence intervals or a repeated-run variance check, and traffic weighting for `minGain`. Without it the gate is either noisy or too loose.
2. Replace the "adapters can conflict" line with the actual mechanism and the merged vs. hot-swapped serving choice.
3. Say how slice scores are computed, and add the grader (if any) to the release record.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
