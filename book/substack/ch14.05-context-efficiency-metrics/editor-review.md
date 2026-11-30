## Editor Review — ch14.05-context-efficiency-metrics/post.md (Post mode)

### Verdict

**ship**. Phase 3 rerun on the Astra rewrite, 2026-11-30. Two cohesion findings were fixed in `post.md` (see Findings 1 and 2); nothing is still open. Line numbers refer to the fixed `post.md`.

### Concept trace

`term_trace.py post.md` output is saved in `term-trace.txt`; I added ordinary words used as terms of art by reading top to bottom. No cold-read subagent was available in this run.

| term | first use | explained at | status |
|---|---|---|---|
| context | L15 | L15 | explained at introduction |
| context policy | L15 | L15 | explained at introduction |
| context engineering series | L13 | L13 (link) | **fixed**: Astra dropped the series line; restored |
| task class | L21 | L21 | explained at introduction |
| success contract | L21 | L21 | explained at introduction |
| hard constraints | L17 (thesis, "the task's rules") / L23 | L23 | explained at introduction |
| success floor | L23 | L23 | explained at introduction |
| resource vector | L25 | L25 | explained at introduction |
| context efficiency | L27 | L27 | explained at introduction |
| versioned evaluation set | L31 | L31 | explained at introduction |
| task slices | L31 | L31 | explained at introduction |
| held-out tasks, confidence intervals | L33 | L33 | explained at introduction |
| infeasible | L37 | L37 | explained at introduction |
| dominated | L38 | L38 | explained at introduction |
| Pareto frontier | L40 | L40 | explained at introduction |
| companion Go program, policy names | L48 / L54–57 | L48, table | explained at introduction |
| p95 latency | L50 | L50 | explained at introduction |
| `ms`, `c`, `Infeasible`, `removed`, `feasible` | L61 | L61 | explained before the excerpt |
| "the module's measurements" | L84 | never | **fixed**: internal reference leaking to readers; now "the measurements" |
| time to first token | L92 | in context | common vocabulary for the audience |

Introduction order: hook → series/bridge → context → context policy → thesis → task class → success contract → hard constraints → success floor → resource vector → context efficiency → evaluation set → slices → held-out tasks → infeasible → dominated → Pareto frontier → diagram → companion example → excerpt → per-run evidence → guidelines → close.

### Findings (most severe first)

1. [cohesion, fixed] L13: the rewrite removed the series line and the bridge from the previous post (ch14.04, "Cheap Routes Need Acceptance Tests"). Restored one sentence on series membership and one bridging sentence that stands alone without the earlier post.
2. [cohesion, fixed] L84: "the module's measurements" leaked the book's working context. Now "the measurements".
3. [evidence, note] Hook numbers (more than two thirds, three runs), the table, 0.90/0.93 floors, and 3000 ms are invented and the post says so (L11, L48, L80). They match `book/examples/ch14.05-context-efficiency-metrics/frontier.go` (12,000 → 3,500 tokens is a 71% drop).
4. [argument, note] L74: "compares exactly the six numeric columns" matches `Dominates` in `frontier.go` (success, authorization violations, p95, cost, input tokens, review minutes). `scoped-retrieval` really does tie on authorization and beat `full-context` on the other five.
5. [evidence, note] The rewrite dropped the DSPy paragraph and added per-run measurement levels, freshness, and review/recovery attribution. All of those (critical-path instrumentation, time to first token, queue time, cache age, rerank, precompute vs lazy, recovery cost, held-out evaluation, confidence intervals, slices) appear in the ch14.05 module. No new claims.

### Checklist (Phase 3)

- Front matter: title, subtitle, module, mood, scheduled — present. Title matches `thumbnail.html`, so the thumbnail needs no re-render.
- Length: about 1,480 body words (900–1,600).
- Stands alone; no "as we saw in Chapter N".
- Diagram: `diagram-1.png` embedded via absolute raw GitHub URL with an italic caption; no ```mermaid block; `diagram-1.mmd` and `.png` exist and are unchanged since the last commit.
- Code: 8-line excerpt matches `frontier.go` L65–72 verbatim; `go.mod` present; `gofmt -l .` clean, `go vet .` and `go test .` pass, `go run .` prints the decisions the post describes. Post links to the example folder.
- `## Guidelines`: six imperative, testable rules, each traced to a section.
- Links all absolute.
- Miriah's notes: all three review files have empty notes sections, so there was nothing to apply.
- `git diff`: before this pass Astra changed only `post.md` (new) and `astra-summary.md`; `term-trace.txt` and this file are editor outputs.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### What's working

- The hook, table, and code show the same failure: the cheapest policy is the one that leaked.
- The table makes the dominance and gate steps checkable by hand.
- The honesty paragraph (L80) clearly separates selection logic from statistical evidence and from an authorization test.
- The close states the thesis in one line and points to the next post (extraction, accepted assertions).

### Next step

Mark `ready`.
