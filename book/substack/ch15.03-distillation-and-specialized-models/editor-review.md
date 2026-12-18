## Editor Review — ch15.03-distillation-and-specialized-models/post.md (Post mode, Phase 3)

### Verdict

**ship.** Phase 3 pass on Astra's `post.md`, 2026-11-30. Four mechanical findings were fixed in place in `post.md` (listed below). No open cohesion, argument, or evidence findings. The Phase 1 review of `draft.md` is superseded by this one; its fixes (LoRA gloss, diagram after the shadow/canary definitions, hook tied to the pooled rate) all survived the rewrite.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Line numbers refer to the fixed `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| small model / average (hook) | L9 | L60 ties the hook to the distilled student and defines the pooled rate as the average | explained |
| fine-tuning / LoRA | L11 | L11 | explained at introduction |
| distilled student, routing classifier (candidate list) | L13 | L17 (distillation), L49 (classifier) | acceptable: plain-language names, defined before the table depends on them |
| knowledge distillation, teacher, student | L17 | L17 | explained at introduction |
| target distribution, acceptance tests | L19 | L19 | explained at introduction |
| teacher workflow | L21 | L21 | explained at introduction |
| system contract, slice, tail latency, p95, cost per success | L27–31 | L27–31 | explained at introduction |
| "the example" (p95 sentence) | L30 | L49 | fixed: now "This post uses p95" so the example is not referenced before it is introduced |
| held-out evaluation set | L33 | L33 | explained at introduction |
| "the module" (release evidence) | L35, L94 | never | fixed: internal reference leaked to readers; reworded both sentences |
| shadow run, bounded canary, fallback, abstains | L39 | L39 | explained at introduction; diagram follows at L43 |
| release record | L41 | L41 | explained at introduction |
| companion program, classifier | L49 | L49 | explained at introduction |
| pooled success rate | L60 | L60 | explained at introduction |
| `k`, `bySlice`, `v.Reasons` | L62 | L62 | explained before the excerpt |
| quantization | L88 | L88 | explained at introduction |

Introduction order: hook → bridge from the LoRA post → candidates → distillation and teacher workflow → target distribution → system contract (slice, tail latency, cost per success) → held-out set → shadow/canary/fallback → release record → diagram → companion example, table, and code → deployed-configuration pricing → release record contents → guidelines → bridge to next post.

### Findings (most severe first)

1. [cohesion, fixed] L35 and L94: "The module calls for…" and "the module's concrete provenance fields" leaked the book's working context into a standalone post. Reworded to "Keep versioned examples…" and "the concrete provenance fields."
2. [cohesion, fixed] L30: "The example uses p95" referred to the companion example 19 lines before it is introduced. Now "This post uses p95."
3. [clarity, fixed] L56–57: the table's "Average across evaluated tickets" column held non-average entries for the small local model ("Omits an unevaluated category") and the routing classifier ("Clears the contract"). Replaced with the comparisons the example actually produces: small local model 0.912 is below the teacher's 0.929; the classifier's 0.947 is the highest of the four.
4. [evidence, verified] All factual claims trace to the module: Hinton, Vinyals, and Dean (2015) and its softened-output description (module L7); teacher errors entering the student data (L7); comparing against the complete teacher workflow (L23, L25); a student outperforming its teacher on a narrow evaluation (L25); parameter count, quantization, and local-serving obligations (L29, L31); narrowest component and the classifier example (L35); provenance fields (L39); least expensive candidate that meets the constraints (L41). The Portuguese 0.61 failure, the missing account-takeover slice, and the classifier win come from the invented example, and the post says so (L9, L49, L82).

### Neighbor check

- From: ch15.02 ("A LoRA Adapter Is a Release, Not a Shortcut"). L11 bridges by restating its claim (fine-tuning and LoRA as releases that need evaluation) without depending on the reader having read it.
- To: ch15.04 ("Your Diagnosis Should Outlive the Model"). The close points to context building as the research phase that decides whether a model change is worth making, matching that post.
- Series: the close links the context engineering series.

### Code check

The 11-line excerpt matches `book/examples/ch15.03-distillation-and-specialized-models/main.go` L67–77 verbatim (with the leading tab). `go.mod` present; `gofmt -l .` clean; `go vet .`, `go test .`, and `go run .` pass, and `go run .` prints the decisions the table describes (student fails Portuguese at 0.61, local model fails account-takeover as not evaluated, classifier promoted).

### Phase 3 checklist

- Front matter present (title, subtitle, module, mood, scheduled); 1,470 words; no "as we saw in Chapter N" and no remaining module references.
- One diagram as an absolute raw GitHub image link with a caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` are committed and unchanged by Astra.
- Code excerpt is 11 lines, matches the example, and the post links to the example folder.
- `## Guidelines` has six imperative rules.
- All links absolute; no new numbers or citations beyond the module and the labeled invented example.
- Miriah's notes sections are empty in all three reviews; nothing to apply (author OK to rewrite without notes).
- `git diff --stat` on the module folder: Astra changed only `post.md` (new) and `astra-summary.md`.
- Title unchanged from `thumbnail.html`; no thumbnail re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a 37-node body.
