## Editor Review — ch14.02-retrieval-tool-and-latency-costs/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Nine cohesion findings were fixed in the draft in place (listed below); no open cohesion, argument, or evidence findings. Draft is 1,589 words, inside the 900–1,600 range with little headroom: Astra should cut, not add.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below (no subagent cold read was available in this run; the trace was done by reading top to bottom as a stranger). Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| context engineering / the series | L14 | L14 | explained at introduction |
| retrieval | L12 | L18 (ordinary meaning in L12 is enough to follow) | ok |
| tool | L10 ("shipping tool") | L18 | ok: plain-English use first, definition before the argument depends on it |
| re-sort / reranking | L10 (plain words) / L52 | L52 ("re-scoring candidates with a slower, more careful model") | fixed (hook used "reranking"/"reranker" undefined) |
| critical path | L20 | L20 | explained at introduction |
| context assembly | L22 | L22 | fixed (was never explained) |
| time to first token | L22 | L22 | fixed (was never explained) |
| dependency | L24 | L24 ("every retrieval or tool call the request waits on") | fixed (was never explained) |
| fail closed | L26 | L26 | fixed (gloss tightened) |
| required / optional / deferrable | L26–28 | L26–28 | explained at introduction |
| task class | L36 | L36 (examples given) | fixed (was never explained) |
| p50 / p95 / p99 | L36 | L36 | explained at introduction |
| companion example | L38 | L38 (linked, "a small runnable program") | fixed (was used at L38, linked and explained only at L73) |
| candidates | L46 | L46 | fixed (was never explained) |
| retrieval boundary | L30 (alt text), L42 (heading) | L46 | fixed (was never explained in prose) |
| tenant / policy version | L30 / L46 | L46 (policy version glossed; tenant is common SaaS vocabulary) | fixed |
| chunking | L52 | L52 | fixed (was never explained) |
| `top_k` | L54 | L54 | explained at introduction |
| judged tasks | L54 | L54 | explained at introduction |
| `Assemble`, `CacheKey` | L48, L73 | in context (`CacheKey` "includes all three"; `Assemble` "applies each dependency's policy") | ok |
| provenance | L84 (code comment) | L89 | ok: the comment is readable without it and L89 defines it right after the excerpt |
| sub-agents (close) | L102 | replaced with "handing parts of a task to separate model calls" | fixed (jargon in the bridge) |

Introduction order: failure scene → argument (two budgets) → series/context engineering → retrieval, tool → critical path → stage trace → dependency + three policies → diagram → percentiles and the tail → companion example (numbers) → cost of batching/caching/fan-out → authorization in the retrieval boundary (candidates, policy version, cache key) → retrieval lifecycle (chunking, reranking, top_k, judged tasks) → tool expected cost and bounded results → code excerpt → provenance → tests → guidelines → close and bridge.

### Findings (most severe first)

1. [cohesion, fixed] L10/L52: the hook said "reranking the results" and "the reranker" with no explanation. Hook now says "re-sorting the hits with a second model"; L52 defines reranking where the lifecycle uses the term.
2. [cohesion, fixed] L38/L73: "the companion example" was used for the percentile numbers before it was linked or described. The link and a one-clause description moved to L38; L73 now refers back to it.
3. [cohesion, fixed] L24: "dependency" carried the core policy idea without a definition. Now defined in the same sentence.
4. [cohesion, fixed] L46: "candidates", "retrieval boundary", and "policy version" were used without a plain-words explanation. Each now has one.
5. [cohesion, fixed] L22, L36, L52: "context assembly", "time to first token", "task class", and "chunking" now have short glosses.
6. [cohesion, fixed] L102: the bridge to the next post used "sub-agents" undefined; reworded to plain language.
7. [evidence, note] L36–38, L67: every number (400 ms, 4 s, 508 ms mean, 2 s deadline, 10.5 vs 25 units, 150 ms branches) comes from the companion example and is labeled invented. The module itself has no numbers; the post adds none outside the example.
8. [voice, minor] L10: "Here is the invented version I keep running into" is a little awkward (an invented scene that keeps happening). Author's call; it does flag the scene as illustrative, which the guidelines require.

### Evidence and neighbor check

- Module support: end-to-end deadline; critical path vs sum; traced stages (queue, assembly, retrieval, TTFT, generation, tools, validation, persistence); per-dependency deadline with required/optional/deferrable policies; p50/p95/p99 by task class; batching, caching, fan-out trade-offs; authorization before candidate generation/ranking and in the cache key; retrieval lifecycle cost; chunk size and `top_k` caveats; tuning against judged tasks; the expected tool cost formula; typed, bounded results; budgets on calls, bytes, wall time, effects; "one expensive or destructive call can matter more than ten cheap reads"; "without deleting evidence". All present in the module.
- Bridges: opens from ch14.01 ("The last post priced context per successful outcome instead of per token", which matches that module's argument and avoids its cheap-first-attempt hook); closes pointing to ch14.03 (one-shot, loops, delegation; extra attempts earn their cost through measured failure reduction), matching that module's outline. The ch14.01 draft did not exist at the time of this pass, so the bridge was written from its outline.
- Code: the 11-line excerpt matches `book/examples/ch14.02-retrieval-tool-and-latency-costs/main.go` (the `switch` in `Assemble`); `gofmt -l .` clean, `go vet .` and `go test .` pass, `go run .` prints the omission, the 508 ms mean vs 4 s p99, and 10.5 vs 25.0.
- Diagram: `diagram-1.mmd` with brand role classes, one `focus` node; exported to `diagram-1.png`; post embeds the raw GitHub URL with a caption.
- Thumbnail: `thumbnail.html` (orange ground, title left in three lines, broken PedroBot on the cyan disc, card "ANSWER: CORRECT / P99: 4s · DEADLINE: 2s") rendered to `thumbnail.png`; no overlaps.

### What's working

- One argument from hook to close: retrieval and tools spend the deadline and the lifecycle budget, so both need explicit policy.
- The required/optional/deferrable split gives readers a decision they can make this week, and the diagram and code show the same split.
- The mean-vs-p99 example makes "averages hide the tail" concrete with numbers the reader can reproduce.
- The close restates the reliability takeaway (don't optimize away required evidence) without "In conclusion".

### Next step

Send `draft.md` to the three persona reviews (step 5).
