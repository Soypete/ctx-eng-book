# Full-stack engineer review — A Failed Notification Is Not a Failed Transfer

**Would I finish it?** yes — the opening describes a failure I can turn into a service regression test.
**Would I share it?** yes — with the engineer implementing our agent's retry loop.

## What lands
- Separating transfer recovery from notification recovery gives me a concrete code boundary.
- The explanation of the crash window is unusually useful: the draft explicitly avoids claiming that a stored receipt alone prevents duplicate effects.
- Approval binding and keeping credentials in the host translate directly to service responsibilities.

## Where I got lost or rolled my eyes
- “Once a receipt exists, recovery enters this branch:” introduces a snippet that can call notification again even when `w.State` is already `completed`. The later claim that completed workflows stay completed presumably depends on a guard outside the excerpt. The standalone code should show that guard.
- “A terminal state ends automatic execution for this workflow.” lands between timeout handling and idempotency without showing which states are terminal. I have to assemble that contract myself.

## Missing for me
- A small transition table naming permitted events, next states, and terminal states, including `notification_failed` and reconciliation.
- One sentence about concurrent recovery workers: how the application prevents two workers from advancing the same workflow together.

## Top 3 edits (ranked)
1. Include the terminal-state guard in the excerpt so copying it does not undermine the advertised completed-workflow invariant.
2. Add a compact transition table, including the stop condition for unresolved transfer outcomes.
3. State that concurrent recovery needs an atomic claim or versioned transition, alongside the already clear persistence caveat.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
