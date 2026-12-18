## Editor Review — ch14.01-token-and-context-economics/post.md (Post mode, Phase 3)

### Verdict

**ship.** Phase 3 rerun on Astra's `post.md`. Three cohesion findings were fixed in `post.md` during this pass; none are open. All three persona `## Miriah's notes` sections are empty, so the rewrite ran without notes (author OK). The draft-stage review (seven findings, all fixed) is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`, then read it top to bottom. No cold-read subagent ran in this pass.

| term | first use | explained at | status |
|---|---|---|---|
| reliability target | ¶2 | ¶2 ("the standard we set for an acceptable result") | explained at introduction |
| agent loop (previous-post bridge) | ¶3 | ¶3 ("a model calling tools and deciding what to try next") | fixed (Astra dropped the bridge; restored) |
| token / context | "A call is not a completed task" ¶1 | same sentence | explained at introduction |
| cost per success / terminal outcome | same section | defined in place, formula follows | explained at introduction |
| semantic version / policy version | "Keep the pipeline on the bill" | next sentence | explained in context |
| "source module" / "the module" | "Keep the pipeline on the bill" | — | fixed (book-internal word; now "the book chapter behind this post" / "that chapter") |
| context window | "Make the budget an admission check" | same sentence | explained at introduction |
| output reserve | same section | same sentence | explained at introduction |
| required evidence | same section | "the material the task cannot be done correctly without" | explained at introduction |
| silent truncation / compaction | after diagram | in place | explained at introduction |
| `b`, `items`, `Required`, `admitted`, `left`, `dropped` | code section | prose before and after the excerpt | explained in context |
| lean / full policy | accounting paragraph | same sentence | explained at introduction |
| tokenizer | accounting paragraph | same sentence | explained at introduction |
| prompt prefix reuse | "Test usefulness separately from fit" | same sentence | explained at introduction |

Introduction order: invented failure → reliability target → bridge from the loop post → token, context → cost per call vs. completed task → cost per success, terminal outcome, defining "acceptable" → pipeline costs and versions → cost-record table → context window, output reserve, required evidence → diagram → silent truncation, compaction → Go excerpt → lean vs. full arithmetic and its limits → fit vs. usefulness, prefix reuse → evaluation on representative tasks → guidelines → bridge to retrieval/tool/latency costs.

### Findings (most severe first)

1. [cohesion, fixed] Astra's rewrite dropped the bridge from the previous post (ch13.04, "Your Agent Loop Needs an Exit Policy"). Restored as one paragraph after the hook, reusing the draft's wording; the series link moved there.
2. [cohesion, fixed] "The source module ... calls for" and "The module doesn't prescribe" leaked book vocabulary. Now "the book chapter behind this post" and "that chapter".
3. [cohesion, fixed] With the series link now in the bridge, the closing line links it once only ("Next in the series").
4. [evidence, note] No external numbers. The hook and the example's rates, token counts, and outcomes are labeled invented. Claims trace to the module: reliability target, cost per successful outcome and its formula, lifecycle cost list, source/semantic/policy/terminal-outcome attribution, versioned pricing, output reserve and admission reasons, silent truncation, summaries as non-lossless with provenance, tokenizer with safety margin, fit vs. usefulness (latency, serving memory, positioning), stable prefixes, representative-task evaluation. The table and "no allocation formula" sentence are the author's framing and say so.
5. [accuracy, note] The claims about the example match the code: failed attempts go to review and still count as successes (`workload` sets `Success: true`); lean loses per success with four reviews vs. one, and `TestSmallerWinsWhenOutcomesHold` removes the tail.

### Neighbor check

- Previous (ch13.04): bridge restored; the hook does not reuse that post's material.
- Next (ch14.02, Retrieval, Tool, and Latency Costs): the close points to retrieval, tool calls, and latency as a cost.

### Phase 3 checklist

- Front matter: title, subtitle, module, mood, scheduled present. Body ~1,480 words (900–1,600). Stands alone.
- Diagram: `diagram-1.png` embedded by absolute raw GitHub URL with caption; `diagram-1.mmd` and PNG exist; no mermaid block; Astra did not change the diagram.
- Code: 12-line excerpt matches `economics.go` `Admit` verbatim; `book/examples/ch14.01-token-and-context-economics/` has `go.mod`, `gofmt -l` clean, `go vet` and `go test` pass; the post links the folder.
- `## Guidelines`: six imperative rules, each traceable to a section.
- Links all absolute. No new unsupported claims. Miriah's notes: none to apply.
- `git diff --stat`: Astra changed only `post.md` (new) and `astra-summary.md`.
- Thumbnail title matches `post.md` title; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
