## Editor Review — ch09.03-graph-and-hybrid-retrieval/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 editor pass on Astra's `post.md`, 2026-11-29. One cohesion finding (missing bridge from ch09.02) fixed in `post.md`; no open cohesion findings. Miriah's notes sections were empty in all three reviews (author OK to rewrite without notes), so there were no notes to apply.

### Concept trace (post.md)

Ran `term_trace.py post.md`. Every term of art is defined at or before first use: vector search (L9, defined in place), retriever/candidate (L17), lexical search/BM25 (L19), dense search (L20, vector search named as alias), graph/node/edge/traversal/`depends_on` (L21), hybrid retrieval (L25), validated question (L25, task + identity + permitted scope), fusion/lineage/canonical ID (L31, before the diagram that uses them), entity resolution (L41), `mentions` (L43), provenance/validity (L45), `Plan`/`Graph.Dependents` (L51), every identifier in the code excerpt (L53), RRF and `k` (L76), ablation/reranker/oracle route (L82). Astra moved the reranker definition into the ablation paragraph, its first use; still fine. No internal references (curriculum, ledger, "Chapter N") leak.

### Findings

1. [cohesion, fixed] Astra dropped the one-line bridge from ch09.02 ("The Nearest Chunk Is Not the Answer"). Added after the service-map paragraph: "Last time I argued that semantic search finds candidates, not answers. This question shows the other limit: some answers are not passages at all." It does not depend on the reader having seen that post.
2. [evidence, ok] RRF result ("postmortem first, `checkout` ties with the billing FAQ at the bottom") matches `go run .` output (0.0325 postmortem; 0.0159 billing-faq and checkout) and is framed as illustration, not measurement. No benchmark numbers added.
3. [evidence, ok] Claims checked against the module: typed relationship paths, entity resolution seeded by search, edge semantics (occurred-after vs caused-by), permission paths as authorization-service evidence, depth/time/authorization/cost bounds, filtering after ranking leaking counts/gaps/positions, RRF with `k` as configuration, correlated errors, lineage including corpus versions and passage locations, ablations with an oracle route, strong lexical+dense+reranker baseline, miss classification. `mentions` edge and "replica / payments team" are illustrative examples of the module's edge-semantics and entity-resolution points, not new factual claims.
4. [voice, minor] "This describes the decision the planner must make, not an implementation..." and the paragraph after the code stack several caveats. Acceptable; trim if the author wants a tighter read.

### Phase 3 checklist

- Front matter: title, subtitle, module, mood, scheduled present. Title matches `thumbnail.html` ("Similar Is Not Connected"), so no thumbnail re-render.
- Length: ~1,410 words excluding front matter and code (900–1,600). Standalone; no "as we saw in Chapter N".
- Diagram: `diagram-1.png` embedded by absolute raw GitHub URL with a caption; no mermaid block; `.mmd` and PNG committed; Astra did not change the diagram.
- Code: 12-line excerpt matches the inner loop of `Graph.Dependents` in `book/examples/ch09.03-graph-and-hybrid-retrieval/retrieval.go`; go.mod present; gofmt clean, `go vet`, `go test`, `go run .` pass. Post links to the folder.
- Guidelines: 7 imperative, testable rules, each traceable to a section.
- Links: all absolute. Closes pointing to the next post (reranking, context budget, stop conditions; ch09.04).
- `git status`: Astra wrote only `post.md` (new, untracked); `astra-summary.md` left empty.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

---

# Phase 1 review (draft.md)

## Editor Review — ch09.03-graph-and-hybrid-retrieval/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 editor pass, 2026-11-29. Seven cohesion findings were fixed in the draft (below); no open cohesion findings. Three minor notes remain for the author/Astra.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after the fixes. No cold-read subagent was available in this run; the trace was done by hand.

