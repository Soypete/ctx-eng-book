# Full-stack engineer review — Your Chat Session Is Not a Workflow Checkpoint

**Would I finish it?** yes — the ownership table and expense-report failure are directly relevant to a web application.
**Would I share it?** yes — with frontend and backend engineers designing resumable agent actions.

## What lands
- The table distinguishes UI restoration promises from committed execution history cleanly.
- Binding approval to an exact report version is a concrete invariant with a clear test.
- The post explains both the remote-effect crash window and the limits of an in-memory checkpoint.

## Where I got lost or rolled my eyes
- “A different failure happens when two workers read the same checkpoint and both try to advance it.” The following compare-and-set explanation addresses conflicting local updates, but the reader still needs to know whether the remote submission occurs before or after the winning transition. Two workers can both submit before one loses the checkpoint update.
- “One worker wins; the other reloads and reevaluates.” Wins what, precisely: permission to attempt execution, or recording its result? That distinction determines whether this fixes duplicate submissions.

## Missing for me
- A short sequence showing claim/checkpoint, remote operation using the retained identity, and receipt checkpoint, including a crash between each step.
- One authenticated resume request showing how a returning browser finds the workflow after its old session has disappeared.

## Top 3 edits (ranked)
1. State explicitly that compare-and-set protects checkpoint transitions, not remote side effects; show where execution sits relative to the winning transition and shared operation identity.
2. Add a minimal resume flow keyed by authenticated principal and workflow ID, with permission checked on lookup.
3. Put one durable SQL conditional-update example beside the in-memory code so the Monday implementation is obvious.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
