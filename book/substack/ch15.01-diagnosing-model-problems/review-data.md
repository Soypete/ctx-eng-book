# Data engineer review — Prove It's the Model Before You Fine-Tune

**Would I finish it?** yes — the refund-limit opener is a stale-data bug I have caused myself, so I read to see whether the author blames the right layer.
**Would I share it?** yes — with the ML team that keeps asking me for "a training dataset" when what they need is a fixed index.

## What lands
- "Weights are a poor place to keep freshness and provenance." That is the line I would put in front of my platform lead. Facts belong where they can be versioned and audited.
- The run manifest. "The evidence the run was eligible to see" vs. "the final context the model received" is the same difference as source vs. materialized table. I can work with that.
- Verifying the evaluator: "A wrong label makes every model look broken." Labels are data. Bad labels are a data quality incident.

## Where I got lost or rolled my eyes
- "The refund-limit ticket should have been closed with a ranking fix." A ranking fix is a patch. The real bug is that a superseded policy was still eligible to be retrieved. I would fix that upstream with effective dates, supersession, or a tombstone in the index. Ranking only hides it until the next query that ranks differently.
- "Keep a run manifest for every attempt." Every attempt, including the full final context? At production volume that costs storage, keeps customer text around longer than retention allows, and can expose PII. The post never mentions sampling, retention, or access control for the manifest itself.
- "Lexicon... Semantics... Pragmatics." These are introduced as "I organize context into three layers" with no reason given for why these three. In the table and the code, retrieval and assembly do the real work. The triad reads as vocabulary I have to learn for no payoff in this post.

## Missing for me
- A manifest schema: columns, keys, what is stored by reference (doc ID plus version) and what is stored by value. Then I could build it.
- Something on how held-out sets and eval labels are versioned, so a "fix" is not quietly measured against a changed test.
- "Where training data would come from, and its provenance" is one bullet. Provenance is the part I would own, and it deserves a sentence on lineage.

## Top 3 edits (ranked)
1. Reframe the opener's fix as a data freshness fix. Retire or date-filter the stale policy at ingestion, and treat ranking as defense in depth. The current ending teaches the shallower fix.
2. Add a short manifest example (a small table or Go struct) that stores evidence by ID and version, plus one line on retention and PII.
3. Either justify Lexicon/Semantics/Pragmatics in a sentence or drop the labels and keep the questions.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
