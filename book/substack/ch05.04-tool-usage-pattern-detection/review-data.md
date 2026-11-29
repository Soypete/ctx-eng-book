# Data engineer review — Your Most Popular Tool Might Be Your Worst Interface

**Would I finish it?** yes — it treats trace analytics as a measurement problem with a population and grain.
**Would I share it?** yes — with analytics engineers building agent observability models.

## What lands
- Keeping zero-event runs in the denominator is an unusually useful detail.
- The distinction between executed calls and denied proposals prevents misleading adoption metrics.
- Explicitly separating an engineering hypothesis from a causal claim earns trust.

## Where I got lost or rolled my eyes
- “Events have an ordered sequence number within each run.” The SQL depends on that ordering being unique and complete, but the draft never states a uniqueness or duplicate-ingestion contract. A duplicated search event can manufacture the exact repeated-search pattern being measured.
- “If a run is still active or its outcome is missing, keep it out of a completed-task comparison and report that exclusion.” Reporting exclusions is good; without an observation cutoff or late-arrival policy, yesterday's denominator can keep changing and versions can be compared at different maturity.

## Missing for me
- A minimal event contract: stable event ID, unique run/sequence pair, emitted versus ingested time, and deduplication before window functions. Also distinguish a real operation retry from duplicate delivery of its telemetry.

## Top 3 edits (ranked)
1. Add a duplicate-event fixture and state the deduplication/ordering invariants required before running the SQL.
2. Define an observation window and a policy for late events or updated terminal outcomes so metrics are reproducible.
3. Add one small results table with eligible, excluded, repeated, and correctly resolved runs; show how a lower repeated-call rate can coexist with worse identity accuracy.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
