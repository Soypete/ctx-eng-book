# Data engineer review — The Model Proposes. The Harness Commits.

**Would I finish it?** yes. It's short, and the transition function is a pattern I already use: a run table with a status column and a compare-and-swap update.
**Would I share it?** yes, with the platform team that keeps getting asked to "just give the agent write access."

## What lands
- "A prompt is a request, not an invariant." That's the agent version of "a README is not a data contract." I'd quote it.
- The `transition()` function is a status column with a CHECK constraint plus `UPDATE ... WHERE version = :expected`. Calling it optimistic concurrency, by name, tells me the author has handled real concurrent writers.
- The outbox mention: "write the transition and an outbox event in one database transaction." It's brief, but it's the right pattern, and it shows the author knows how state changes reach downstream consumers.
- "Persist only states that change authority, recovery, progress, ownership, or meaning." That's the same call I make about which pipeline steps get a row in the run log and which stay in the logs.

## Where I got lost or rolled my eyes
- "`evidence_verified` (set by the validator)". Verified against what? For me, evidence is data with provenance: which source, which fetch, when, what checksum. A boolean on the run record loses the lineage. If a source changes after verification, does the flag go stale? The post asks "does that approval survive a revision?" for approval but never asks it for evidence.
- "Then measure ... time spent in each state, how runs end." Fine, but where do those numbers live? If the transition log is the audit record, say so. That table is the most useful thing a harness hands my platform, and the post treats it as a side note.
- "What the example doesn't do: persist anything." This is the part I own, and it's waved off in one paragraph. Freshness and schema evolution are missing completely. What happens to in-flight runs when someone adds a state to `Phase`?

## Missing for me
- A sketch of the transition-log schema (run_id, from, to, version, actor, evidence refs, timestamp), even as five lines of DDL.
- Evidence as references to fetched artifacts (source URL, fetched_at, content hash) instead of a flag, so the verification can be checked again later.
- One sentence on migrating the state set without stranding runs that are already in progress.

## Top 3 edits (ranked)
1. Make `evidence_verified` point at provenance: say the validator records which fetched sources (with timestamps or hashes) it verified, and that a revision or source change clears the flag, the same way it can clear approval.
2. Grow the persistence paragraph into a short transition-log/outbox sketch, and name it as the audit and metrics source for the "measure" paragraph.
3. Add one line on schema evolution of the state set (adding or renaming a `Phase` while runs are in flight).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
