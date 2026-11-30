## Editor Review — ch10.02-scoped-hydration/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. Six cohesion findings were fixed in the draft (below); none remain open. Rerun this pass on `post.md` after the Astra rewrite.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; the raw candidates are in `term-trace.txt`. The manual review is below. Line numbers refer to `draft.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| Acme / Globex | L8 / L10 | L10 ("many customers, each one a tenant"), L12 (invented scenario) | explained in context |
| tenant / multi-tenant | L10 | L10 | fixed (was used before explained) |
| top three / top-k | L10 / L42 | L42 ("keeps the top-k, the best k results") | fixed (top-k was never explained) |
| companion example | L12 | L54 (linked Go example) | forward reference with "below"; acceptable |
| context engineering series | L16 | L16 (link) | ok |
| personalization as governed data access (bridge) | L16 | L16 | explained in one line, no dependency on the previous post |
| context / context slot / hydration / scoped hydration / principal | L18 | L18 | explained at introduction |
| memory (as a product feature) | L20 | L20 | explained at introduction |
| request envelope | L32 | L32 ("one structure carrying tenant, user, and purpose") | fixed (was unexplained) |
| adapter / capability contract | L32 | L32 | explained at introduction |
| trusted mediation layer / ineligible | L34 | L34 | explained in context |
| post-filtering | L40 heading, L42 | L42 ("search first and filter afterward") | fixed (was named before defined) |
| candidate generation | L42 | L42 | fixed (was used without definition) |
| connection pooling / pooled connection | L46 | L46 | common engineering vocabulary |
| slot outcomes (satisfied, empty, denied, stale, unavailable, unsupported) | L50 | L50–52 | explained at introduction |
| `Hydrate`, `p`, `s` | L54 | L54 | explained at introduction |
| policy version | diagram (L36), L80 | L80 ("which revision of the access rules made the decision") | fixed (was never explained) |
| provenance | L97 | L97 | explained at introduction |

Introduction order: failure (crowd-out) → tenant → series bridge → context / slot / hydration / principal → memory is not the product → per-store enforcement → request envelope + adapter contract → diagram → post-filtering, candidate generation, top-k → pooled identity → slot outcomes → code → caches + policy version → testing alternate paths → guidelines → next post (provenance).

### Findings (most severe first)

1. [cohesion, fixed] L10: "every tenant's documents" relied on "tenant" without explanation. Added a clause that defines a tenant as one customer on a shared platform.
2. [cohesion, fixed] L42: "top-k" appeared with no definition. It is now defined at the point where candidate generation is introduced, and the example sentence says "all three slots."
3. [cohesion, fixed] L42/L44: "candidate generation" carried the post's main rule but was never explained. It is now defined in one clause before it is used.
4. [cohesion, fixed] L42: "post-filtering" was named as a known technique. It is now glossed as "search first and filter afterward."
5. [cohesion, fixed] L32: "request envelope" was jargon. It is now glossed in the same sentence.
6. [cohesion, fixed] L80: "policy version" appeared in the diagram and cache rule with no explanation. A parenthetical now defines it.
7. [evidence, fixed] L74: "reproducible in a few milliseconds" was an unsupported number. It was cut.
8. [evidence, note] Everything else traces to the module: one policy with many enforcement semantics, adapter capability contracts, ineligible sources or trusted mediation, the per-store list (wiki, RDB, index, graph, API), post-filter influence (ranking, counts, snippets, graph expansion, cache keys, timing), pooled-connection identity, derived paths, principal- and policy-aware cache keys and invalidation triggers, the six slot outcomes, "denied is not absence," no retry with a stronger identity, the alternate-path test list, and the metrics. The post adds no numbers or citations. The Acme/Globex scenario is invented and labeled as invented.
9. [altitude, note] The cold-read subagent was not run because no subagent tool was available in this run. The persona reviews in step 5 act as the stranger read.

### Neighbor check

- Bridge in: L16 restates the ch10.01 argument (personalization is governed data access; the application, not the prompt, decides identity and permission) in one sentence. The ch10.01 draft did not exist at drafting time, so the hook was chosen from that module's outline to avoid repeating it: ch10.01 opens on "a prompt cannot stop an over-broad query," and this post opens on post-filter crowd-out.
- Bridge out: L97 points to provenance (ch10.03, "Provenance and Derived Context").
- The post stands alone. It does not refer to the book, the curriculum, or chapter numbers.

### Code check

The 15-line excerpt matches `Hydrate` in `book/examples/ch10.02-scoped-hydration/main.go` verbatim. `gofmt -l .` reports nothing, and `go vet .`, `go test .` (5 tests), and `go run .` pass.

### What's working

- The hook is a concrete failure where the filter "worked" and the answer was still wrong. That makes the abstract claim (unauthorized data influences ranking) easy to feel.
- The post holds one argument: enforce scope inside every store's candidate generation, or exclude the store.
- "Denied is not empty" is a sharp, testable distinction, and the code makes it executable.
- There are six imperative guidelines, and each one traces to a section.

### Next step

Run the three persona reviews (step 5) on `draft.md`.
