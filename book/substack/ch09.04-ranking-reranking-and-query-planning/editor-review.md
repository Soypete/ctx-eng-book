## Editor Review — ch09.04-ranking-reranking-and-query-planning/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 editor pass on Astra's `post.md`, 2026-11-29. One cohesion finding fixed (a repo-internal "the module's" reference); no open cohesion, argument, or evidence findings. Trace is a manual read plus `term_trace.py` (raw output in `term-trace.txt`, regenerated against `post.md`). The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Line numbers refer to `post.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| search step / second scoring pass (hook) | L11 | named as retriever / reranker at L17 | ok (plain words before the terms) |
| retriever, candidates | L17 | L17 | explained at introduction |
| lexical / dense retriever, embeddings | L17 | L17 | explained at introduction |
| reranker | L17 | L17 | explained at introduction |
| query plan | L21 | L21 (inspectable contract, not a DB execution plan) | explained at introduction |
| required slot | L25 | L25 | explained at introduction |
| principal | L26 | L26 | explained at introduction |
| context window | L28 | L28 | explained at introduction |
| fusion | L35 | L35 (before the diagram caption at L37) | explained at introduction |
| eligibility gate | L35 | L35, L41 | explained at introduction |
| reciprocal rank fusion | L43 | L43 (combines positions, not raw scores) | explained at introduction |
| lineage | L45 | L45 | explained at introduction |
| model judge (pairwise) | L47 | L47 | explained in context |
| companion example, `p`, `c` | L51–53 | L53 | explained at introduction |
| `Source`, `Slot`, `Authoritative`, `SupersededBy` | L56–60 (excerpt) | L70 | explained right after the excerpt |
| `insufficient` | L85 | L85 | explained in context |

Introduction order: invented failure (old policy answers) → thesis (relevance is not permission) → retriever / candidate / reranker → query plan and its five parts → fusion and the eligibility gate → diagram → filter placement vs candidate budget → RRF → lineage, near-duplicates, diversity → pairwise judge → code gate → metadata trust and stated limits → test table → deadline and context budget → guidelines → bridge to context precision/recall.

### Findings (most severe first)

1. [cohesion, fixed] L74 "The module's requirement is authorized evidence" referred to the book module, which the reader hasn't seen. Now "The real requirement is authorized evidence."
2. [evidence, note] No numbers or citations appear; the refund scenario and corpus are flagged as invented (L11, L51). Score-scale warning, normalize-or-fuse, pre/post-rerank lineage, near-duplicate crowding, diversity hurting precise lookups, obsolete-vs-authoritative policy, pairwise comparison as inspection rather than admission, principal-scoped plan, single deadline, and baseline comparison all trace to the module (ch09.04 L18, L38, L40, L44–54).

### Neighbor check

- Previous (ch09.03 Graph and Hybrid Retrieval): the post opens on its own failure and picks up multiple retrievers and merged lists at L35 without assuming the previous post.
- Next (ch09.05 Context Precision and Context Recall): the closing line points to measuring useful vs irrelevant evidence "without pretending a single equation captures retrieval quality," matching that module's argument.
- Stands alone: no "as we saw", no chapter or module references after the fix.

### Code check

- Excerpt L56–67 is 12 lines and matches `eligible` in `book/examples/ch09.04-ranking-reranking-and-query-planning/plan.go` (L50–61) verbatim.
- `gofmt -l .` clean; `go vet .` and `go test .` (6 tests) pass; `go run .` shows the naive top result is the superseded `refund-2023` and the planned result selects `refund-2025`.
- The three rows of the test table map to `TestSupersededPolicyNeverCompetesEvenWhenItRanksFirst`, `TestMissingRequiredSlotStopsInsteadOfReturningBestMatch`, and `TestRerankerOutageFallsBackToFusedOrderAndSaysSo`.

### What's working

- One argument held from hook to close: eligibility is decided by policy before any score orders the candidates.
- The example's limits (no principal auth, no effective dates, count-only budget) are stated, so the post does not overclaim.
- Six testable guidelines, each traceable to a section.

### Next step

Mark ready.
