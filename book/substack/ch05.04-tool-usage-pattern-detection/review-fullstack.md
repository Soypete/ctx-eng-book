# Full-stack engineer review — Your Most Popular Tool Might Be Your Worst Interface

**Would I finish it?** yes — the SQL makes a familiar dashboard mistake actionable.
**Would I share it?** yes — with the person instrumenting our LLM feature.

## What lands
- Counting affected runs instead of raw calls is a useful change I could ship immediately.
- Keeping zero-event completed runs in the denominator is a strong practical detail.
- The proposed typed-candidate response and clarification state connect analysis to an actual interface change.

## Where I got lost or rolled my eyes
- “If a run is still active or its outcome is missing, keep it out of a completed-task comparison and report that exclusion.” The SQL filters those rows away but never reports their count. Copying the central artifact misses a requirement the article rightly emphasizes.
- “Count runs with adjacent repeated searches, not just the total searches.” Adjacency here means executed calls, as the draft later clarifies. Once I add validation and authorization events, the same query measures something else unless I filter event stages first.
- “There is a useful representation analogy in Ritter and colleagues' TwiCal work” sends me away from the service change just as the post is closing. The connection adds little to the implementation.

## Missing for me
- A tiny sample output with eligible, repeated, and excluded run counts, plus a one-line interpretation.
- A concrete rollback rule that includes correctness, not just fewer calls.

## Top 3 edits (ranked)
1. Extend the example output to report excluded runs so its denominator contract survives copy/paste.
2. Show where executed-event filtering belongs before `LAG` when using a production event table.
3. Replace the TwiCal detour with one sample comparison and a concrete correctness-based rollback condition.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
