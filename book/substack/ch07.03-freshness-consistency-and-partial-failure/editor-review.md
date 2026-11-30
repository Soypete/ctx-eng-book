## Editor Review — book/substack/ch07.03-freshness-consistency-and-partial-failure/draft.md (Post mode)

### Verdict
ship (for persona review). Cohesion findings from the first pass were fixed in the draft; remaining items are minor.

Cold read: no subagent was available in this run, so the trace below is the editor's own read plus `term-trace.txt` (helper output, regenerated after fixes). A cold-read pass is worth doing before Phase 3.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| authority | L10 | L10, same sentence ("the one system that owns that fact") | ok (fixed: was first defined at the consistency section, after the diagram caption used it) |
| context | L12 | L12 | ok |
| context assembly pipeline | L12 | L12 | ok |
| retrieval plan | L12 | L12 ("a list of lookups, each marked required or optional") | ok (fixed: L93 used "retrieval plan" with no setup) |
| manifest | L12 | L12 | ok |
| partial failure | L14 | L14 ("some lookups worked, some didn't") | ok (fixed: was never defined in plain words) |
| event / effective / version / indexed / retrieval time | L22–26 | L22–26 | ok |
| freshness policy | L30 | L30 | ok |
| required / optional input | L12 | L30 | ok; L12 names them, L30 defines them before the diagram relies on them (fixed) |
| degrade / graceful degradation | L30 | L30, expanded L57 | ok (fixed: diagram caption used "degrade" before any definition) |
| strong / eventual consistency | L38 | not defined | ok for the audience (common distributed-systems vocabulary) |
| version token | L40 | in context ("detect a change between approval and commit") | ok |
| outcomes `empty`…`conflict` | L48–55 | table, same lines | ok |
| deadline (one assembly deadline) | L53 (table) | L59–61 | minor: table uses "the deadline" generically before the section; reads fine |
| companion Go example, `authority`, `res` | L69 | L69 | ok |
| incorrect proceed decisions | L95 | L95 | ok |
| hydration coverage | L106 | L106 ("a metric I'm proposing…") | ok; keeps the outline's "proposed metric" qualification for the next post |

Introduction order this piece needs: failure scene → authority → context / pipeline / plan / manifest → partial failure → the five times → freshness policy → required/optional/degrade → diagram → consistency per task → outcome table → one deadline → authority-based conflict resolution + code → measuring wrong proceeds → guidelines → bridge.

### Findings (most severe first)
1. [cohesion] L32–34 (diagram alt + caption): "authority," "degrade," and "required" were used before they were explained. → Fixed: authority defined in the hook (L10); required/optional/degrading defined at L30 just before the diagram. → done in draft.
2. [cohesion] L93: "retrieval plan" appeared only in the closing section. → Fixed: introduced in the L12 bridge as part of the pipeline definition. → done in draft.
3. [cohesion] L14: "partial failure" was a load-bearing term with no plain definition until a table four sections later. → Fixed with a parenthetical at L14. → done in draft.
4. [altitude] Length: ~1,470 words of prose (≈1,670 with code, table, and guidelines), at the top of the 900–1,600 range and longer than recent posts (~1,200). Trimmed the "several pasts," consistency, and retry sections in this pass. If Astra needs room for Miriah's notes, the consistency section's list of strategies (L40) is the first candidate to compress. → Astra.
5. [evidence] All numbers are times inside the invented scenario; no unsupported statistics. The module's curriculum anchors (`09_Agent_Evals`, `22_Observability`) are internal references and were deliberately left out; L95's "plant a stale cache… run the same task repeatedly" carries their substance without naming them. → none.
6. [voice] L10 and L38 are a little explanatory; the hook and "you've made the model the authority for entitlements" (L67) carry the voice. Keep the latter. → Astra may sharpen.

### Cohesion with neighbors
- Series: named at L12 with link.
- Bridge from previous post (ch07.02, context assembly pipelines): one sentence at L12 that defines the pipeline and manifest without depending on that post. The hook is a stale-cache entitlement scene, distinct from ch07.01's empty-vs-failed hook and ch07.02's concatenation framing (ch07.02 draft did not exist at time of writing; checked against its outline and module).
- Bridge to next (ch07.04, hydration coverage): L106, with "a metric I'm proposing" preserving the outline's evidence status.

### What's working
- The hook is concrete and returns at L65 ("Back to the opening"), so the code excerpt pays off the scene.
- The code excerpt (13 lines) matches `book/examples/ch07.03-freshness-consistency-and-partial-failure/main.go` exactly; comments explain *why*.
- Guidelines are imperative and each maps to a test in the example.

### Next step
Persona reviews (step 5) on the current draft.
