# Data engineer review — Your Diagnosis Should Outlive the Model

**Would I finish it?** yes. The refund-window story is a bug I've seen: a stale policy table feeding a consumer nobody told me about.
**Would I share it?** yes, with the ML platform team that keeps asking me for "training data" exports of our pricing tables.

## What lands
- "Keep changing facts out of the weights." "You can't cite a weight, version it per customer, or delete one record from it" is the line I'll quote in a governance review. It frames retention and deletion as a data platform problem.
- The ablation list ("Pin the authoritative policy as the only eligible source. Add an explicit `refund_window_days` field.") is a set of data contract changes. Those I can schedule.
- "The durable investment is the explicit contract" reads to me as a data contract, and I agree with it.

## Where I got lost or rolled my eyes
- "Maybe the retriever pulled last quarter's policy." That is a freshness failure, but the post never says how anyone would *know*. Which timestamp, which SLA, which lineage hop? The diagnosis depends on provenance metadata that most retrieval indexes drop at ingest.
- "Those need governed state with freshness and provenance." That sentence carries the whole data ask and gets one line. Who owns that state? A warehouse table, a feature store, a policy service?
- "if `e.Moved(tol)`": Moved compared to what sample size? A held-out set of 40 cases with a 5% tolerance is noise. The post is strict about verifying the evaluator and then skips variance in the measurement itself.
- "a **held-out** set" never says how it's built or kept clean. If held-out cases come from the same support logs that later feed fine-tuning, you have leakage, and nothing in the packet would catch it.

## Missing for me
- A schema for the evidence packet as a stored record: `experiment_id, boundary, change, expected, observed_before, observed_after, n, eval_version, data_snapshot`. Where does it live, and how is it versioned with the source data it was run against?
- The training side of the rule: if prices must stay out of the weights, someone has to filter them out of training corpora. That's a pipeline step (PII/fact scrubbing, lineage from transcript to training row) and the post doesn't mention it.
- One sentence on how a policy-version change should invalidate old packet results.

## Top 3 edits (ranked)
1. Make "governed state with freshness and provenance" concrete: name the fields (`effective_from`, `source_id`, `version`) and show how a stale policy shows up in a trace, so the "last quarter's policy" hypothesis can actually be tested.
2. Add sample size and snapshot to the `Experiment` record and to Guideline 2. "What moved" means nothing without n and the data version it ran on.
3. Add a guideline on training-data hygiene: prices, permissions, and customer records get filtered out of fine-tuning corpora upstream, with lineage, not just "kept out" as a matter of intent.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
