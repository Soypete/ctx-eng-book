# Data engineer review — Price the Answer, Not the Prompt

**Would I finish it?** yes. "Cost per success" is basically unit economics on the right grain, and the paragraph about ingesting, indexing, and keeping data fresh is the first time one of these posts admits my pipeline is on the bill.
**Would I share it?** yes. I'd send it to the FinOps and analytics-engineering folks who build our cost dashboards, along with a note that the data model isn't in it yet.

## What lands
- "a call is not a unit of value. A completed task is." This is a grain argument, and it's the right one. Per-call cost is a fact table at the wrong grain.
- "record that pricing version with every cost observation, so last quarter's numbers stay reproducible." That's a slowly changing dimension, and it's correct. I'd like to see more of this.
- "Split the number by task type and outcome... An overall average can hide an expensive failure tail." Good. Averages hiding tails is exactly how a cost dashboard lies to you.
- "A cheaper model call can make the whole pipeline more expensive if it runs on stale or badly extracted context." This is the one sentence that ties freshness to cost.

## Where I got lost or rolled my eyes
- "Total run cost includes input and output tokens, but also retrieval, tools, compute, storage, and review and recovery." Who attributes these costs, and how? Retrieval and storage are shared costs. Ingesting and indexing are amortized across every task. Human review is billed in hours on a different system. The formula is one line, but the join behind it is the hard part, and the post skips it.
- "The pipeline before the request" gets one paragraph and is then dropped. The diagram and the code cover only the assembler. I came for "what does this ask of my platform" and the answer stops at the prompt boundary.
- "successful terminal outcome": who records that, and when? Escalations get resolved days later. That's a late-arriving fact, so cost per success for last Tuesday keeps changing. That matters for anyone reporting this metric.
- "Compact only content whose loss you have evaluated... keep a pointer back to the source." Yes, but a pointer to which version of the source? Without a snapshot ID or a timestamp, that's lineage in name only.

## Missing for me
- A minimal event schema: one row per attempt with `task_id`, `attempt_n`, `pricing_version`, `context_snapshot_id`, token counts, retrieval cost, `terminal_outcome`, and `resolved_at`. Then show the SQL that rolls it up to cost per success. The Go example computes it in memory; I need to know what to land in the warehouse.
- One sentence on allocating the shared and amortized costs (ingestion, indexing, extraction). Pick a method, even a crude one, or say plainly that they're excluded.
- A guideline on logging dropped items with enough provenance to audit them later.

## Top 3 edits (ranked)
1. Add a small per-attempt cost event schema (and ideally the rollup query) next to the formula, including `pricing_version` and the terminal outcome with a resolution timestamp. That turns the formula into something a data team can build.
2. Say how shared and upstream costs (ingest, index, extraction, freshness) get into `total_run_cost`, or state that the example excludes them. Right now the post raises them and then leaves them out.
3. Note that the terminal outcome can arrive late (escalations resolve later), so cost per success has to be computed over a settled window.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
