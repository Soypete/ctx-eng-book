## Editor Review — ch15.01-diagnosing-model-problems/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Four cohesion findings were fixed in the draft; nothing open beyond minor notes.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` (front matter is L1–6). No cold-read subagent was available in this run; the trace is from a single read.

| term | first use | explained at | status |
|---|---|---|---|
| fine-tune / fine-tuning | L8 (ticket title) | L10 ("retraining the model's weights … on examples") | fixed (was never explained); L8 use is in quoted ticket text, explained two sentences later |
| weights | L10 | L10 ("the learned parameters") | fixed (was never explained) |
| context engineering | L12 | L12 | explained at introduction |
| evaluation unit | L20 | L20 | explained at introduction |
| slices | L20 | L20 ("the subsets of traffic you care about") | fixed (was examples only) |
| run manifest | L22 | L22 | explained at introduction |
| ablation | L26 | L26 | explained at introduction |
| Lexicon / Semantics / Pragmatics | L28–30 | L28–30 | explained at introduction |
| evaluator | L32 | L32 ("the check that scores the output") | explained at introduction |
| oracle | L46 | L46 ("a reference solution") | explained at introduction |
| held-out | L49 | L49 | explained at introduction |
| companion example, `Intervention` | L53 | L53 | explained at introduction |
| provenance | L77 | L77 | explained at introduction |
| constrained decoding | L79 | L79 | explained at introduction |
| shadow evaluation | L95 | L95 | explained at introduction |
| LoRA | L108 | L108 ("training a small add-on to frozen weights") | fixed (was never explained) |

Introduction order: failure scene → fine-tuning/weights → context engineering → evaluation unit/slices → run manifest → ablation → Lexicon/Semantics/Pragmatics → retrieval/orchestration/evaluator → diagram → intervention table (oracle, held-out) → code → knowledge/behavior/capability (provenance, constrained decoding) → enforcement → escalation (shadow evaluation) → guidelines → bridge to fine-tuning/LoRA.

### Findings (most severe first)

1. [cohesion, fixed] L10: "weights" and "training" carried the hook's argument with no definition for a non-ML reader. L10 now defines fine-tuning as retraining weights (learned parameters).
2. [cohesion, fixed] L108: LoRA named in the close with no gloss. Now defined in one parenthetical.
3. [cohesion, fixed] L12: "survives all of that tuning" collided with "fine-tuning" (two meanings of tune). Changed to "engineering".
4. [cohesion, fixed] L53: "the manifest" — normalized to "the run manifest" so one name is used throughout.
5. [evidence, note] No numbers or citations beyond the module. The $250/$500 refund scene is explicitly invented and matches the companion fixtures. Every intervention, escalation item, and the knowledge/behavior/capability/enforcement split come from the module.
6. [voice, minor] The intervention table and escalation list are close to the module's wording. Fine for persona review; Astra/Miriah may loosen them.
7. [altitude, minor] The diagram is tall (eight nodes, one column). It reads on mobile but is long; if a persona flags it, collapse Lexicon/Semantics/Pragmatics into one node.

### Evidence and neighbor check

- Bridges: opens from ch14.08 (cost-aware extraction pipeline design; the previous draft did not exist yet, so the bridge is from that module's outline/close: "a replaceable policy proven against explicit outcome constraints") without repeating its hook; closes pointing to ch15.02 (full fine-tuning vs LoRA, spec becomes the training/evaluation contract), matching that module's outline.
- Code: 13-line excerpt matches `book/examples/ch15.01-diagnosing-model-problems/main.go` L91–103 verbatim; gofmt clean, `go vet .`, `go test .` (5 tests), `go run .` pass.
- Length: ~1,460 words. Diagram exported (`diagram-1.png`), six guidelines, each traceable to a section.

### What's working

- One argument from hook to close: model change is the residual decision.
- The hook's trap (a larger model also "fixes" it) is the exact thing the code test proves.
- Three exits (system fix, model comparison, suspect evaluator) are consistent across diagram, code, and tests.

### Next step

Run the three persona reviews (step 5).
