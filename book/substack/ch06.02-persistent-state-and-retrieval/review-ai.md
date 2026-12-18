# AI engineer review — Your Search Index Is Not the Source of Truth

**Would I finish it?** yes — the stale-index walkthrough states both the safety gain and the recall cost.
**Would I share it?** yes — with RAG engineers implementing correction and revocation.

## What lands
- “That design chooses temporary absence over stale output.” This is an honest and consequential tradeoff, rather than an implied guarantee of complete retrieval.
- Returning canonical bodies and checking versions makes the distinction between discovery and eligibility tangible.

## Where I got lost or rolled my eyes
- “Measure acceptance and rejection on writes, index lag, stale-result exclusions, authorized retrieval coverage, and deletion propagation.” These measures lack definitions. Authorized retrieval coverage especially needs a relevance denominator; counting surviving candidates cannot reveal eligible records never returned by the stale index.
- “Apply authorization during candidate generation.” The prose presents trusted tenant/user scope as the generation check, but the example applies current `allowed` status only in the join. Distinguish coarse scope filtering from current record authorization, especially for a remote index with stale ACL metadata.

## Missing for me
- An example result envelope distinguishing genuinely no matches from no eligible matches because all candidates were stale.
- A deterministic freshness/coverage fallback for a required policy lookup, including what triggers it when candidate generation misses the record entirely.

## Top 3 edits (ranked)
1. Show how stale exclusions become an observable retrieval outcome and when the caller falls back or pauses.
2. Define authorized retrieval coverage against a known eligible, relevant fixture set, including newly created records absent from the index.
3. Clarify which authorization checks occur before candidate generation and which require current canonical state afterward.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
