# Data engineer review — The Model Forgot Is Not a Diagnosis

**Would I finish it?** yes — the fault decomposition respects the path from committed data to model-visible input.
**Would I share it?** yes — with teams sending preference and account data into assistants.

## What lands
- “Increasing retrieval depth cannot repair a write that never committed.” This is the clearest statement of the debugging payoff.
- The example carefully limits its claim to persistence across connection reopen, rather than implying a complete durability test.

## Where I got lost or rolled my eyes
- “The application must capture the change, bind it to the right identity, validate the source, commit it, and later select the effective value.” The prose introduces effective time, but the displayed read simply returns the current scoped row without temporal selection. A future-dated preference or late-arriving correction exposes the gap between latest stored and currently effective.
- “Trace one answer back to the exact record and version supplied.” Useful requirement, but the post provides no trace shape linking source event, stored version, context inclusion, and invocation. That is the evidence I need to assign the incident to the right stage.

## Missing for me
- One concrete diagnostic record showing the committed version, selected version, included version, and invocation ID. Mark the example's preference as immediately effective if temporal version selection is intentionally outside scope.

## Top 3 edits (ranked)
1. Resolve the mismatch between effective-time language and the current-row query: constrain the example or show a late/future-dated update policy.
2. Walk the opening stale-preference incident through a small provenance trace and identify the failing stage.
3. Briefly distinguish deletion of the authoritative row from invalidation of derived summaries and previously assembled context; reserve full implementation for the next post.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
