## Editor Review — ch14.08-cost-aware-extraction-pipeline-design/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 step 4, 2026-11-29. Cohesion findings 1–6 below were fixed in `draft.md`. No cohesion findings remain open. Two minor notes (7, 8) are left for the author and Astra.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`. The raw candidates are in `term-trace.txt`. The manual review is below. Line numbers refer to `draft.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph | L8 (hook) | not explained | common enough for the audience; the hook needs only "a graph of companies", and L20 shows a duplicate company |
| LLM | L12 | not explained | common vocabulary |
| assertion / accepted assertion | L12 (thesis) | L12 gloss ("a fact that survived validation"), full definition L16 | fixed (was used before explained) |
| extraction pipeline | L16 | L16 | explained at introduction |
| entity resolution | L20 | L20 | explained at introduction |
| validation, schema, policy | L21 | L21 (schema and policy now glossed) | fixed (schema and policy were unexplained) |
| grounding | L21 | L21 | explained at introduction |
| promotion | L22 | L22 | explained at introduction |
| stage ledger / the ledger | L28 | L28 ("I call this a stage ledger") plus the table | explained at introduction |
| lineage | L40 | L40 (next sentence walks evidence back to its source) | explained in context |
| stable content identifier | L50 | L50 (lets you skip unchanged inputs) | explained in context |
| cache key versions | L52 | L52 | explained at introduction |
| backpressure, per-tenant limits | L54 | L54 (in context) | acceptable for engineers |
| lifecycle cost per accepted assertion | L58 | L58 | explained at introduction |
| evaluation set, slice, recall, constraint | L62 | L62, in that order | fixed (slice and evaluation set were used before the parenthetical that explained them; recall was never explained) |
| companion example, `Run`, `cs`, `ok`, `d` | L64 | L64 | fixed (excerpt variables were unexplained) |
| frontier | L79 (code identifier) | L82 | explained right after the excerpt |
| release record | L69 (code comment) | L90 | minor: a code comment uses it before the prose explains it; the comment is still readable |
| ablation | L88 | L88 | explained at introduction |
| reranking, chunking | L88 | L88 | fixed (reranking was in the table unexplained; the table now says "ranking", and L88 explains both) |
| contract (from the previous post) | L12 | n/a | fixed (replaced with "accuracy requirements"; the reader can't be expected to know the previous post's term) |

Introduction order: invented hook → bridge + thesis (accepted assertion) → extraction pipeline and assertion → resolution / validation / grounding / promotion → stage ledger → lineage + diagram → caching and versioned keys → cost per accepted assertion → evaluation set / slice / recall / constraint → code (constraints filter, cost ranks, frontier) → ablations and release record → evolve from evidence → guidelines → close.

### Findings (most severe first)

1. [cohesion, fixed] L12: the thesis used "accepted assertion" four lines before L16 defined an assertion. A short gloss was added at L12.
2. [cohesion, fixed] L60–62: "slices of an evaluation set" came before the definition, and "recall" was never defined. These are now a separate paragraph in the order evaluation set → slice → recall → constraint.
3. [cohesion, fixed] L21: "the schema, the policy" were used as if the reader knew this pipeline's schema and policy. Each now has a parenthetical gloss.
4. [cohesion, fixed] L37/L88: "reranking" and "chunking" were AI jargon with no explanation. The table now says "ranking", and the ablation sentence explains both.
5. [cohesion, fixed] L64: the excerpt used `cs`, `ok`, and `d` with no introduction. One sentence before the code now names them.
6. [cohesion, fixed] L12: "meets its contract" depended on the previous post's framing. It now says "accuracy requirements".
7. [argument, fixed] L82: "Cost breaks ties" misdescribed the code. Cost ranks every feasible run; it doesn't only break ties. Now reads "Cost then ranks only the configurations that are allowed to ship."
8. [evidence, note] L60: the example contrasting a search-snippet date with a compliance relation is mine, not the module's. The module states the principle ("accuracy is not interchangeable across classes"). The example is illustrative and has no numbers. I deliberately didn't reuse ch14.07's "date used to release funds" example, so the post doesn't repeat the previous one.
9. [voice, minor] L8: "someone spent a weekend rebuilding indexes" is invented color in the hook, and L10 labels the story as invented. Keep the label if Astra edits the hook.

### Evidence and neighbor check

- Module support: stage ledger and its seven stages, artifact lineage, reprocessing for corrections, deletions, and schema/policy changes, stable content identifiers, cache keys with source/extractor/schema/policy versions, backpressure and per-tenant limits, cost per accepted assertion including review/false positives/rebuilds, ablations (reranking, chunking, routing away from the LLM, review threshold), release records, frontier instead of a blended score, evolving from evidence, and the closing "versioned policy" line. All of these come from `ch14.08-cost-aware-extraction-pipeline-design.md`.
- No real numbers or citations. The code's costs and recall values are invented, and the README says so.
- Bridges: opens from ch14.07 (routing each assertion type to the cheapest method that meets its requirements). The ch14.07 draft doesn't exist yet, so the bridge was written from the module and its outline, and doesn't reuse its hook or example. The post closes pointing to ch15.01 (diagnosing whether a failure is really a model problem before reaching for fine-tuning), which matches that module's outline.
- Code: the 13-line excerpt matches `Decide` in `book/examples/ch14.08-cost-aware-extraction-pipeline-design/ledger.go` verbatim, including the two why-comments. `gofmt -l .` is clean, and `go vet .`, `go test .` (4 tests), and `go run .` pass.
- Cold-read subagent: not run, because this batch agent can't spawn subagents. The persona reviewers in step 5 act as the cold read.

### What's working

- One argument from hook to close: price the accepted assertion across the whole pipeline, not the extractor.
- The tests prove the post's claims: the cheapest extract stage gives the worst cost per accepted assertion, the cheapest config per accepted assertion is still rejected for a missed slice, and conflicting constraints produce a frontier.
- The diagram caption makes the reprocessing loop the thing to notice.
- Six imperative, testable guidelines, each traceable to a section.
- 1,509 words, within the 900–1,600 range.

### Next step

Hand `draft.md` to the three persona reviewers (Phase 1 step 5).
