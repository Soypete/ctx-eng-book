# Full-stack engineer review — Restarting Is Not Recovering

**Would I finish it?** yes. The double-refund-email opening happened to me with a Stripe webhook, and the post sticks with that failure all the way to the tests.
**Would I share it?** yes, with the backend folks on my team who own our queue workers and the "AI reply" feature.

## What lands
- "durability is not saving the conversation." That's the mistake we made: we persist `messages[]` to Postgres and call it done.
- Giving the ambiguous outcome its own state is the idea I'll steal on Monday. "Treating it as a failure and retrying is how the customer got two emails. Treating it as success is how a customer gets zero." That sentence covers the whole problem.
- The diagram works. I stopped on it, and the caption tells me what to look at.
- The three crash points in the tests, plus "Count effects, not error messages," give me a test plan I can copy.

## Where I got lost or rolled my eyes
- "the fake provider's `Accepted` lookup is exactly the capability you need to confirm your real provider offers." The whole design depends on this, and it's buried in the last paragraph of the code section. Most email APIs I've used (SES, SMTP relays) have no idempotency-key lookup at all. Tell me that up front, and tell me what to do instead: the operator queue, or my own dedupe table keyed by message ID.
- "A transaction can update the run and its pending work atomically. A **transactional outbox**... A **saga**..." Three patterns in one paragraph with no code. This is where I'd want Postgres, and the paragraph doesn't land.
- "per-conversation ordering with a version check before sending." Version of what? How do I know which message is "older": a client timestamp, a DB sequence, the queue offset? The refund example is great, but the mechanism behind it is vague.
- The replay section is the most theoretical part and the least useful to me. I'd cut it to two sentences.

## Missing for me
- The commit as SQL: `UPDATE conversations SET last_applied = $2, version = version + 1 WHERE id = $1 AND version = $3`, plus the outbox `INSERT` in the same transaction. Ten lines would make it real.
- In the snippet: where `IdempotencyKey` comes from (a hash of run + step? the event ID?) and what happens when `save` fails. The error is ignored.
- One line on how this maps to a tool I might already run (Temporal, a BullMQ job, a Postgres-backed queue).

## Top 3 edits (ranked)
1. Move the warning that the provider must support an `Accepted` lookup up into the crash-window section, and give the fallback for providers that can't answer.
2. Replace the mechanisms paragraph with a short SQL version of the outbox plus the version-checked commit.
3. Say what "older" means in the ordering section (which field sets the order) and how the version check rejects it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
