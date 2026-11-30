## Editor Review — ch08.09-guardrails-for-extraction-validation/draft.md (Post mode)

### Verdict

**ship** (to persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in place in `draft.md` (below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is a single-reader trace.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| extractor | L8 | L8 by action ("reads it and emits"), L16 formally (extraction) | fine: the hook shows what it does |
| proposal | L12 | L12 ("a candidate statement nobody has checked yet") | fixed (was used before explained; section heading L14 relied on it) |
| knowledge graph / statement / relation | L16 | L16 ("statements that connect two entities through a named relation") | fixed (relation was implicit) |
| retrieval | L16 | L16 | explained at introduction |
| promotion | L18 | L18 | explained at introduction |
| validation contract | L20 | L20 (list of what validation can and cannot establish) | explained at introduction |
| calibrated | L28 | L28 | explained at introduction |
| consequence | L30 | L30 (by example) | explained at introduction |
| gate | L34 | L34 ("each one answering a single question") | explained at introduction |
| predicate / endpoint | L36–37 | — | fixed (two names for one thing: now "relation" and "the two entities it connects" throughout prose and Guidelines; `renews_with` stays as code) |
| span | L38 | L38 | explained at introduction |
| tenant | L39 | L39 | explained at introduction |
| quarantine | L41 (and the diagram) | L41 | fixed (was first explained at L79, after the diagram used it) |
| companion example, `Catalog`, `Proposal`, `Record` | L51–53 | L51 (what it does, no model), names readable in context | fine |
| entailment check | L73 | L73 | explained at introduction |
| decision record | L77 | L77 | explained at introduction |
| contract version | L77 | — | fixed (now "the version of the rules it was checked against") |
| RAGAS, DeepEval | L81 | L81, linked, framed as optional tools the reader may already use | fine |

Introduction order: failing example → series bridge + proposal → knowledge graph / extraction / retrieval → promotion → what validation can prove → why one confidence threshold fails (calibration, consequence) → six gates (span, tenant, quarantine) → diagram → code → decision record → testing and metrics → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L12/L14: "proposal" carried the section title before it was explained. L12 now defines it as a candidate statement nobody has checked yet.
2. [cohesion, fixed] L36–37, L88–89: "predicate" and "endpoint" were used alongside "relation" and "entities" for the same things. Prose and Guidelines now use relation/entities only.
3. [cohesion, fixed] L41/L43/L79: the diagram and gate 6 used "quarantine" before L79 explained it. The definition moved to gate 6.
4. [cohesion, fixed] L77: "contract versions" relied on an internal term. Reworded as the version of the rules the proposal was checked against.
5. [flow, fixed] L26: "The ticket above scored 0.97" attributed the extractor's score to the document. Now "The Acme statement scored 0.97."
6. [cohesion, note for Astra] L12: the bridge paraphrases the previous module (ch08.08, method per field) because its draft did not exist when this one was written. Once `ch08.08-knowledge-extraction-methods/post.md` exists, quote its title in the bridge and make sure its hook isn't also a negation example.
7. [evidence, note] The post has no numbers beyond the invented example's scores (0.97, 0.99, 0.62), which are labelled invented. All claims (validation is not truth, confidence is not calibrated by default, consequence-based promotion, authoritative-source requirement, decision-record fields, counterexample list, metrics) are in the module. "A fact missing from the graph is not evidence that it is false" is the module's open-world correction in plain words. RAGAS/DeepEval appear in the module; the post drops the module's internal "curriculum" framing and keeps them as an analogy.

### Neighbor check

- Previous (ch08.08, Knowledge Extraction Methods): bridged at L12 without depending on it; different hook (method choice vs. a negated false claim).
- Next (ch08.10, Multilingual Extraction Is an Evaluation Problem): the close points to aggregate scores hiding a failing language, which matches its outline.

### Code

- 15-line excerpt matches `book/examples/ch08.09-guardrails-for-extraction-validation/main.go` verbatim.
- `gofmt -l .` clean, `go vet .`, `go test .` (11 cases), `go run .` all pass. The run output matches what L71 claims (accept / reject at source / reject at authority / review at promotion).
- The README and L73 state the keyword negation check's limits.

### What's working

- The hook is a concrete, well-formed false claim that a schema check passes, which is exactly the post's argument.
- The narrow "what validation proves" contract appears early and the close returns to it.
- Each guideline is testable and traces to a gate the code implements.

### Next step

Persona reviews (step 5).
