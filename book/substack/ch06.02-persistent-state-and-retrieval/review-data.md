# Data engineer review — Your Search Index Is Not the Source of Truth

**Would I finish it?** yes — this is a useful account of serving current truth through an eventually updated representation.
**Would I share it?** yes — with search and data platform owners negotiating retrieval guarantees.

## What lands
- The explicit tradeoff between excluding stale candidates and losing coverage is excellent.
- Authority being specific to a fact avoids the simplistic claim that one database owns all truth.
- Deletion, revocation, and rebuild belong in the same lifecycle test; the draft gets that right.

## Where I got lost or rolled my eyes
- “Give it a version and a rebuild path.” Which version? The query checks source-record versions, while an extraction bug requires a transformation version. A rebuilt artifact can reflect the same source revision but different extraction logic. The draft mentions both concerns without separating their identifiers.
- “Measure acceptance and rejection on writes, index lag, stale-result exclusions, authorized retrieval coverage, and deletion propagation.” This is a monitoring wish list until lag has a clock and coverage has an expected population. I cannot measure semantic retrieval completeness merely by counting accepted candidates.

## Missing for me
- A small derivation record with source revision, transform version, indexed-at time, and deletion marker; plus a rebuild rule that prevents a delayed old event from recreating deleted content.

## Top 3 edits (ranked)
1. Separate source version, transformation version, and index generation; explain which comparison protects which invariant.
2. Show an out-of-order update/delete/replay sequence and how a tombstone or durable version check prevents resurrection during rebuild.
3. Define one actionable freshness metric and explain how authorized coverage is evaluated against a known fixture or task-specific expected set rather than inferred from live search counts.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
