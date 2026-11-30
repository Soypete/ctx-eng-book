## Editor Review — ch17.02-retrieval-and-tool-evaluation/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-30. One cohesion finding (missing bridge from ch17.01) fixed in place. No open cohesion, argument, or evidence findings. Single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`, regenerated from `post.md`).

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| retrieval, candidates, route | L17 | L17 | explained at introduction |
| required evidence, evidence unit | L19 | L19 | explained at introduction |
| recall, candidate / admission recall | L21–24 | L21–24 | explained at introduction |
| admission | L24 | L26 | glossed two lines later inside the same list; acceptable |
| the example (invented support assistant) | L28 | L28, L30 | explained in context; fixtures glossed |
| authorization / authority | L36 | L36 | explained at introduction |
| provenance | L40 | L40 (inline gloss) | explained at introduction |
| relevance judgment, unjudged | L44 | L44 | explained at introduction |
| ablation, oracle evidence | L59 | L59 | explained at introduction |
| operation, tool | L67 | L67 | explained at introduction |
| idempotency key, postcondition, provider | L71 | L71 | explained at introduction (diagram after the definitions) |
| trace, evaluation case | L81 | L81 | explained at introduction |
| `c`, `t`, `Actor`, `Provider` | L83 | L83 | glossed before the excerpt |
| diagnostic replay | L104 | L104 (inline gloss) | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] Hook: no bridge from ch17.01 ("A Better Average Is Not Permission to Ship", whose close points to this post). Added one sentence to paragraph 2 connecting the two without depending on it.
2. [evidence, note] Astra removed the example's percentages from the prose; the post now carries no numbers. All claims (staged boundaries, recall denominators, unjudged labels, authority vs. relevance, provenance/freshness, oracle/no-retrieval/per-route ablations, idempotency, postconditions, deadlines/retry/ambiguous outcomes, sandboxed providers, replay without live effects) appear in the module. "Delayed state visibility" appears only as a disclaimer of what the example does not model.
3. [argument, note] The example's limits are stated three times (fixtures, deterministic stand-in model, simulated provider). Slightly repetitive, but each disclaimer guards a different claim; kept.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled) present; ~1,450 words; stands alone.
- Diagram: absolute raw GitHub image link with caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` both exist and are committed; Astra did not change the diagram.
- Code excerpt: 13 lines, matches `firstFailure` in `book/examples/ch17.02-retrieval-and-tool-evaluation/main.go`; `go.mod` present; `gofmt -l .` clean, `go vet .`, `go test .` pass; `go run .` output matches the post (lexical-only fails at candidate retrieval, lexical+vector fails at final admission, oracle 1.00; provider ack without effect caught at postcondition). Post links to the folder.
- `## Guidelines`: six imperative rules, each traceable to a section.
- Links all absolute. Miriah's notes were empty in all three reviews (author OK to rewrite without notes).
- Astra changed only `post.md` and `astra-summary.md`.
- Thumbnail title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- Bridges: opens from ch17.01 (added), closes to ch17.03 regression scenarios.
