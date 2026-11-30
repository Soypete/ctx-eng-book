# Data engineer review — A LoRA Adapter Is a Release, Not a Shortcut

**Would I finish it?** yes. The opening is a train/test leak, which is my problem, not just the model team's. That kept me reading.
**Would I share it?** yes. I'd send it to the ML platform team and to whoever owns our ticket warehouse, since the "leakage unit" section is really a data contract.

## What lands
- "Split training, development, and held-out test data ... by the unit that can **leak**." This is the most useful line in the post for me. A customer, a document family, a template, or a time period is a grouping key I can enforce in a dbt model or a Spark job.
- "A random split of individual rows feels fair, and it still puts one customer's tickets on both sides." The concrete 18-of-20 number in the Go example makes it real.
- The release record ("training data fingerprint ... evaluation set ship together as one version") is lineage. It matches how I already think about snapshot tables.
- Per-slice reporting with a hard block on regression. Data quality checks work the same way.

## Where I got lost or rolled my eyes
- "training data fingerprint (a hash of the exact training set)". A hash of what? Row IDs, normalized content, or the file bytes? If someone reorders the export, does the hash change? And this doesn't connect to a warehouse snapshot or a table version (Delta/Iceberg time travel), which is how I'd actually pin it.
- "Deduplicate against evaluation data." One sentence for what is usually the hardest step. Exact match, or near-duplicate? Templated tickets differ by one name and still leak.
- "collect examples whose provenance ... and rights actually let you train on them." Good, but what about deletion requests? If a customer exercises a right to erasure after training, the adapter has their tickets baked in. That's the governance question I'd get asked first, and the post skips it.
- The time-period leakage unit is mentioned once. Ticket data drifts. A held-out set from last year can pass the gate while this quarter's traffic fails, and that freshness problem isn't addressed.

## Missing for me
- A short schema for the release record: fields, types, and where it lives (catalog entry? model registry row?).
- A tiny example of the split-by-group check: customer IDs in train intersected with customer IDs in test must be empty. A SQL version next to the Go version would land with my team.
- One sentence on who owns the eval set and how it gets refreshed.

## Top 3 edits (ranked)
1. Make "training data fingerprint" concrete: say it should pin a versioned snapshot (table version or manifest of row IDs plus content hashes), not just a file hash, so the training set can be reproduced and audited.
2. Add a line on deletion and retention. If a source record is removed, which adapters were trained on it, and does that trigger retraining?
3. Expand dedup to include near-duplicates and templates, and add a note that time-based splits also guard against drift, not just leakage.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
