# Data engineer review — A Failed Notification Is Not a Failed Transfer

**Would I finish it?** yes — the distinction between a committed effect and a failed downstream step maps directly to pipeline recovery.
**Would I share it?** yes — with platform engineers designing resumable jobs and agent execution records.

## What lands
- “Local storage alone cannot make two services commit atomically.” This is the right limit to state around the in-memory example.
- Separate receipts, operation identities, and protected payload references give the data platform something concrete to retain.

## Where I got lost or rolled my eyes
- “The host should retain the key with the approved operation, rather than ask the model to invent a new one on each retry.” Retain when? Persisting the identity after dispatch leaves the crucial crash window open. The later durability caveat identifies the problem but never specifies the write-before-dispatch ordering.
- “I would log the failed stage, operation identity, attempt, resulting state, and service receipt reference.” This lacks a workflow identifier and event ordering; multiple notifications or parallel attempts could be difficult to reconstruct.

## Missing for me
- A tiny durable record and recovery sequence: persist approved payload/version and operation identity, dispatch, reconcile unknown outcomes, persist receipt. Include what happens when the remote service's idempotency retention expires.

## Top 3 edits (ranked)
1. Show exactly when the operation identity is durably committed relative to the external call, including the crash between those steps.
2. Add workflow ID, event ID/sequence, and timestamps to the proposed trace contract so retries remain reconstructable.
3. Explain what ends reconciliation eligibility when the remote service no longer recognizes the operation key; do not let an expired key silently become a new effect.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
