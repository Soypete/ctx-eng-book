# AI engineer review — A Failed Notification Is Not a Failed Transfer

**Would I finish it?** yes — the distinction between observed failure and committed effects is precise and useful.
**Would I share it?** yes — with engineers evaluating agent recovery logic.

## What lands
- “Local storage alone cannot make two services commit atomically.” This correctly limits what the example proves.
- Binding approval to recipient and amount makes the workflow contract materially stronger than a generic retry loop.

## Where I got lost or rolled my eyes
- “Notification has a separate retry policy.” The same unknown-outcome problem applies here: notification delivery can succeed before its response times out. The excerpt retries without showing a notification operation identity or stating whether duplicate messages are acceptable. Separating retries protects the transfer, but does not settle notification semantics.
- “A terminal state ends automatic execution for this workflow.” This isolated definition arrives before the article identifies how reconciliation differs from permanent failure.

## Missing for me
- A small failure matrix: transfer timeout, notification timeout after delivery, exhausted reconciliation budget, and the permitted next action for each.
- One explicit model-facing observation after partial success, so we see how the host prevents the assistant from reporting the entire task as failed.

## Top 3 edits (ranked)
1. Specify notification delivery guarantees and either retain a separate operation identity or explicitly accept duplicate delivery.
2. Show the structured partial-success result returned to the model and the corresponding user-visible statement.
3. Distinguish unresolved reconciliation from confirmed permanent failure when listing terminal states.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
