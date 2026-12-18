# Data engineer review — Your Agent Is a Workflow in a Trench Coat

**Would I finish it?** yes — the plan JSON with `depends_on` and `status` is a DAG, and once I saw that, I wanted to see how the author handles the parts orchestrators get wrong.
**Would I share it?** yes — with the platform team being asked to "host the agent" and with the orchestration folks, as proof this belongs in their world.

## What lands
- "A proposal is not workflow state; it is a request." This is the same split as a staged write versus a committed one, and it is the most useful sentence in the post.
- Using `plan_version` to reject stale proposals works like optimistic concurrency. I'd recognize it in a code review.
- Idempotency keys and "replayed obs-1 (no new execution)" are exactly-once semantics in plain language. The run log is convincing.
- `evidence_ids: ["doc-18"]` on a completed step is lineage. Good instinct.

## Where I got lost or rolled my eyes
- "Store it as versioned workflow state instead." Stored where? The example is "an in-memory plan." The hard part is the write ordering: the tool ran, then the process died before `h.executed[key]` was recorded. On restart, the replay check misses and you compare twice, or publish twice. Without an outbox or a transactional record of the effect, the idempotency guarantee doesn't hold.
- "whether changing the plan invalidates work already done." That's the schema-evolution question, and the post moves past it in one clause. When v3 replaces v2, which observations carry over? Does `retrieve`'s `doc-18` stay valid if the plan changes?
- The key is built from the exact arguments, but it has no freshness. If the contract changed after obs-1, a retry replays a stale comparison and calls it success. Dedupe and staleness are different problems.
- "None of this is agent-specific" shows up at the very end. It should come first, because it's the reason I'd trust the rest.

## Missing for me
- One sentence mapping the plan to an Airflow/Dagster DAG run (task states, upstream dependencies, retries, a run ID). It would make clear that this is a familiar problem with a non-deterministic task proposer.
- Where observations get stored and for how long, plus who can query the run log. Audit and lineage teams will ask.
- A cost line. "Limits on ... money" appears only in the framework checklist, yet search multiplies tool calls against my warehouse.

## Top 3 edits (ranked)
1. Add a short paragraph on durability: the plan and the executed-effect record need to be written atomically with the side effect, or the replay guarantee breaks after a crash. Name the in-memory limitation right there, not only in "It is deliberately small."
2. Put the DAG/orchestrator analogy early, in the "trench coat" section, and move the "none of this is agent-specific" point up next to it.
3. Say what a plan version bump does to completed steps and their evidence, and add freshness (a source version or timestamp) to the observation so that a replay can't hand back stale data.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
