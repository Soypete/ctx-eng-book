## Editor Review — ch14.08-cost-aware-extraction-pipeline-design/post.md (Post mode)

### Verdict

**ship**. Phase 3, 2026-11-30, rerun against Astra's `post.md`. No cohesion findings. Two minor notes remain for the author (4, 5 below). The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`. The raw candidates are in `term-trace.txt`. The manual review is below. Line numbers refer to `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| extraction configuration / dashboard (hook) | L9 | L13 (the unit the post wants on the dashboard) | fine for a hook |
| cost per accepted assertion | L13 | L13 ("a structured claim that survived validation and was approved for use") | explained at introduction |
| extraction pipeline, assertion | L17 | L17 | explained at introduction |
| entity resolution | L19 | L19 ("Acme Corp" vs "ACME") | explained at introduction |
| validation, schema, policy, grounding | L19 | L19 | explained at introduction |
| promotion | L19 | L19 | explained at introduction |
| stage ledger / the ledger | L25 | L25 plus table | explained at introduction; "the ledger" at L45 refers back to it |
| lineage | L39 | L39 | explained at introduction, two lines before the diagram |
| lifecycle cost, accounting window | L47 | L47 | explained in context |
| evaluation set, slice, recall, precision | L55 | L55, in that order | explained at introduction |
| release record | L59 | L59 | explained before the code comment at L72 uses it (was a minor ordering note in Phase 1; now resolved) |
| companion Go program, `Run`, constraints | L63 | L63 ("constraints are recall floors") | explained at introduction |
| frontier | L65 | L65 (dominance defined in plain words) | explained before the excerpt uses it |
| `cs`, `ok`, `d` | L67 | L67 | explained before the excerpt |
| stable content identifier, cache key versions | L91 | L91 | explained in context |
| backpressure, per-tenant limits | L95 | L95 | explained at introduction |
| ablation, reranking | L97 | L97 | explained at introduction; the table's "result ranking" (L35) is plain English |
| LLM | L97 | not explained | common vocabulary |

Introduction order: invented hook (labeled) → thesis unit (cost per accepted assertion) → extraction pipeline and assertion → resolution / validation / grounding / promotion → stage ledger → lineage + diagram → accounting caveat → evaluation set / slice / recall / precision → release record → companion program and constraints → frontier → excerpt → caching and versioned keys → backpressure → ablation → guidelines → close and bridge.

### Findings (most severe first)

1. [evidence, checked] Every claim maps to `ch14.08-cost-aware-extraction-pipeline-design.md`: the seven-stage ledger, lineage and reconciliation for corrections/deletions/schema or policy changes, versioned cache keys, backpressure and per-tenant limits, the lifecycle cost components (false positives, missed assertions, resolution errors, review, rebuilds), "accuracy is not interchangeable", release-record contents, ablations, and "report the frontier rather than hiding judgment inside a blended score". No numbers or citations were added.
2. [evidence, note] L47–49: the accounting-window and shared-work attribution caveat, and the precision definition at L55, are Astra's additions, not module text. Both are worded as the author's method, carry no numbers, and follow from the module's "accounts for failure and maintenance". Acceptable.
3. [argument, checked] L63–65 and L81: the post now states honestly that the example's constraints are recall floors only and that a frontier is not permission to ship. This matches `ledger.go`.
4. [flow, minor] L49: "The example below" points to a program introduced two sections later (L63). Readable as is; "The companion example later in this post" would be more precise. Author's call.
5. [voice, minor] L11: the "That story is invented" label is kept, as the Phase 1 review asked.

### Evidence and neighbor check

- Bridges: L13 sets the unit without depending on ch14.07; L108 points to the next post (diagnosing whether a failure is really a model problem before fine-tuning), which matches ch15.01. The series link is absolute.
- Code: the 13-line excerpt (L69–83) matches `Decide` in `book/examples/ch14.08-cost-aware-extraction-pipeline-design/ledger.go` (L78–90) verbatim. `gofmt -l .` is clean; `go vet ./...` and `go test ./...` pass.
- Diagram: `diagram-1.mmd` and `diagram-1.png` are unchanged and committed; the post embeds the PNG by raw GitHub URL with a caption (L41–43). No mermaid block.
- Miriah's notes: all three sections are empty by design (the author approved a rewrite without notes; see `astra-prompt.md`).
- Cold-read subagent: not run (batch agent cannot spawn subagents).

### What's working

- One argument throughout: price the accepted assertion across the lifecycle, and keep acceptance requirements fixed while you compare.
- Every term of art is defined at or before first use, including the excerpt's variables.
- Six imperative, testable guidelines, each traceable to a section.
- 1,458 words, within 900–1,600.

### Next step

Mark `ready`; Miriah may optionally take note 4.
