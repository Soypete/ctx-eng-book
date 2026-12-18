# Data engineer review — The Next Call Has to Earn Its Cost

**Would I finish it?** yes. The cost formula and the merge rule read like pipeline design, and I can follow it. The memory section near the end is where I started skimming.
**Would I share it?** yes. I'd send it to the platform team that's being asked to "just add an agent" on top of our warehouse, mostly for the delegation section.

## What lands
- "Two workers saying 'MIT' and one saying 'GPL-3.0' with evidence is a conflict to resolve from the evidence, not a two-to-one win." That's source-of-truth reconciliation, and it's the best line in the post for my audience.
- `Merge` rejects findings without a source. That works like a not-null test on lineage, and I'd want it in every pipeline.
- "taken from traces... not from the happy path." Treating step counts as a distribution measured from logs is the right instinct.

## Where I got lost or rolled my eyes
- "The worker should return typed findings with provenance." Typed how? You never show the record. To me provenance means a source ID, a version or snapshot timestamp, and the extraction step. Without that, "provenance" is just a word.
- "**Recovery cost** is what you pay when the result is wrong: the rollback, the re-run." Retries and re-runs that have "external effects such as writes, messages, or payments" raise the idempotency question, and the post never asks it. If lap three of the loop writes a row that lap two already wrote, that's a duplicate, not a recovery cost. Every Airflow retry has taught me this.
- "your durable workflow state" appears once in the memory list and then disappears. For me that's the main thing a loop asks of my platform: where attempts, observations, and `seen` defects get persisted so a restarted run doesn't start over or repeat side effects.
- `seen[obs.Defect]` compares raw strings. Line numbers and file paths drift between attempts, so the same defect can look new. That needs a normalized key, the way we dedupe events.

## Missing for me
- A sample finding record (JSON or a struct) with source, as-of time, confidence, and worker ID.
- One sentence on where the trace data behind `expected_step_executions` lives, who owns it, and how fresh it is.
- A note on idempotency keys for effectful steps inside loops and workers.

## Top 3 edits (ranked)
1. Show the typed finding schema, with provenance fields spelled out, next to the `Merge` description.
2. Add idempotency to the loop and tree budgets: a retried step with external effects needs an idempotency key, or else recovery cost includes duplicate writes.
3. Cut the memory section to its two strongest sentences ("Capacity failures are reliability failures" and the load-test advice), and use the space to say where durable workflow state is stored.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
