## Editor Review — ch15.03-distillation-and-specialized-models/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in place in `draft.md` (listed below). No open cohesion, argument, or evidence findings. No cold-read subagent was available in this run, so the trace below is a single-reader trace; the persona reviews are the next cold read.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to the fixed `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| small model / eval average (hook) | L8 | L46 ties the hook's small model to the distilled student; "average" = pooled rate at L46 | fixed (hook and example used different names) |
| fine-tuning / LoRA | L12 | L12, now with a one-clause gloss of LoRA | fixed (LoRA was never explained) |
| knowledge distillation, student, teacher | L18 | L18 | explained at introduction |
| workflow (teacher workflow) | L22 | L22 | explained at introduction |
| target distribution, acceptance tests | L24 | L24 ("which requests the student will serve") | explained at introduction |
| system contract | L28 | L28 | explained at introduction |
| slice, floor | L30 | L30 | explained at introduction |
| tail latency, p95 | L31 | L31 | explained at introduction |
| cost per success | L32 | L32 | explained at introduction |
| held-out set | L34 | L34 | explained at introduction |
| shadow, canary, abstain, fallback | L36 | L36 | fixed (diagram and caption used them before L36; diagram moved after the explanation) |
| companion example, `k`, `bySlice`, `!ok` | L44, L64 | L44, L64 | explained in context |
| pooled success rate | L46 | L46, now glossed as the average across all tickets | fixed (was a second name for the hook's "average" with no link) |
| quantization | L70 | L70 | explained at introduction |
| tokenizer | L70 | never | acceptable: one item in a list; audience-standard AI vocabulary |
| reranker, adapter | L80 | L80, now glossed (reranker reorders retrieved results; adapter like the LoRA weights) | fixed (reranker reappears in Guideline 6) |
| release record | L86 | L86 | explained at introduction |

Introduction order: hook (small model fails a slice) → series bridge (fine-tuning/LoRA) → distillation, teacher, student → teacher as workflow → target distribution → system contract (slice, tail latency, cost per success) → held-out set → shadow/canary/fallback → diagram → companion example and code → "small" as deployment property (quantization) → narrowest specialized component → release record → guidelines → bridge to next post.

### Findings (most severe first)

1. [cohesion, fixed] L38 (was L36): the diagram and its caption used shadow, canary, and fallback one paragraph before they were explained. Moved the diagram after the paragraph that defines them and reworded the caption to say "keeping the teacher (or another fallback)".
2. [cohesion, fixed] L12: "LoRA" appeared with no explanation in the bridge. Added a one-clause gloss.
3. [cohesion, fixed] L8/L46: the hook says "the small model" and "the eval average"; the example says "distilled student" and "pooled success rate". L46 now says the student plays the opening's small model and defines pooled rate as the average across every ticket.
4. [cohesion, fixed] L80/L95: "reranker" and "adapter" were listed without explanation, and Guideline 6 relies on "reranker". Added short glosses.
5. [evidence, note] L8, L46: "almost four in ten Portuguese tickets", 0.61, and the 0.85 floor come from the invented example (`main.go`, Portuguese 61/100). L10 and L44 say the scenario and data are invented. Keep that framing in any rewrite; these are not measurements.
6. [evidence, note] L18: the Hinton, Vinyals, and Dean (2015) citation and its description match the module. "A student can beat its teacher on a narrow evaluation" (L76) is worded as possibility, matching the module. No new numbers or citations beyond the module.

### Neighbor check

- From: ch15.02 (Fine-Tuning and LoRA). No draft existed at review time, so the bridge (L12) was written from its outline (stable behavior, representative data, held-out evaluation). It does not depend on the reader having read that post. If ch15.02's final title differs, consider naming it in L12 the way ch05.03 names its predecessor.
- To: ch15.04 (Context Engineering as the Research Phase). The close (L98) points to context engineering as the research phase that decides whether a model change is worth making, matching that module's argument.
- Series: L12 names the context engineering series with a link.

### Code check

The 11-line excerpt (L51–61) matches `book/examples/ch15.03-distillation-and-specialized-models/main.go` verbatim. `gofmt -l .` is clean, and `go vet .`, `go test .` (5 tests) and `go run .` all pass.

### What's working

- The hook lands the argument in two sentences, and the code proves exactly that failure.
- The `!ok` branch ("an unmeasured slice is not a pass") is a concrete, testable idea the reader can copy.
- The classifier winning turns "specialize the smallest layer" from advice into a result.
- The guidelines map one-to-one to sections of the post.

### Next step

Run the three persona reviews (step 5) on `draft.md`.
