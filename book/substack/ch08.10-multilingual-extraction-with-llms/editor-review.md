## Editor Review — ch08.10-multilingual-extraction-with-llms/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 editor pass on the Astra rewrite, 2026-11-29. Three findings (one bridge, two cohesion) were fixed in `post.md`; no open findings. (The Phase 1 review of `draft.md` is superseded; its fixes carried into the rewrite.)

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Manual review below; line numbers refer to `post.md` after the fixes. No cold-read subagent was run.

| term | first use | explained at | status |
|---|---|---|---|
| extraction | L11 | L11 ("turning text into structured facts") | explained at introduction |
| consequential field | L15 | L27 (fields the application uses for money/policy) | plain enough at first use; made concrete later |
| slice | L19 | L19 | explained at introduction |
| code-switching | L19 | L19 | explained at introduction |
| promotion | L23 | L23 | explained at introduction |
| review set | L25 | L25 | explained at introduction |
| normalization | L27 | L27 ("into the stored numeric form") | explained in context |
| language-neutral identifier, `ex:locatedIn` | L31 | L31 | explained at introduction |
| passage offsets | L35 | L35 | explained at introduction |
| language-detector version | L41 (table) | L53 (language detection) | fixed: was "detector version", ambiguous before detection was discussed |
| output schema | L45 | L45 | explained at introduction |
| route | L49 | L49 | explained at introduction |
| threshold, fallback | L55 | L55 | explained at introduction |
| gate / `Gate` | L57 | L57 | fixed: "the gate" appeared with no antecedent; now "That threshold-and-fallback check is the release gate." |
| `group`, `policy`, `MinCases`, `MinRate`, `Decision` | L67 | L67 | explained before the excerpt |
| shadow | L94 | L94 | explained at introduction |

Introduction order: invented failure (mixed-language refund amount) → extraction → bridge from the validation post → slice + code-switching → promotion → review set → language-neutral identity → preserved source + offsets → evidence record → route → language detection → threshold + fallback → gate → diagram → code → shadowing + correction propagation → guidelines → close.

### Findings (most severe first)

1. [cohesion, fixed] L13: the rewrite dropped the series bridge from the previous post (ch08.09, "Validated Is Not the Same as True"). Added one paragraph naming the series, summarizing that post's claim in one line, and stating this post's question. It does not depend on having read ch08.09.
2. [cohesion, fixed] L57: "The gate" was used without being named. Now defined in the same sentence from the threshold and fallback just introduced.
3. [cohesion, fixed] L41: "detector version" in the evidence table preceded any mention of language detection; now "language-detector version."

### Evidence and neighbor check

- Every claim traces to the module: shared baseline vs. per-slice readiness, quality varying by language/script/document type/domain/prompt language, language-neutral identifiers with multilingual labels (`ex:locatedIn` and its three labels are the module's), expert review of mappings, preserved source text and offsets, route options, translation altering negation, uncertain language ID with multiple/unknown tags, consequence-specific thresholds, fallback options, drift, shadowing across slices, correction propagation through indexes.
- No numbers or citations in the prose. The rewrite removed the example's 0.92/0.58 figures from the body; the thumbnail card still shows them, and they match `go run .` output for the invented data.
- Bridges: opens from ch08.09 (fixed above; ch08.09's close promises exactly this post); closes Chapter 8's extraction run and points to retrieval (ch09).
- Code: the 14-line excerpt matches the loop in `Gate` in `book/examples/ch08.10-multilingual-extraction-with-llms/gate.go`. gofmt clean; `go vet`, `go test` (4 tests), `go run .` pass; output matches the README.
- Length: ~1,420 words excluding front matter and code (target 900–1,600).

### What's working

- The single refund-amount scenario now threads through every section (scope, evidence, route, gate, correction), which makes the argument concrete.
- The evidence-record table answers the data reader's provenance question without widening scope.
- The code section says plainly what the demo does not prove (no benchmark, no statistical guarantee).

### Next step

Mark `ready`.
