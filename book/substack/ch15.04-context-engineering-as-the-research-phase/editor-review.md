## Editor Review — ch15.04-context-engineering-as-the-research-phase/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion findings and one flow finding were fixed in the draft (below). No open cohesion, argument, or evidence findings.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after the fixes. No subagent was available for the cold read, so the manual trace read the draft top to bottom as a reader who has not seen the book.

| term | first use | explained at | status |
|---|---|---|---|
| fine-tune | L8 | L8 ("trains it further on its own examples") | fixed (was never explained) |
| base model | L8 | context ("a better base model ships") | common enough for the audience |
| distilled / specialized models | L12 | L12 ("smaller models trained to imitate a larger one") | fixed (was never explained; "students" dropped) |
| context engineering | L12 (link text) | L16 | explained at first real use |
| Lexicon / Semantics / Pragmatics | L18–20 | L18–20 | explained at introduction |
| provenance | L18 | L18 ("where each value came from") | explained at introduction |
| orchestration | L22 | L22 | explained at introduction |
| boundary | L22 | L22 ("a place where the system, not the model, decides what gets through") | fixed (was used at L28, L38, code, and the heading at L58 without definition) |
| evaluator | L26 | L26 | explained at introduction |
| ablation / held-out | L28 | L28 | explained at introduction |
| tool | L28 | L28 ("an application operation the model can ask to call") | fixed (was never explained) |
| evidence packet | L32 | L32 | explained at introduction |
| companion example, `Experiment`, `tol`, `Moved` | L40–53 | L40 (`Experiment`), code comment (`Moved`); `tol` reads as a tolerance in context | acceptable |
| slices | L60 | L60 ("subsets such as one customer tier or language") | fixed (was never explained) |
| adapted model | L62 | L62 ("one you've trained further for your task") | fixed (was never explained) |
| weights | L70 | L70 ("the learned parameters that training changes") | fixed (was never explained; heading L68 uses it one line earlier, acceptable for a heading) |
| governed state | L72 | L72 ("with freshness and provenance") | explained in context |

Introduction order: fine-tuning → (bridge: distillation) → context engineering → Lexicon/Semantics/Pragmatics + provenance → orchestration → boundary → evaluator → ablation/held-out → tool → evidence packet → diagram → code → slices → adapted model → weights → governed state → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L22: "boundary" carried the argument (L28, the diagram, the code's `Boundary` type, L58 heading) and was never defined. Added a one-sentence definition after the list of layers.
2. [cohesion, fixed] L8, L12, L28, L60, L62, L70: fine-tune, distilled students, tool, slices, adapted model, and weights were AI or book jargon with no explanation. Each now gets a short gloss at first use; "students" was replaced with "distilled models" to avoid a second unexplained term.
3. [flow, fixed] L26–28: the evaluator check came after the ablation paragraph but opened with "Before any of that," so the order on the page contradicted the order of the work. Moved it ahead of the ablations ("First, check the grader") and rewrote the ablation lead-in to name the three candidate causes from L24.
4. [evidence, note] All failure rates live only in the companion code and are labeled invented; the hook is labeled invented at L10. The post adds no numbers or citations. Every claim (decision gate not build order; training does not grant authority; distillation does not make claims authoritative; extractor output stays derived; keep prices, permissions, customer records, policy versions out of weights) is in the module.
5. [argument, note] The module's "Reversibility, expected information gained, consequence, and lifecycle cost" ordering is compressed at L38 into plain words. Keep it if edited; it is outline beat 3.

### Neighbor check

- Bridge from ch15.03 (distillation and specialized models): no draft exists yet (parallel run), so L12 was written from the outline ("compare all candidates against the same production contract") in one sentence, without depending on it. The hook (a fine-tune that is lost when the base model changes) does not reuse the ch15.03 subject.
- Bridge to ch16.01 (tracing the context-to-outcome pipeline): the close points to tracing context assembly from source to outcome to see which boundary a failure crossed, which matches that module's argument.
- The post names its series and stands alone.

### Code check

The 11-line excerpt matches `book/examples/ch15.04-context-engineering-as-the-research-phase/main.go` (`Decide`), with one elision comment marking the omitted missing-boundary check. `gofmt -l .` is clean; `go vet .`, `go test .` (5 tests), and `go run .` pass.

### What's working

- One argument from hook to close: the diagnosis, not the weights, is the durable asset.
- The hook is concrete and comes back at L70 to motivate keeping facts out of weights.
- The diagram caption makes the "model is one exit, not the start" point visually.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5).
