# AI engineer review — Promote the Cheapest Model That Passes

**Would I finish it?** yes — the "teacher is a workflow, not a model" framing and the unmeasured-slice-fails rule are worth the read, even though most of the rest is standard model-selection hygiene.
**Would I share it?** yes — with the team lead who keeps proposing "just distill it to an 8B" off one leaderboard average.

## What lands
- "I mean the complete teacher workflow, not a snapshot of the teacher model's answers on a spreadsheet." This is the most useful line in the post. Most distillation comparisons I see skip the retrieval and validation layers the teacher relied on.
- The `!ok || s.Total == 0` branch. "A missing slice is not a pass" is a rule I'd put in our eval harness tomorrow.
- Cost per success, not per call. Correct, and people still get it wrong.
- The classifier winning the example is a good reversal, and an honest one.

## Where I got lost or rolled my eyes
- "Every candidate runs on the same **held-out** set." Who labels that set? If the held-out targets are teacher outputs, which is common in distillation pipelines, you're grading the student on agreement with the teacher, and the teacher's errors count as correct. The post warns that teacher errors become training data, then never says the eval labels have to be independent of the teacher.
- "It also sits at 0.61 on Portuguese, under the 0.85 floor." Out of how many tickets? Floors on rare slices like account takeover are noisy. With 20 examples, 0.80 versus 0.85 is one ticket. I want a minimum slice size or a confidence bound, or the gate flips from run to run.
- "Its pooled success rate ... is slightly higher." Give the number. The opening rests on this comparison.
- "and for when it drifts." How do you detect drift on a student in production? Shadow traffic has no labels. This gets hand-waved.
- Abstention: if the student abstains and falls back to the teacher, does that count as a success, and does the teacher's cost go into the student's cost per success? It should. Otherwise a student that abstains a lot looks cheap.
- "Modern language-model pipelines often use generated demonstrations or rationales instead." This needs a citation (for example, Distilling Step-by-Step, Hsieh et al. 2023).

## Missing for me
- A small table of the four candidates: pooled rate, per-slice rates with n, p95, cost per success. That would show the whole argument in one look.
- Whether p95 is actually a gate in the code or only in the prose. The snippet checks only slices.

## Top 3 edits (ranked)
1. State that held-out labels must come from ground truth or human review, not from the teacher, and explain why. Without that, the whole contract measures agreement with the teacher.
2. Add slice sizes and a minimum-n rule (or a confidence interval) next to the 0.61 and 0.85 numbers.
3. Define how abstentions and their fallback cost count in success rate and cost per success.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
