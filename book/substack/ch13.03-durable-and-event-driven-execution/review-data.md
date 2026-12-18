# Data engineer review — Restarting Is Not Recovering

**Would I finish it?** yes — this is the outbox, offset-commit, and late-data reasoning I already use in pipelines, applied to agents. It reads as written by someone who has been paged for a duplicate.
**Would I share it?** yes — with the platform/streaming team that will be asked to host "the agent's state."

## What lands
- "durability is not saving the conversation." The transcript-vs-checkpoint split is the same as raw logs vs. a state table, and it's the right call.
- The crash test "after the commit but before the queue was acknowledged" is the offset-commit problem from Kafka consumers. Including it tells me the author knows how data moves.
- "compensation is another fallible business action, not a rollback" is correct and rarely said.
- `Replay` takes no mailer. Good. That's how a backfill should be built.

## Where I got lost or rolled my eyes
- "each conversation records the last message it applied, and the commit only succeeds if that version hasn't moved." Where does "older" come from? If it's arrival time or a worker clock, the check fails exactly when it matters. You need a source-assigned sequence number or event time from the upstream system. Say which one.
- "A **transactional outbox** ... keeps you from committing one without the other." It's named, then the code does `w.Store.save(cp)` and calls `Send` directly. No outbox. Either show where the outbox row would go or say the example skips it.
- "a link from each event to every effect it caused." That's lineage, and it's the part I'd own. Is it a column on the checkpoint, a separate effects table, or the transition log? Listing it as one obligation among several undersells it.
- "If it says no do you send again." `Accepted` returning false could just mean the provider hasn't caught up yet. Resending under the same key is still safe, but only if the provider dedupes on the key. Spell that out.

## Missing for me
- A table sketch for the checkpoint and the effects/dedup records (columns, keys, the version column). Five bullets of prose make me guess at the schema.
- What happens to in-flight checkpoints when the "workflow definition version" changes. That's a schema-evolution question, and the post raises it without answering it.
- Retention: how long do dedup records and the transition log live, and does replay break once they're compacted?

## Top 3 edits (ranked)
1. Name the ordering source. Per-conversation version checks need a sequence number assigned upstream, not arrival order. Add one sentence and one test note.
2. Resolve the outbox mismatch: show the outbox write in the snippet or say plainly that the in-memory store stands in for it.
3. Add a small checkpoint/effects schema (even a 6-row table) so a data platform owner can see what they're being asked to store, key, and retain.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
