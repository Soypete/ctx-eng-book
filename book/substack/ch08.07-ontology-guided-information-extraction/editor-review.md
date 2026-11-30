## Editor Review — book/substack/ch08.07-ontology-guided-information-extraction/post.md (Post mode, Phase 3)

### Verdict
ship. No open cohesion findings; nothing needed fixing in `post.md`.

Cold read: the editor's own read plus `python3 .claude/skills/editor/scripts/term_trace.py post.md`. Astra had no Miriah's notes to apply (all three `## Miriah's notes` sections are empty; author OK'd the rewrite without notes).

### Concept trace (post.md)
| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph | L9 ("the company's graph of who works with whom") | L9 gloss, L19 definition | ok |
| extraction model / information extraction | L9 | L9 (plain words), L19 definition | ok |
| schema | L11 | L11 ("its rules for permitted types and relationships") | ok |
| ontology | L13 | L13 gloss | ok |
| candidate | L19 | L19 | ok |
| domain / range | L21 | L21 | ok |
| extraction contract | L29 | L29 | ok |
| companion Go example, `Compile`, `Contract` | L31 | L31 | ok |
| source span / provenance | L40 | L40 | ok (new in rewrite; defined in place) |
| `unknown` / `ambiguous` / `out_of_scope` | L41 | L41 | ok |
| `Negated` | L43 | L43, L69 | ok |
| accept / review / quarantine, promotion decision, `Decide` | L47 | L47 | ok; defined before the diagram |
| `c`, `x` | L49 | L49 | ok |
| entity resolution / source entailment | L75 | L75 | ok; defined before the diagram node that names them |
| review yield | L97 | L97 | ok |
| conventional language-processing library | L97 | L97 (described in place; spaCy not named or linked) | ok |

### Findings (most severe first)
1. [evidence] L95: "guidance costs prompt space, contract maintenance, and review time" is stated as an engineering argument, not a result, and the post says so. Keep.
2. [evidence] L71, L81, L85: the rewrite adds explicit limits of the example (no occurrence location, no end-dating, no backfill policy, no persistent queue). These are statements about what the code does not do, not new claims about the world; consistent with `main.go`.
3. [voice] L43 and L71 both use "Don't mistake / doesn't prove" hedges about the example; slightly repetitive but each guards a different overreading. No change.

### Phase 3 checklist
- Front matter (title, subtitle, module, mood, scheduled): present. Title matches `thumbnail.html`.
- Length: 1,504 words (900–1,600). Stands alone; no chapter references.
- Diagram: absolute raw GitHub image link with caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` tracked and unchanged by Astra.
- Code excerpt: 13 lines, verbatim from `book/examples/ch08.07-ontology-guided-information-extraction/main.go` L80–L92; gofmt clean, `go vet` and `go test -count=1` pass; `go.mod` present. Post links to the folder.
- `## Guidelines`: 6 imperative, testable rules, each traceable to a section.
- Links: all absolute. No numbers or citations; concepts (entailment, provenance, temporal context, migration, review yield, entity resolution, `out_of_scope`) all appear in the module.
- `git status`: only `post.md` (new) and `astra-summary.md` changed.
- `scripts/substack_draft.py --dry-run`: succeeds, 40 body nodes, cover `thumbnail.png`.

### Cohesion with neighbors
- Previous: L15 bridges from ch08.06 (does the graph contain the properties a task needs) in one sentence without depending on it.
- Next: L110 points to ch08.08 extraction-method selection, "as an experiment rather than a default".

### What's working
- The negated `reports_to` and the novel `mentors` carry the whole post and both reappear in the tests and Guidelines.
- The rewrite is more honest about the example's limits than the draft was.

---

## Earlier pass — draft.md (Phase 1)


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