| term | first use | explained at | status |
|---|---|---|---|
| vector search | L8 | L12 (finds passages with similar meaning), named as an alias of dense search at L21 | fixed (L10 said "similarity search", a third name for the same thing; now "vector search") |
| `checkout`, `payment-api`, `payments-db`, `refunds` | L10 | L10 ("an invented service map") | explained at introduction |
| candidate generator | L12 | L18 (candidate = might belong in context, hasn't earned its place) | acceptable: L12 is the one-line bridge and says what it means in the same sentence |
| retriever, candidate | L18 | L18 | explained at introduction |
| lexical search, BM25 | L20 | L20 | explained at introduction |
| dense / vector / semantic search | L21 | L21 | explained at introduction; post uses "dense" from here on |
| graph, node, edge, traversal, `depends_on` | L22 | L22 | explained at introduction |
| entity resolution | L30 | L30 | explained at introduction |
| `mentions` edge | L32 | L32 | explained at introduction |
| provenance | L36 | L36 | explained at introduction |
| hybrid retrieval | L40 | L40 | explained at introduction |
| validated question | L42 (and diagram node) | L42 | fixed (was never explained; now "already checked against who is asking and what they may see") |
| required lookups / named slots | L42 | L42 (caller's account, current policy) | explained by example |
| RRF, `k` | L48 | L48 | explained at introduction, with the formula and citation |
| reranker | L48 | L48 | fixed (was first used at L48 and again at L79 and Guideline 6 without a definition) |
| companion Go example | L52 | L52 (invented map, stand-in results, no model or database) | explained at introduction |
| `cur`, `seen`, `next`, `rels`, `can` | L56–65 (code) | L69 | fixed (`cur`, `seen`, `next` were unexplained; L69 now names all five) |
| canonical ID | L77 | L77 | fixed (was "canonical source or entity ID" with no gloss) |
| lineage | L77 | L77 | explained at introduction |
| ablation | L79 | L79 | explained at introduction |
| ingestion | L81 | L81 | fixed (was "an ingestion bug"; now "a bug in the pipeline that builds the graph") |

Introduction order: failure (vector search returns payment documents, not dependents) → the answer is paths → bridge (vector search is a candidate generator) → retriever / candidate → lexical, dense, graph (node, edge, traversal) → path is a candidate: entity resolution, edge types, edge semantics, bounds + provenance → hybrid retrieval → plan by evidence shape (validated question, required lookups) → diagram → RRF + reranker → traversal code → authorization inside generation → plan beats merge (fused output) → lineage + canonical ID → ablation against a strong baseline → miss classification → guidelines → bridge to query plans.

### Findings (most severe first)

1. [cohesion, fixed] L8/L10/L12/L21: three names for one retriever ("similarity search", "vector search", "dense search"). Now "vector search" until L21 defines dense search and names vector/semantic as aliases; "dense" thereafter.
2. [cohesion, fixed] L42: "validated question" (also the diagram's first node) was never explained. Now glossed in place.
3. [cohesion, fixed] L48/L79/G6: "reranker" carried the strong-baseline argument without a definition. Defined at L48.
4. [cohesion, fixed] L69: the code excerpt used `cur`, `seen`, and `next` with no explanation. L69 now names every identifier the excerpt depends on.
5. [cohesion, fixed] L77: "canonical source or entity ID" assumed the reader knows what canonical means here.
6. [cohesion, fixed] L81: "ingestion bug" relied on a pipeline the post never introduced.
7. [cohesion, fixed] L8: the hook did not say what the assistant retrieves with, so L10's claim that "vector search found documents" arrived unannounced.
8. [evidence, note] L73: the "postmortem ranks first, `checkout` lands last" result is the output of the invented example data (README shows it), not a measurement. Keep it framed as "the example also shows"; don't generalize it to a rate.
9. [voice, minor] L28–36: the "First… Second… Third… Fourth" run reads like a checklist. Fine for review; the author may want to fold "Third" (edge semantics) into "Second" or give it a one-line concrete case.
10. [argument, minor] L79: "a lift someone else reported" is deliberately vague; the module removed a specific benchmark. Keep it that way — don't let a rewrite add a number.

### Evidence and neighbor check

- Module support: relationship questions need explicit paths (payment-database example is the module's own opening question); entity resolution, edge semantics, scope, validity, and provenance checks; occurred-after vs caused-by; permission paths as evidence for an authorization service; depth/time/authorization/cost limits; planned candidate generation; required lookups fill typed slots; RRF as score-agnostic baseline with `k` as configuration; correlated-error warning; filtering after ranking leaks counts, gaps, and rank positions; dedup by canonical source/entity with lineage; ablations and metrics; strong dense+BM25+reranker baseline; reported graph lifts as hypotheses; four-way miss classification. All present in the module.
- Citation: Cormack, Clarke, and Büttcher (SIGIR 2009) is queued in `research/hybrid-retrieval-architectures.md` for the RRF claim.
- Not carried over: the curriculum source paths (`06_Advanced_Retrieval/Retrieval_Ladder.py`), hit rate/MRR naming, and "Chapter 7" — internal context a post reader doesn't have. The Python RRF snippet was replaced by the Go companion.
- Bridges: opens from ch09.02 (vector search is a candidate generator, not an authority) in one sentence without depending on it; the ch09.02 draft did not exist at drafting time, so the bridge was written from its outline and module, and this hook (a relationship question answered with similar documents) does not reuse a paraphrase or chunking scenario. Closes by pointing to ch09.04 (query plan: task-relative rightness, reranking, stop conditions), matching that module's outline.
- Code: 12-line excerpt matches the inner loop of `Graph.Dependents` in `book/examples/ch09.03-graph-and-hybrid-retrieval/retrieval.go`. gofmt clean; `go vet .`, `go test .` (6 tests), and `go run .` pass; README lists the expected output.
- Diagram: `diagram-1.mmd` with role classes, exported to `diagram-1.png`; embedded by raw GitHub URL with a "Notice…" caption.
- Length: ~1,540 words excluding front matter and code (target 900–1,600). Near the ceiling; a rewrite should not grow it.

### What's working

- The hook is concrete and the title states the argument in four words.
- The fused-output paragraph (L73) turns the example into an argument: fusion rewards agreement, so the plan has to come first.
- Every guideline is testable and traces to a section (G1 L42, G2 L32/L36, G3 L71, G4 L48, G5 L77, G6 L79, G7 L81).

### Next step

Run the three persona reviews on `draft.md` (step 5).
