## Editor Review — ch09.04-ranking-reranking-and-query-planning/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 editor pass, 2026-11-29. Six cohesion findings were fixed in the draft (listed below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is a manual read plus `term_trace.py` (raw output in `term-trace.txt`).

### Concept trace

Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| search step / scoring pass (hook) | L10 | named as retriever / reranker at L18 | fixed (hook used "retrieval" and "reranker" before L18 defined them; now plain words) |
| retriever, candidate | L18 | L18 | explained at introduction |
| lexical / BM25, dense / embeddings | L18 | L18 | explained at introduction |
| reranker, cross-encoder | L18 | L18 | explained at introduction |
| hybrid retrieval, fusing | L20 | L20 ("merging (fusing) their lists into one") | fixed (diagram caption L40 relied on "fusion" before RRF at L48) |
| cosine similarity | L22 | L22 | fixed (was never explained) |
| query plan | L28 | L28 | explained at introduction |
| required slot | L30 | L30 | explained at introduction |
| principal | L31 | L31 | explained at introduction |
| context window | L33 | L33 | fixed (was never explained) |
| reciprocal rank fusion (RRF), `k` | L48 | L48 | explained at introduction |
| lineage | L50 | L50 (per-retriever ranks, pre/post-rerank lists) | explained at introduction |
| pairwise judge, Bradley–Terry | L56 | L56 | explained at introduction |
| companion example, `p`, `c` | L62 | L62 | fixed (excerpt variables were unexplained) |
| `insufficient` | L79 | L79 | explained in context |
| embedded instructions | L87 | L87 ("that try to steer the model") | fixed (was jargon) |

Introduction order: failure (stale policy ranked first) → retriever / candidate / lexical / dense / reranker → bridge from hybrid retrieval and fusion → similarity is not authority → query plan (slots, sources, principal, freshness, budgets, stop) → diagram → three stages → RRF and lineage → dedup/freshness/authority/diversity → pairwise judges → code gate → failure and budget testing → guidelines → bridge to context precision/recall.

### Findings (most severe first)

1. [cohesion, fixed] L10: the hook said "Retrieval returned…" and "The reranker agreed" eight lines before either was defined. Now "the search step" and "a second, more careful scoring pass," which L18 then names.
2. [cohesion, fixed] L40 caption used "fusion" before RRF (L48). The bridge at L20 now introduces fusing as merging retriever lists.
3. [cohesion, fixed] L22 "cosine similarity" and L33 "context window" were never explained; one-clause glosses added.
4. [cohesion, fixed] L62–75: the excerpt used `p` and `c` without saying what they are; L62 now names them.
5. [cohesion, fixed] L87 "embedded instructions" now says what they are.
6. [evidence, fixed] L18 "Cross-encoders are the usual choice" was a generalization the module doesn't make; now "one common kind."
7. [evidence, note] The 30-day / 14-day refund numbers and the "last quarter" change are invented example data, flagged as invented at L10 and in the example README. No other numbers or citations appear. RRF formula, stage separation, score-scale warning, lineage, dedup/freshness/authority/diversity, Bradley–Terry as attention allocation (not verification), single deadline, reserved context, the failure-test list, and baseline comparison all come from the module.

### Neighbor check

- Previous (ch09.03 Graph and Hybrid Retrieval): no draft exists yet (parallel run); the bridge at L20 was written from its outline (multiple retrievers, fused lists) and avoids its likely hook (service-dependency graph query).
- Next (ch09.05 Context Precision and Context Recall): L98 points to measuring the boundary and "no single equation," matching that module's argument against a composite quality equation.
- The post stands alone; no "as we saw" references, no curriculum or repo-internal names.

### Code check

- Excerpt L64–75 is 12 lines and matches `eligible` in `book/examples/ch09.04-ranking-reranking-and-query-planning/plan.go` verbatim.
- `gofmt -l .` clean, `go vet .`, `go test .` (6 tests), `go run .` pass. `go run` shows the naive top result is the superseded policy and the planned result selects the current one.

### What's working

- One argument from hook to close: relevance and rightness are separate questions, and the plan answers the second before ranking.
- The diagram caption names the property to notice (eligibility before fusion).
- The example's scope limits are stated, not hidden.
- Six testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews on `draft.md`.
