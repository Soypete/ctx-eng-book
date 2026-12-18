## Editor Review — ch08.04-knowledge-graph-tradeoffs/post.md (Post mode, Phase 3)

### Verdict

**ship** (2026-11-29, after one in-place fix). The Astra rewrite dropped the bridge from the previous post; restored it from `draft.md`. No open cohesion findings.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates in `term-trace.txt`. Line numbers refer to the fixed `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph | L9 (hook) | L19 (nodes and edges) | ok: everyday sense in the hook, defined at the first section |
| context engineering series | L100 (close) | L100 | ok: named with its one-line description |
| traversal | L19 | L19 | explained at introduction |
| competency questions | L23 | L23 (questions paired with known answers) | explained at introduction |
| transitively | L23 | L23 | explained at introduction |
| recursive SQL | L27 | L27 ("repeatedly follows relationships") | explained at introduction |
| embeddings / keyword search / reranker | L27 | L27 | glossed in-line |
| validity intervals | L29 | L29 | explained at introduction |
| derived state | L33 | L33 | explained at introduction |
| graph projection | L33 (before the diagram) | L33 | explained before the diagram uses it |
| provenance | L35 | L35 | explained at introduction |
| precision / recall | L47 | L47 | explained at introduction |
| unauthorized expansion | L49 | L49 | explained at introduction |
| companion Go program | L56 | L56 | explained at introduction |
| `Source`, `Projection`, reverse adjacency list | L61 | L61 | explained before the excerpt |
| `Decide` | L77 | L77 | explained at introduction |

Rewrite dropped the ontology/reasoner/SPARQL aside and the `Score` excerpt, so those terms no longer need glosses. No term of art is used before its explanation.

### Findings (most severe first)

1. [cohesion, fixed] Bridge from previous post (ch08.03) was missing in `post.md`. Restored the draft's line after the hook ("a precise edge can still connect the wrong entities ... should you build the graph at all?").
2. [evidence, ok] Claims checked against the module: derived-state lifecycle list (sync, deletion propagation, provenance, versioning, recovery), "a stale graph can be more persuasive" (worded as the hook), measurement list (path precision/recall, identity errors, freshness lag, unauthorized expansion, latency, operator effort, downstream success), cross-domain contract items (identifier mappings, relationship meaning, permitted direction). No numbers or citations in the post.
3. [code, ok] The post's description of `Decide` (checks recall gain and rebuilt precision vs. pilot precision, not pilot precision vs. baseline) matches `main.go` L129–137. Stale run text (recall stays 1, precision falls to 0.5, rebuild restores) matches `go run .` output.
4. [flow, minor] "Put ownership on the bill" repeats some of the lifecycle list from "Treat every copied relationship as work"; acceptable as the cost-side restatement.

### Neighbor check

- Bridge from previous (ch08.03): restored, L15.
- Bridge to next (ch08.05): closing sentence asks whether a chosen graph is populated enough to answer its questions.
- Stands alone: no "as we saw in Chapter N" references.

### Code check

The 8-line `Build` excerpt matches `book/examples/ch08.04-knowledge-graph-tradeoffs/main.go` L72–79 verbatim. `gofmt -l .` clean; `go vet .`, `go test .`, `go run .` pass.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled): present.
- Length: ~1,370 words (900–1,600).
- Diagram: `diagram-1.png` as an absolute raw GitHub URL with caption; `.mmd` and PNG exist; no mermaid block.
- Excerpt ≤15 lines, matches the example, links to the example folder.
- `## Guidelines`: 6 imperative rules, each traceable to a section.
- Links: all absolute.
- Miriah's notes: none in any review file (rewrite proceeded without notes).
- Astra touched only `post.md` (`astra-summary.md` is empty).
- Thumbnail title matches `post.md` title; no re-render needed.
- `scripts/substack_draft.py --dry-run`: passes with a non-empty body.
