## Editor Review — ch08.05-instance-coverage-and-ontology-population/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 editor pass on Astra's `post.md`, 2026-11-29. One cohesion finding (dropped bridge from the previous post) was fixed in `post.md`; no open cohesion, argument, or evidence findings. Line numbers refer to `post.md` after the fix. The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Manual review:

| term | first use | explained at | status |
|---|---|---|---|
| schema | L9 | common engineering vocabulary | ok |
| derived relationship / classroom | L11 | L11 ("had to be derived from enrollment data") | explained at introduction |
| knowledge graph | L13 | L13 | explained at introduction |
| ontology, class, instance | L19 | L19 | explained at introduction |
| authoritative source / derivation rule | L23 | L23, in context | ok |
| competency question | L31 | L31 | explained before the coverage table |
| denominator, scope, tenant | L29, L42 | L33–42 | explained at introduction ("A tenant is the customer or organization…") |
| `CourseOffering`, required path | L48 | L48–50 | explained at introduction |
| `PathCoverage`, `src`, `s`, `offerings`, `order`, `r`, `active` | L54 | L54, L70 | explained right after the excerpt |
| ingestion contract | L78 | L78 | explained at introduction |
| provenance | L87 | L87 | explained at introduction |
| hydration, slot | L95 | L95 | defined before the diagram |
| gold set | L103 | L103 | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] L15: Astra dropped the draft's bridge from ch08.04 ("a knowledge graph has to earn its cost against a simpler, source-backed baseline"). Restored as a new paragraph after the knowledge-graph definition, so the term is defined before the bridge uses it. Matches ch08.04's close, which points to "whether a chosen graph is populated enough to answer the questions you built it for."
2. [altitude, note] L72: the post states the example's limits (no assignment/due-date reconciliation, branch-order-dependent missing-hop label). Keep it: it prevents the excerpt from being read as an answer-correctness check, which the reviewers asked for.
3. [voice, note] L44: "These are proposed engineering metrics, not settled standards." Keep; the module presents the four views as "useful views", not standards, and it appears once.

### Evidence and neighbor check

- Every claim traces to the module: missing classroom relationship in an education graph; design vs. population as separate tasks; source/derivation/declared-unpopulated rule; the instances/classes ratio and 25,000 percent example; the four coverage views and their scope requirements; counts, samples, or bounds; "a million Student nodes"; the required path and population-monitoring checks; ingestion-contract fields; provenance on derived edges, correction and deletion propagation, "ungoverned source of truth"; per-relationship materialization tradeoff; population vs. hydration with both failure examples; gold-set cases and the test list; fingerprinted case sets and recording which metric held a release (module's DeepEval reference, stated without the citation).
- The post's close uses "in scope" where the module says "authorized"; the body develops scope (tenant, cutoff, eligibility), not authorization. Kept.
- No "as we saw in Chapter N"; hydration is defined in the post.
- Bridges: opens from ch08.04 (restored, L15); closes to ch08.06 (property completeness and quality), consistent with the module's last line.
- Code: the 12-line excerpt matches the source loop in `PathCoverage` in `book/examples/ch08.05-instance-coverage-and-ontology-population/coverage.go` verbatim. `gofmt -l .` clean; `go vet .`, `go test .`, `go run .` pass; the run prints `homework-due path: 1 of 4 eligible (25%)` with 4 of 4 student nodes, matching the thumbnail card.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### What's working

- One argument hook to close: a populated, source-backed path measured against a scoped denominator is the readiness test; node counts are not.
- The coverage table and contract table give each view and field a concrete meaning for `enrolled_in`.
- The population/hydration split names which subsystem to fix, and the diagram labels the two boundaries.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`.
