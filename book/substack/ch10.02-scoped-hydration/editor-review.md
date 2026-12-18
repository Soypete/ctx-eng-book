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

---

## Editor Review — ch10.02-scoped-hydration/post.md (Post mode, Phase 3)

### Verdict

**ship.** Phase 3 pass, 2026-11-29, after the Astra rewrite. One cohesion finding was fixed in `post.md`. None remain open. Miriah's notes sections were empty (author OK to rewrite without notes).

### Concept trace (post.md)

| term | explained at |
|---|---|
| tenant (Acme, Globex) | hook, "each called a tenant" |
| context / context slot / hydration / scoped hydration / principal | "The boundary belongs inside each store" |
| adapter / capability contract | same section, at first use |
| request envelope / ineligible / trusted mediation layer | same section, at first use |
| candidate generation / ranking / top-k / post-filtering | "Filter before results compete", first paragraph |
| policy version | cache paragraph, at first use |
| assembler / slot outcomes | defined just before the diagram |
| `Hydrate`, `p`, `s`, `k` | glossed before the excerpt |
| access-control list (ACL) | freshness paragraph, at first use |
| derived path | **fixed**: now glossed as "an index, summary, or cache built from the source" |
| provenance | closing line, at first use |

### Findings

1. [cohesion, fixed] "every derived path" was used without saying what a derived path is. Added a short gloss.
2. [evidence, note] Every claim traces to the module: the adapter contract fields, ineligible sources or trusted mediation, post-filter influence (ranking, counts, snippets, graph expansion, cache keys, timing), the per-store list, pooled-connection identity and "connect as the user", principal- and policy-aware cache keys, the invalidation triggers, the six slot outcomes, "denied is not no such fact", no retry with a stronger identity, stale index ACLs, and the closing "same attribute JSON" line. There are no new numbers or citations. The scenario is labeled as invented.
3. [evidence, note] The test descriptions in the post match `main_test.go`. The five tests are: post-filter loses the doc, scoped finds it, an unscoped store is ineligible, wrong purpose gives Denied and no match gives Empty, and the cache key is scoped by tenant and policy version.

### Neighbor check

- Bridge in: "I treat personalization as governed data access" restates ch10.01 without depending on it.
- Bridge out: provenance (ch10.03).
- The post stands alone and does not refer to chapters.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled): present. Length 1,337 words (in range).
- Diagram: `diagram-1.png` via absolute raw GitHub URL, with a caption. No mermaid block. `.mmd` and PNG are both committed and unchanged.
- Code: the 15-line excerpt matches `main.go` verbatim. `gofmt -l` is clean, `go vet` passes, and `go test -count=1` passes (5 tests). `go.mod` is present. The post links the example folder.
- `## Guidelines`: six imperative rules.
- Links: all absolute.
- Thumbnail: the title matches `thumbnail.html` ("Authorize Before You Rank"), so it was not re-rendered.
- `substack_draft.py --dry-run`: succeeds with a non-empty body.
- Git: Astra changed only `post.md` (new) and `astra-summary.md`.
