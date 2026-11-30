# Full-stack engineer review: The Model Proposes. The Harness Commits.

**Would I finish it?** yes. It reads like a code review of my own agent feature, and the `transition()` function is something I could paste in this week.
**Would I share it?** yes, with the backend lead who just wired our "AI assistant" to call internal endpoints straight from the model's tool calls.

## What lands
- "A prompt is a request, not an invariant." That one line is the whole post for me, and it will win arguments in design review.
- The bullet list under "Put enforcement outside the model" is a checklist I can map onto middleware I already run: auth, schema validation, timeouts, idempotency.
- The diagram caption ("only the check has an arrow into COMPLETE") makes the point in one look.
- The tests that reject a smuggled `evidence_verified: true` and an unknown `published` state are the attacks I'd actually worry about.

## Where I got lost or rolled my eyes
- "It is what lets a probabilistic proposal participate in a deterministic system without becoming one." That sounds good and tells me nothing. The checklist right after it already makes the point.
- "`ALLOWED` is a table mapping each state to the states it may move to." You describe it but don't show it. Then "the run goes back to `EXECUTING` to refetch" depends on a `VALIDATING -> EXECUTING` edge I have to take on trust.
- "two flags that only trusted code sets: ... `approved` (set from an approval record)." Who writes that record? An admin UI, a Slack button, a second service? For my app, approval is a real endpoint with real auth, and the post skips it.
- "A real system would write the transition and an outbox event in one database transaction." This is the part I'd build on Monday, and it gets one sentence.
- The opening says "That failure is invented" right after a strong first line. It lets the air out.

## Missing for me
- The glue: model JSON in, parse against a schema, map to a `Phase`, call `transition()`, and handle each exception. Ten lines would do it. Right now I can see the gate but not the request that hits it.
- The Postgres version of optimistic concurrency: `UPDATE runs SET phase=$1, version=version+1 WHERE id=$2 AND version=$3`, checking the row count. That is how most readers will actually implement it.
- What the user sees when a transition is rejected. A spinner? A "needs review" status? The post never says what the product does with the rejected path.

## Top 3 edits (ranked)
1. Add the proposal handler next to `transition()`: model output, then schema parse, then transition, then the response for each exception type. Show the `ALLOWED` dict inline so the refetch loop can be checked.
2. Turn the persistence paragraph into a short SQL snippet: the versioned `UPDATE` plus the outbox insert in one transaction. That bridges the toy to my service.
3. Cut the "probabilistic proposal ... deterministic system" sentence and say in one line who sets `approved` and through what authenticated path.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
