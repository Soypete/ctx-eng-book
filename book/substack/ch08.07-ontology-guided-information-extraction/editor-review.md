## Editor Review — book/substack/ch08.07-ontology-guided-information-extraction/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; no open cohesion findings)

Cold read: no subagent tool was available in this run, so the trace below is the editor's own read plus `term-trace.txt` (`python3 .claude/skills/editor/scripts/term_trace.py`). A cold-read pass is worth doing before Astra.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph | L8 ("the company's graph of who works with whom") | L8 gloss, L18 definition | ok (fixed: hook said "the knowledge graph" with no gloss) |
| extraction model / information extraction | L8 | L8 (plain words), L18 definition | ok (fixed: "extractor" and "extraction model" were two names; now one) |
| schema | L10 | L10 ("the graph's schema"), L18 | ok |
| ontology | L12 | L12 gloss ("the formal schema behind the graph"), L18 definition | ok (fixed: used at L12 before the L18 definition) |
| domain / range | L20 | L20 | ok |
| candidate | L24 | L24 | ok (fixed: was used from the code section on without definition) |
| extraction contract | L34 | L34 | ok |
| source span | L38 | L38 | ok |
| `unknown` / `ambiguous` / `out_of_scope` | L39 | L39 ("allowed to say 'I can't tell'") | ok |
| companion Go example | L46 | L46 (invented ontology, hard-coded candidates, no model call) | ok |
| accept / review / quarantine | L46 | L46 | ok |
| promotion decision | L46 | L46 | ok (fixed: diagram used it before any explanation) |
| `Decide`, `c`, `x` | L46 | L46 | ok |
| entity resolution | L68 | L68 | ok |
| source entailment | L68 | L68 | ok (fixed: diagram moved after L68 so its "identity and entailment review" node is already explained) |
| schema drift | L78 | L78 (in context) | ok |
| spaCy | L82 | L82 ("a conventional language-processing library", linked) | ok |
| "the curriculum's GraphRAG notebook" (module) | — | — | removed: internal reference; kept as a described experiment |

Introduction order this piece needs: knowledge graph → ontology/schema → extraction → domain/range → candidate → extraction contract (span, qualifiers, abstain outcomes, version) → outcomes and promotion decision → entity resolution and entailment → diagram → novelty as governed change → baseline measurement → guidelines.

### Findings (most severe first)
1. [cohesion] L8–L12 (fixed): hook used "knowledge graph", "schema", and "ontology" before the L18 definitions → added short glosses in the hook so the opening still reads fast.
2. [cohesion] L70 (fixed): diagram appeared before "promotion decision", "entity resolution", and "entailment" were explained → moved the diagram to the end of "Guidance is not validation" and named the promotion decision at L46.
3. [cohesion] L8/L76/L78 (fixed): "extractor" and "extraction model" for the same thing → one name.
4. [cohesion] L24 (fixed): "candidate" used as a term of art without definition → defined at L24.
5. [evidence] L10 (fixed): draft claimed the author had seen both failures on real documents; not in the module → removed; the scenario is labeled invented.
6. [argument] L95 (fixed): closing pointer said extraction choice is "rarely just use the model", which edges toward the ranking the next module deliberately removed → reworded to "an experiment rather than a default".
7. [voice] L68/L72 (fixed): two consecutive paragraphs opened with "Notice" → L68 reworded.
8. [evidence] L82: "costs prompt space, contract maintenance, and review time" is the author's argument, not a measured finding; it is worded as argument. Keep it that way in the rewrite.

### Cohesion with neighbors
- Series and bridge: L14 names the series and bridges from the previous post (property completeness: does the graph have what a task needs) in one sentence without depending on it. The previous post's hook (an `Assignment` without a due date) is not reused.
- Next: L95 points to extraction-method selection (ch08.08) field by field.

### What's working
- The opening example carries the whole post: the negated `reports_to` is the reason entailment review exists, and `mentors` is the reason novelty routing exists; both reappear in the tests.
- The code excerpt (13 lines) matches `book/examples/ch08.07-ontology-guided-information-extraction/main.go` verbatim and stays honest about what "accept" means.
- Guidelines each trace to a section and each is testable.

### Next step
Persona reviews (step 5) on the current draft.
