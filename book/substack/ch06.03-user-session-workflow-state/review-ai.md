# AI engineer review — Your Chat Session Is Not a Workflow Checkpoint

**Would I finish it?** yes — state ownership and promotion are useful distinctions for agent implementations.
**Would I share it?** yes — with engineers persisting agent transcripts as their recovery mechanism.

## What lands
- '“Long-term” is a retention horizon, not another owner.' This corrects a common architectural category error.
- The crash-between-effect-and-receipt example acknowledges that checkpoint persistence cannot replace remote operation guarantees.

## Where I got lost or rolled my eyes
- “One worker wins; the other reloads and reevaluates.” The version check guarantees one checkpoint update wins, not necessarily one external effect. If both workers submit before attempting the checkpoint update, the conflict arrives too late. The earlier idempotency discussion supplies part of the answer, but the concurrency section never joins those two mechanisms explicitly.
- “Saving ‘always use short answers’ would change both its meaning and its lifetime.” Good boundary, but the article does not show a promotion record or what counts as authorization to create one.

## Missing for me
- A two-worker timeline showing the claim/checkpoint transition, external submission with a shared operation identity, and receipt persistence. Mark which step each guarantee protects.
- A compact session-to-user promotion example preserving the original statement and its limited scope.

## Top 3 edits (ranked)
1. Explicitly state that compare-and-set prevents lost checkpoint updates, while external duplicate-effect prevention depends on execution ordering and the receiving service's operation contract.
2. Add a two-worker interleaving that demonstrates why checkpoint conflicts alone do not prevent duplicate submissions.
3. Show one accepted and one rejected preference-promotion proposal with source and scope fields.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
