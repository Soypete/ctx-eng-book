## Editor Review — ch09.05-context-precision-and-context-recall/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-29. Two cohesion findings fixed in place; no open cohesion, argument, or evidence findings. The Phase 1 review of `draft.md` follows below for history. `term-trace.txt` now holds the trace of `post.md`.

### Concept trace (post.md)

| term | first use | explained at | status |
|---|---|---|---|
| search step / prompt-building code | L9 | L9 (scene), named "context assembler" at L38 | fine (scene first, name later) |
| boundary | L13 | L13 | explained at introduction |
| retrieval, precision, recall | L17 | L17, formulas L21–24 | explained at introduction |
| relevance judgment, judged set | L19 | L19 | explained at introduction |
| judged corpus / pooled candidates | L29 | L29 | explained in context |
| evidence unit | L32 | L32 | explained at introduction |
| context assembler, rerank, tokens | L38 | L38 | explained at introduction |
| context precision / context recall | L42 | L42, formulas L45–48, scoped L50 | explained; flagged as this post's definitions |
| `Unit`, `judged`, `Score`, `seen` | L61 / L83 | L61 / L83 | explained before or beside the code |
| cutoff, principal | L89 / table | L89 / table | explained inline |
| required slots / slot coverage | L114 | L114 | explained at introduction |

Introduction order: assembly drops the exception → bridge from ch09.04 → boundary → definitions → bounded judged set → evidence unit → context assembler → context precision/recall → diagram → code → records → failure tests → required slots → guidelines → next post (guardrails).

### Findings (most severe first)

1. [cohesion, fixed] L11: Astra dropped the bridge from the previous post (ch09.04, an obsolete policy ranked first). Added two sentences: last time search ranked the wrong policy; this time search worked and the loss happened after it.
2. [cohesion, fixed] L91: "the module's required records" pointed at the book. Changed to "the required records" so the post stands alone.
3. [evidence, note] Every methodological claim (bounded/pooled judged sets, reviewer agreement, token-level judgment cost, judgment unit/cutoff/snapshot/task, records table, freshness and authorization as separate checks, no weighted composite, failure injection by boundary, split by task class, required slots ≠ recall) appears in the module. Numbers in the example output (3/5, 2/2, 1/3, 1/2) match `go run .`; the post no longer quotes them.

### Checklist

- Front matter (title, subtitle, module, mood, scheduled) present; ~1,460 words of body; no "as we saw in Chapter N".
- `diagram-1.png` linked by absolute raw GitHub URL with a caption; no ```mermaid block; `.mmd` and PNG unchanged and tracked.
- Go excerpt is 15 lines and matches `main.go` verbatim; example has `go.mod`, gofmt clean, `go vet` and `go test` pass; post links to the example folder.
- `## Guidelines` has six imperative rules, each traceable to a section.
- All links absolute. Miriah's notes sections were empty (author OK'd rewrite without notes).
- Astra changed only `post.md` and `astra-summary.md`.
- Title "Recall Needs a Denominator" matches `thumbnail.html`; no thumbnail re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

---

## Editor Review — ch09.05-context-precision-and-context-recall/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in place in `draft.md` (below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is manual plus `term_trace.py`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| retriever / retrieval | L8, L10 | L10 ("the search step"), L20 formal | explained in context, then defined |
| token limit / prompt-building code | L10 | L10, named "context assembler" at L43 | fine (scene first, name later) |
| query planning, rerank | L14 | L14 (rerank glossed in a parenthetical) | fixed (was never explained) |
| boundary | L16 | L16 ("a point in the pipeline where you can inspect what passed through") | fixed (was used as a term of art without explanation) |
| precision / recall | L16 | L20, formulas L22–25 | used one paragraph early in the thesis line; common vocabulary for the audience, acceptable |
| relevance judgment / judged set | L24 | L27 | explained at introduction |
| precision at *k*, MRR, nDCG | L29 | L29 (each glossed) | fixed (MRR, nDCG were never explained) |
| judged corpus / bounded set | L16 | L37 | explained in "Recall needs a bounded world" |
| context assembler | L43 | L43 | explained at introduction |
| context precision | L47 | L47, formula L50, qualified L55 | explained at introduction; qualified as the author's proposed view |
| evidence unit | L50 | L53 | used in formula, explained next paragraph; acceptable |
| companion example, `judged`, `Score`, `Unit` | L63 | L63 | explained at introduction |
| required slot / slot coverage | L98 / L100 | L98 | explained at introduction |
| graph expansion, dense retrieval | L106 | L106 (glossed) | fixed (were never explained) |
| ablation | L106 / L115 | L106 | fixed (guideline 6 used "ablate" with no prior explanation) |

Introduction order: refund failure → series bridge → boundary → retrieval/precision/recall → relevance judgment → ranking metrics → bounded recall → context assembler → context precision → evidence unit → diagram → code → operating point → required slot → failure injection / ablation → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L16: "boundary" carries the thesis but was never defined. Added a one-sentence definition in the thesis paragraph.
2. [cohesion, fixed] L29: mean reciprocal rank and nDCG were named without explanation. Each now has a short parenthetical.
3. [cohesion, fixed] L14: "rerank" in the series bridge was unexplained (and reappears at L43 and L104). Glossed in the bridge.
4. [cohesion, fixed] L106: "graph expansion" and "dense retrieval" were unexplained. Glossed inline.
5. [cohesion, fixed] L115: guideline 6 says "ablate," which the body never named. L106 now names ablation and defines it.
6. [evidence, note] All numbers in the post (45 days, 30-day window, 2/2, 1/2, 3/5, 1/3) come from the invented example and match `go run .` output. Every methodological claim (judgment unit/cutoff/snapshot/task, bounded recall, context precision as a proposed view, no composite score, slot coverage ≠ recall, empty response ≠ precision proxy, failure injection list, ablation by task class) appears in the module. The module's internal curriculum reference (`Retrieval_Ladder.py`) was deliberately left out as an internal reference readers can't follow.
7. [voice, minor] "Confluence" (L35) names a product as a joke about an unbounded corpus. Harmless, but Miriah may prefer a generic "your wiki."

### Evidence and neighbor check

- Bridges: opens from ch09.04 (query planning, ranking and reranking; its draft did not exist at the time of this run, so the bridge is written from the module outline and does not reuse its hook) and closes pointing to ch10.00 (guardrails, enforcement points, validating model output and actions).
- Code: the 15-line excerpt matches `book/examples/ch09.05-context-precision-and-context-recall/main.go` verbatim, including comments; `gofmt -l .` clean, `go vet .`, `go test .`, and `go run .` pass, and the printed output matches the post.
- Diagram: `diagram-1.mmd` with role classes, exported to `diagram-1.png`; caption says what to notice.
- Length: ~1,550 words of body, inside 900–1,600.

### What's working

- The hook is a concrete failure where every metric is true and the system still fails, which is the whole argument in three sentences.
- "No judged set, no number" is executable (the `Recall` error) and testable.
- The before/after-assembly output makes the diagram's point visible.
- Six imperative guidelines, each traceable to a section.

### Next step

Run the three persona reviews on `draft.md`.
