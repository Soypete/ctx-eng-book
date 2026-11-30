## Editor Review — ch09.02-vector-and-semantic-retrieval/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. A cold-read subagent was not available in this run; the trace below is a single-reader pass plus `term_trace.py`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| vector search | L8 (hook) | L18 ("also called vector or semantic search") | acceptable: hook use is self-evident, defined in the first section |
| semantic search | L12 | L12 ("finding text by meaning rather than by exact words") | fixed (was used before explained) |
| keyword search / keyed lookup | L12 | L12, by example (rare error string / order number) | explained in context |
| dense retrieval | L14 (thesis) | L18 | fixed: thesis now says "semantic search", so the first use of "dense retrieval" is its definition |
| embedding | L18 | L18 | explained at introduction |
| chunk | L20 | L20 | explained at introduction |
| cosine similarity | L20 | L20 ("compares the direction of two vectors"); L72 ties it to the dot product | explained at introduction |
| top-k | L20 | L20 | explained at introduction |
| candidates | L26 | L26 | explained at introduction |
| pipeline | L14 | L26 | fixed: L14 now says "the code around it"; L26 defines pipeline before later uses (L32, L44) |
| metadata, tenant | L36 | L36 | explained at introduction |
| canonical source | L44 | L44 | explained at introduction |
| provenance | L44 | L44 | explained at introduction |
| hydration | L44 | L44 | explained at introduction |
| companion example, `acme`, `globex`, `qn` | L56, L68 | L56 (invented customers, hand-written vectors), L72 (`qn`) | fixed: `qn` in the excerpt was never explained; L72 now names it |
| approximate nearest-neighbor (ANN) | L78 ("approximate index") | L82 | fixed: L78 now says "production-scale index" so ANN is first used where it is defined |
| judged workload | L80 (heading) | L84 | heading use, defined in the section's first sentences |

Introduction order: failure scene → series bridge (query routing) → semantic search → thesis (candidates, not authority) → embedding → dense retrieval → chunk → cosine/top-k → candidates → pipeline → chunking rules → metadata/tenant → canonical source/provenance/hydration → versioned retrieval system → diagram → code → ANN → judged workload → design from queries backward → guidelines → bridge to hybrid retrieval.

### Findings (most severe first)

1. [cohesion, fixed] L12–14: "semantic search" and "dense retrieval" were used in the bridge and thesis before L18 explained them. Bridge now glosses semantic search; thesis uses that term.
2. [cohesion, fixed] L14/L26: "pipeline" appeared in the thesis before being explained. Thesis reworded; L26 introduces the pipeline as the code that retrieves, filters, and assembles context.
3. [cohesion, fixed] L68–72: the excerpt's `qn` variable had no explanation. Added one clause.
4. [cohesion, fixed] L78: "approximate index" preceded the ANN definition at L82. Reworded to "production-scale index".
5. [altitude, fixed] Code excerpt: the leading comment ("The query and the index must come from the same embedding model.") was added to `main.go` so the 11-line excerpt matches the example verbatim.
6. [evidence, note] No numbers, benchmarks, or citations. Scores printed by the example are from hand-written vectors and are not quoted in the post. Every claim maps to the module: candidate generation, lost identifiers/dates in embeddings, versioned retrieval system, evidence-aligned chunking, pre-ranking metadata, no secrets in unenforceable indexes, canonical content + ingestion/embedding/deletion records, ANN accuracy/latency/memory tradeoff, the five metrics, design from queries backward, lexical/structured baselines. The module's internal source reference ("the curriculum", `05_RAG/...`) was deliberately left out.
7. [flow, note] ~1,585 words of body text including URLs, near the 1,600 ceiling. If Astra adds anything from notes, cut the "Chunk around evidence" section to two sentences first.

### Neighbor check

- Series: names the [context engineering series](https://substack.com/@soypetetech) at L12 and L97.
- Previous (ch09.01, lexical and relational retrieval): no draft existed at prep time, so the bridge was written from the module outline (classify the question, keyed lookup vs keyword search) in one sentence that does not depend on having read it. The hook (wrong-version / wrong-tenant similarity hit) does not reuse ch09.01's examples (order `2026-1841`, policy version, entitlements).
- Next (ch09.03, graph and hybrid retrieval): close points to combining dense candidates with keyword results and explicit relationship paths without unbounded fan-out, matching the ch09.03 outline.

### Code check

`book/examples/ch09.02-vector-and-semantic-retrieval/`: `gofmt -l .` clean, `go vet .`, `go test .` (4 tests), and `go run .` pass. The post's walkthrough (unfiltered top three = v2 runbook, globex runbook, withdrawn FAQ; filter leaves the withdrawn FAQ first; hydration leaves "replace a credential"; model mismatch errors) matches the program's output and tests.

### What's working

- One argument from hook to close: similarity is candidate generation, and authority/scope/freshness are checked elsewhere.
- The example's output reproduces the hook exactly, so the code proves the opening failure rather than illustrating something adjacent.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5).
