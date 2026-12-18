# Data engineer review — Pipe Envelopes, Not Prose

**Would I finish it?** yes — the opening is the stale-dimension bug I've debugged a dozen times, just with a model at the end.
**Would I share it?** yes — with the platform team that owns our data contracts, as the case for treating LLM context as a contracted consumer.

## What lands
- "The pipeline can only enforce the distinctions it still has." That's the best one-line argument for data contracts I've read in a while.
- Typed errors over empty results. "A stage that times out returns an envelope that says so, not an empty string the next stage reads as 'nothing found'" is the null-vs-zero-rows problem, and it's right.
- Keeping `lookup` / `search` / `traverse` / `subscribe` distinct because they differ in consistency. Snapshot reads and streams really aren't the same thing.

## Where I got lost or rolled my eyes
- "Which source, which owner, which version." The JSON has `source` but no owner and no source version. So the example skips half of the provenance the post just defined. I'd want `source_version` or a snapshot ID in there.
- "That was true until yesterday, when the refund policy changed." But `expires_at` is 2026-08-06, months out. Policy changes don't wait for a TTL. Who set that expiry, and what happens when the source changes before it? Freshness here needs a version check against the source, not just a clock.
- `it.Schema != "context-item/v2"` with "reject schema skew, don't guess." Any warehouse person will flinch at that. A hard reject on every version bump means every producer and consumer has to deploy in lockstep. Where's backward compatibility, a registry, or a deprecation window?
- "replay a request from its recorded envelopes and get the same context." You only get that if the envelopes hold the payloads, or point to immutable snapshots. Otherwise you're replaying against data that has changed since.

## Missing for me
- One sentence on schema evolution: what counts as a compatible change, and who owns the `context-item` schema.
- What happens to the metadata at "final assembly." Does the model see `expires_at`, or does it get stripped there? That handoff is where I'd expect the next bug.
- Cost: storing envelopes for every request to support replay and audit is a retention and storage decision. Say so.

## Top 3 edits (ranked)
1. Make the freshness story fit the opening. Add a `source_version`/snapshot field and show that the policy change is caught by a version mismatch, not just by a TTL that happened to be set. Otherwise the example doesn't match the bug it opens with.
2. Soften "reject schema skew" with one line on compatible evolution (for example, accept minor versions and reject major ones), so it doesn't read as lockstep deploys.
3. Qualify the replay claim: it needs immutable payloads or snapshot references in the envelope.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
