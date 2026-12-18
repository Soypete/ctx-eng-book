# AI engineer review — Prove It's the Model Before You Fine-Tune

**Would I finish it?** yes. The refund-limit opener is a failure I have personally watched turn into a fine-tuning ticket, and the intervention table is worth keeping.
**Would I share it?** yes. I'd send it to the team lead who just filed "fine-tune on our docs," and to whoever owns our eval harness.

## What lands
- "A passage being present is not the same as a passage being usable." That's the right correction to "but it was in the context."
- The intervention to suspect table is the most useful thing in the post. Each row is a one-variable ablation I can actually run.
- Putting the evaluator on the suspect list ("A wrong label makes every model look broken") is the failure mode most posts skip.
- The knowledge / behavior / capability / enforcement split is accurate, and "Fine-tuning can reduce invalid proposals; it cannot make them impossible" is the line I'd quote.

## Where I got lost or rolled my eyes
- "The small model trusted the first copy it saw; the larger model happened to prefer the newer version." This is stated as fact for an invented failure. Position bias is real, but say it's a hypothesis the ablation tests, or cite the position-bias work. Otherwise it reads like the anecdote the post warns against.
- "Reproduce it across repeated runs." How many runs, and at what temperature? Without a sample size or a pass-rate threshold, "stable failure" is hand-waving. That's the exact eval gap I look for.
- Lexicon / Semantics / Pragmatics. Calling the three layers by linguistics terms feels like a relabel of "data, schema, policy." Then the table doesn't map back to them, so I couldn't tell what the terms add.
- The code returns on the *first* system boundary that passes. What happens when two boundaries both fix it, or when the failure only goes away if two fixes are combined? One-at-a-time ablation misses interaction effects. The post should name that limit.
- "enough compute" in the capability definition. Do you mean test-time reasoning budget, sampling plus voting, or a bigger model? Spell it out.

## Missing for me
- A concrete reproduction spec: N runs per case, pass rate per slice, and the threshold that counts as "stable."
- How to verify an LLM-as-judge evaluator. Most of our evaluators are models, not human labels.
- A sample run-manifest record (JSON). I'd copy its fields straight into our tracing.
- The fairness caveat for model comparison: "identical context" was tuned against the incumbent model, which can bias the comparison.

## Top 3 edits (ranked)
1. Add numbers to "reproduce": runs per case, a per-slice pass rate, and a threshold. Put them in Guideline 1 as well.
2. Say plainly that one-at-a-time ablation can miss failures that only show up when two parts interact, and say what the verdict does when more than one boundary passes.
3. Present the first-copy explanation in the opener as the hypothesis the ablation confirms, not as a given fact.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
