# AI engineer review — Recall Needs a Denominator

**Would I finish it?** yes — the refund opener is a failure I have shipped, and "measure before and after assembly" is the right fix, stated plainly.
**Would I share it?** yes — with the teammate who owns our RAG eval dashboard, after the naming issue below is fixed.

## What lands
- The two-row output (`retrieved ... recall 2/2`, `included ... recall 1/2`) is the whole post in four numbers. Truncation by the assembler is the failure most retrieval evals miss.
- "If you have no judged set, you have no recall number. Not zero, not one. No number." Returning `ErrNoJudgments` instead of a guess is a good habit to put in code.
- Fault injection with a "the right number moves" check is a real test of whether an eval is diagnostic. Most eval suites never check that.

## Where I got lost or rolled my eyes
- "a second view, which I call **context precision**" and "not an established universal metric." RAGAS already ships metrics named `context_precision` and `context_recall`, and its precision is rank-weighted and scored by an LLM judge. Anyone who has used RAGAS will think you either haven't seen it or are renaming it. Name it, and say how your definition differs.
- "Notice the retrieved precision, too: a duplicate chunk ... counts as a 'relevant' hit." `Recall` dedupes on purpose and precision doesn't, so the 3/5 reads like a bug in your scorer rather than a point about search. Either dedupe both or say plainly that the gap is intentional and explain why.
- "a person (or a labeling process you trust)". In practice that labeling process is an LLM judge. Whether you trust it is the hard eval question, and the post skips it.
- "Pick a unit your reviewers agree on, track how often they agree." How? Give one concrete measure, such as Cohen's kappa on a sample, and a threshold.
- "the pooled candidates from several retrieval systems plus human review." This is TREC pooling. Say so. Readers trust a reused method more when it has a name.

## Missing for me
- What happens when everything required is included and the model still answers wrong (lost-in-the-middle, distractor sensitivity)? Context recall of 2/2 doesn't guarantee the model uses both clauses. Add one line on faithfulness/groundedness as the next boundary.
- The required-slot idea is the most original part of the post, and it gets one paragraph. A short sketch of how the refund task would declare the annual-plan exception as a slot would show it.
- "and knows when it didn't." What signal tells the pipeline at runtime, without labels, that recall dropped?

## Top 3 edits (ranked)
1. Address RAGAS `context_precision`/`context_recall` directly: same name, different definition, and why yours is computed per boundary.
2. Make precision and recall handle duplicates the same way, or explain the asymmetry in the code comment.
3. Add two sentences on who produces relevance labels in practice (LLM judges) and how you check that you can trust them.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
