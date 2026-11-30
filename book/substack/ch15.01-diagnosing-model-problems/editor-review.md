## Editor Review — ch15.01-diagnosing-model-problems/post.md (Post mode)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-30. No open cohesion findings; nothing needed fixing. (Phase 1 pass on `draft.md` was 2026-11-29; its four fixes carried through.)

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `post.md` (front matter is L1–7).

| term | first use | explained at | status |
|---|---|---|---|
| fine-tuning / weights | L13 | L13 ("retraining a model's weights, its learned parameters") | explained at introduction |
| context engineering | L17 | L17 | explained at introduction |
| slices | L23 | L23 ("the subsets of cases that matter") | explained at introduction |
| run manifest | L25 | L25 | explained at introduction |
| evaluator | L25 | L25 ("the verdict from the check that scores the answer") | explained at introduction |
| ablation | L42 | L42 | explained at introduction |
| Lexicon / Semantics / Pragmatics | L44–46 | L44–46 (paired with plain labels: Evidence, Meaning, Purpose and policy) | explained at introduction |
| provenance | L44 | L44 | explained at introduction |
| orchestration, deterministic steps | L48 | L48 | explained at introduction |
| typed schema, oracle demonstration | L57–61 (table) | same cells | explained at introduction |
| held-out examples | L66 | L66 | explained at introduction |
| companion program, `Question.Keys`, `Doc`, `current` | L70–72 | L70–72 | explained before the excerpt |
| knowledge / behavior / capability | L93 | L93 | explained at introduction |
| constrained decoding | L93 | L93 | explained at introduction |
| shadow evaluation | L97 | L97 | explained at introduction |
| LoRA | L108 | L108 ("trains a smaller update while keeping the original weights fixed") | explained at introduction |

Introduction order: refund scene → fine-tuning/weights → bridge from previous post → context engineering → reproducible failure (slices, run manifest, evaluator) → ablation and the six boundaries → diagram → intervention table (held-out) → code → knowledge/behavior/capability → enforcement → escalation (shadow evaluation) → guidelines → bridge to LoRA.

### Findings (most severe first)

1. [flow, minor] L15: the bridge from the previous post sits between the fine-tuning definition and the context-engineering definition, a slight detour in the intro. Acceptable; left as written.
2. [evidence, verified] Every boundary, intervention, escalation item, and the knowledge/behavior/capability/enforcement split appear in the module (Lexicon/Semantics/Pragmatics, abstentions, oracle, typed schema, known-good tool result, deterministic workflow, constrained decoding, shadow evaluation, rollback). No numbers or citations added. The refund scene is labeled invented and matches the companion fixtures.
3. [code, verified] The 8-line excerpt matches `authoritativeOnly` in `book/examples/ch15.01-diagnosing-model-problems/main.go` verbatim. Post's description of the fakes (small model trusts first match; larger model picks newest version) and of `Diagnose` (first passing system intervention wins over a passing model swap) matches the code. gofmt clean, `go vet`, `go test` pass.
4. [standalone, verified] No "as we saw in Chapter N"; series links are absolute.

### Evidence and neighbor check

- Bridges: opens from ch14.08 (extraction pipeline chosen against explicit requirements) and closes to ch15.02 (full fine-tuning vs LoRA, diagnosis as the training/evaluation contract).
- Diagram: `diagram-1.png` embedded via absolute raw GitHub URL with an italic caption; no Mermaid block in the post; `.mmd` unchanged by Astra.
- Length: ~1,500 words (in range). Six guidelines, all imperative and traceable.
- Miriah's notes: none in any review file; rewrite ran without notes (author OK).
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body; title matches `thumbnail.html`.

### Next step

Mark `ready`.
