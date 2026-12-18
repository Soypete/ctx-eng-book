# Data engineer review — Your Agent Loop Needs an Exit Policy

**Would I finish it?** yes — the retry section reads like an Airflow task-failure postmortem, and that's familiar ground.
**Would I share it?** yes — with the orchestration/platform folks who are about to put agent runs next to our DAGs.

## What lands
- The retry classification. Transient, invalid, denied, ambiguous, permanent is the taxonomy I wish every `retries=3` operator had. "Repeating the same call is the refund bug" is exactly what happens when a task retries on a schema error.
- "Stop on no progress, not just on iteration count." That's a watermark check: if the high-water mark didn't move, don't rerun.
- The shared retry budget and circuit breaker paragraph. It treats the loop as one consumer of a shared dependency, not something running alone.
- "Log the terminal state so 'stuck' and 'out of money' are different alerts." That's the line I'd quote in a design review.

## Where I got lost or rolled my eyes
- "Re-authorize, deduplicate, execute, and record" — *deduplicate how?* The words **idempotency key** never show up. For the ambiguous refund, an idempotency key is what makes reconciliation a lookup and not guesswork. Name it.
- "Keep durable facts, tool results, decisions, and open constraints as structured state" — where does it live, what's the schema, and how stale can a tool result get before the next step trusts it? An order lookup from step 1 can be wrong by step 9.
- "Then test that the summary didn't drop something the next decision needs." How? That's a data-quality check with no assertion attached. It's a whole problem, and it gets one sentence.
- "The measures I'd watch: task success by terminal state…" These are metrics with no table behind them. I can't compute "retry success by failure class" unless each step writes a row.

## Missing for me
- A run-record schema: `run_id, step, outcome_class, progress_delta, terminal_state, tokens, cost, idempotency_key`. Show it as a table or a Go struct. That's the contract I'd have to store, govern, and build dashboards on.
- Where the shared retry budget's state is kept (Redis? a DB row?), and what happens when that store is itself unavailable.
- A sentence on lineage: when the run ends in `needs_reconciliation`, who picks it up, and from what queue? It's a dead-letter queue, so call it one.

## Top 3 edits (ranked)
1. Name idempotency keys in the side-effect row and the reconciliation bullet. One sentence on how the key lets you ask the payment service "did this specific request land?"
2. Add a small run-record schema (one row per step, terminal state on the last row) right after "Make the exit policy executable," so the metrics list has data behind it.
3. Give the "structured state" paragraph one concrete freshness rule: a tool result carries the time it was fetched, and a step that triggers a side effect re-reads anything older than N.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
