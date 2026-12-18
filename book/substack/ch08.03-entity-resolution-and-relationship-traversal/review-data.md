# Data engineer review — The Right Edge to the Wrong Customer

**Would I finish it?** yes — the roommate-merge opening is a bug I've personally shipped in an MDM job, and the assertion-table idea maps to tables I already own.
**Would I share it?** yes — with the team that runs our customer identity / golden-record pipeline, and with whoever is building the support bot on top of it.

## What lands
- "Don't overwrite source records into one merged row." This is the survivorship-vs-crosswalk argument, and it's right. A link table with method, evidence, policy version, and status is something I can model in dbt tomorrow.
- "Billing can stay authoritative for plan state while the CRM stays authoritative for contact preferences." Per-attribute authority is the part most MDM writeups skip.
- "Record what you pruned" plus the `excluded` slice in the code. That's lineage for a query, and it's what I'd want when someone files "the bot didn't know about my order."
- The test list in "Break it on purpose" (shared inboxes, reused identifiers, renamed companies) reads like someone who has looked at real customer tables.

## Where I got lost or rolled my eyes
- "If the policy changes, you replay it." Replay against what? Source records as they are today, or as they were when the link was made? If billing rewrote an email last week, a replay gives a different answer. Without snapshotting the evidence, or at least saying which, this sentence promises more than it delivers.
- "If the link was wrong, you revoke the assertion." Fine for the graph. But the bad merge already fed context, and maybe cached answers, embeddings, or a downstream table. Nothing here says how a revocation propagates, or how long stale merged context stays around.
- "Authorization has to happen *during* expansion." I agree, but a per-node tenant check on every hop at warehouse scale costs money and latency. One line on where that policy lives (in the graph store, a sidecar, or pushed down into the query) would show you've thought about the cost.

## Missing for me
- The actual shape of the assertion record: a small schema (`source_record_id, entity_id, method, evidence_ref, policy_version, status, valid_from/valid_to`). It's the most reusable artifact in the post and it's only described in prose.
- Freshness. "Time filters" gets one bullet, but stale edges (a carrier relationship that ended in March) are the most common failure in my world, and they belong in the evidence-tier discussion too.
- Where resolution runs: a batch job, streaming, or at query time. That changes everything about what "review queue" costs me.

## Top 3 edits (ranked)
1. Show the assertion record as a small schema or struct, with temporal validity columns, right after the paragraph that introduces it.
2. Add two sentences on revocation and replay semantics: what evidence is snapshotted, and how a revoked link invalidates context or caches built from it.
3. Give freshness its own line in the traversal plan and the test set ("stale relationship" is listed once; say how you'd detect it, such as edge `valid_to` or source `updated_at`).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
