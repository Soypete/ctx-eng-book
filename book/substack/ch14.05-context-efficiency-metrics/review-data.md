# Data engineer review — Fewer Tokens Is Not the Goal

**Would I finish it?** yes. The gate-then-frontier idea is model selection under SLAs, which I already do for warehouse configs, and the "no rerun" payoff is my reason for keeping raw fact tables.
**Would I share it?** yes. I'd send it to the platform and FinOps people who keep asking me for one "AI cost per query" tile.

## What lands
- "Hard constraints are a gate, not a weight." That's how I treat data contracts: a failed contract is a stop, not a lower score.
- "Same stored measurements, no rerun." Keeping raw dimensions so a new threshold gives a new decision is the argument for a fact table over a pre-aggregated KPI. Good.
- "Attribute every cost to a run and to that run's final outcome" is cost attribution at the grain that matters.
- The precompute-vs-fetch section names the right factors: access frequency, invalidation cost, staleness tolerance. That's a materialized view decision.

## Where I got lost or rolled my eyes
- "Store raw measurements by task slice and evaluation-set version." Store them where, and at what grain? One row per run? Per run per source? The post asks for a resource vector with eleven fields plus per-source latency, cache age, and versions, but never shows a schema. That's my job, and I'd like to see the author's version of it.
- "Attribute every cost to a run and to that run's final outcome." Outcomes like "ended in human review" show up hours or days later, in another system. How does that join back? A run ID that goes everywhere? Late-arriving facts? This is the hard part, and it gets one sentence.
- "versioned evaluation set." Versioned how? Snapshot tables, a dataset hash, a git tag? When source data changes under a fixed eval set, the labels go stale too, and freshness never comes up for the eval set itself.
- "human review, recovery work" as resource dimensions. Where do those numbers come from? Ticketing systems? Self-reported? Without a source, they'll be the first fields left null.

## Missing for me
- A table DDL or JSON record for one measured run: run_id, policy_version, eval_set_version, slice keys, resource vector columns, outcome, constraint flags. Five lines would do it.
- One sentence on lineage: which retrieved sources fed a run, so an authorization violation traces back to the access policy that let it through.

## Top 3 edits (ranked)
1. Add a small schema for the per-run measurement record (grain, keys, version columns) right after the resource vector, so "no rerun" is something I can build.
2. Expand "attribute every cost to a run and to that run's final outcome" with how late outcomes (review, recovery) join back: a propagated run ID and a note that outcomes arrive late.
3. Say what "versioned" means for the evaluation set, and admit that labels go stale when source data or permissions change.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
