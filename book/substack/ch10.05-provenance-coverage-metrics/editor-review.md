## Editor Review — book/substack/ch10.05-provenance-coverage-metrics/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; no open cohesion findings)

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| context item | L16 | L16, same sentence | ok |
| provenance | L16 | L16 | ok |
| lineage | L16 | L16 | ok |
| replay | L18 | L18 (fixed: was first explained at L105) | fixed |
| knowledge graph / graph path | L16 | L16 ("a path through a knowledge graph"); audience vocabulary | ok |
| provenance contract | L27 | L27 | ok |
| confidence score | L27 | L27, "items that represent uncertainty" | ok |
| item / field coverage | L35 | L37–38 formulas | ok |
| graph adapter | L52 | was never explained before use (fixed: reworded to "the code that fetches graph paths") | fixed |
| assembly | L56 | L56 | ok |
| assembly manifest | L56 | L56 | ok |
| role (background / evidence / action) | L58 | L58 (fixed: previously appeared only in the code excerpt) | fixed |
| release gate | L60 caption | was used in caption before definition (fixed: caption reworded; defined at L85) | fixed |
| gate | L64 | L64 (fixed: added a one-sentence definition) | fixed |
| the example / companion Go example | L42 | L42, linked with what it runs | ok |
| adapter | L85 | L85 | ok |
| claim-support coverage | L93 | L93 | ok |
| agent | L120 | L120 (fixed: added "a model that calls tools in a loop") | fixed |

Introduction order this piece needs: context item → provenance/lineage → why a citation is not lineage (per-type evidence) → provenance contract → item and field coverage → assembly and manifest → role → gate → adapter and release gate → claim-support coverage as a separate metric → lifecycle tests.

Cold read: no subagent tool was available in this run, so the trace above is from my own read plus `term-trace.txt`. Worth a cold read before Astra if time permits.

### Findings (most severe first)
1. [cohesion] L52 (fixed): "graph adapter" used 33 lines before "adapter" is defined → reworded to plain words.
2. [cohesion] L58–64 (fixed): the item's role and the word "gate" appeared first in the code excerpt → introduced both in prose before the excerpt.
3. [cohesion] L18 (fixed): "replay" used in the problem statement but explained only in the test list → inline gloss at first use.
4. [cohesion] L120 (fixed): "agent" in the bridge to the next post was never defined → one-clause definition.
5. [evidence] L85 (fixed): "Provenance usually breaks when someone changes an adapter" read as an empirical finding; the module only says to track regressions by adapter and transformation version → reworded as the reason to segment, not a frequency claim.
6. [evidence] minor, open: the opening is an invented deletion scenario and says so (L10). The 6/6 vs 2/6 numbers are the companion example's own output, not field data; the post presents them that way. Keep it that way in the rewrite.
7. [cohesion with neighbors] ok: L12 bridges from ch10.04 (access is not permission for every use; derivations need lineage) without depending on it, and uses a different hook (deletion of a record, not the address-reuse example). L120 points to ch11.01 (authorization as the boundary on use and action).

### What's working
- One argument throughout: a citation is a pointer, a contract makes lineage measurable, and the metric has hard limits.
- The 6/6 vs 2/6 output block makes "averages hide gaps" concrete in five lines.
- The "What this metric does not tell you" section keeps the module's boundary discipline without stacking hedges.
- Guidelines are imperative and each maps to a section (contract, field coverage, confidence, manifest, consequence, claim support, deletion).

### Next step
Run the three persona reviews on the fixed draft.
