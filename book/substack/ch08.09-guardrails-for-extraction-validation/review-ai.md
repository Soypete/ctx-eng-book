# AI engineer review — Validated Is Not the Same as True

**Would I finish it?** yes. The Acme negation opener is a failure I've shipped myself, and the post keeps returning to it instead of drifting into theory.
**Would I share it?** yes, with teammates building graph-RAG ingestion who think structured outputs mean validated outputs.

## What lands
- "A well-formed false claim is exactly what a schema check is built to let through." Good correction for anyone who thinks JSON mode or constrained decoding solved extraction.
- Separating source quality, extractor confidence, agreement, and check results into separate fields, rather than one blended score.
- Routing on consequence ("access is high-consequence, so it waits for approval no matter the score") is the most useful idea in the post.
- `Validate` is short, readable, and the reject/review semantics are clear.

## Where I got lost or rolled my eyes
- "In production, that gate is a real entailment check ... and it needs its own evaluation." That is the hard part, and the post skips it in one sentence. Is it an NLI model, an LLM judge, or both? An LLM judge checking an LLM extractor has correlated failure modes (both misread hedges in the same way). I wanted at least one paragraph on this.
- "A language model's self-reported confidence is not a calibrated probability by default." True, but the post gives no source or number. A skeptical reader will want a citation or a quick measurement.
- "The tests also check that changing confidence never changes a decision." Then what is confidence for? If it never affects routing, say where it is used (ordering the review queue? sampling for audits?). Otherwise it reads as dead weight.
- "how many bad statements escape every gate" You can't count escapes without labeled ground truth. Where does that come from: a sampled audit, a seeded set of known-false proposals?
- The RAGAS/DeepEval line reads as name-dropping. Neither tool evaluates extraction gates out of the box.

## Missing for me
- What the source-support gate actually looks like beyond a keyword list: a prompt or NLI call, and its precision/recall on a small labeled set.
- How big the review queue gets. If high-consequence relations always go to review, what is the human throughput cost, and what happens when the queue backs up?
- Is this new? It is close to SHACL validation plus a human-in-the-loop queue. Say so and explain what is different for LLM extractors (spans, hedging, attribution).

## Top 3 edits (ranked)
1. Add a paragraph on building and evaluating the entailment gate, including the judge-checking-judge risk.
2. Say what confidence is still used for, or drop it from the record.
3. Explain how escaped false statements get measured (seeded counterexamples, sampled audits), and cite or demonstrate the calibration claim.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
