## Editor Review — book/substack/ch07.03-freshness-consistency-and-partial-failure/post.md (Post mode, Phase 3)

### Verdict
ship. The Astra rewrite keeps every term defined before use, keeps both series bridges, and adds no claims outside the module. No fixes were needed in `post.md`.

(The first-pass review of `draft.md` is in git history. Miriah's notes sections were empty, and the author approved the rewrite without notes.)

### Concept trace (post.md)
| term | first use | explained at | status |
|---|---|---|---|
| authority | hook, para 2 | same sentence ("the system whose state governs that field") | ok |
| context assembly pipeline / retrieval plan / context / manifest | bridge para | same paragraph | ok |
| partial failure | para 4 | same sentence (em-dash gloss) | ok |
| effective / retrieval / event time, source version or snapshot, indexed or transformed time | "Fresh enough" section | each defined inline | ok |
| freshness policy | "Fresh enough" section | same sentence | ok |
| required / optional / degrading / deadline | para just before the diagram | same paragraph | ok; the diagram and its caption come after it |
| version token / conditional write | consistency section | in context | ok (conditional write is common vocabulary for this audience) |
| outcomes `empty` … `conflict` | table | table rows | ok |
| transient / backoff / jitter | retry section | in context | ok |
| `Input`, `Result`, `i == 0`, `err`, `src`, `res` | code section | the sentences before the excerpt | ok |
| incorrect proceed decisions | testing paragraph | same sentence | ok |
| hydration coverage | closing bridge | "a metric I'm proposing for…" | ok; matches ch07.04's "proposed metric" status |

### Findings (most severe first)
1. [evidence] Checked the post's technical claims against the module: the five times, version tokens and conditional writes, jitter and retry guidance, replicas and "first response wins," quarantining invalid responses, hiding internal topology from users, the refund and tracking-link example, and incorrect proceed decisions all appear in the module. No new numbers or citations. → none.
2. [code] The 6-line excerpt matches `book/examples/ch07.03-freshness-consistency-and-partial-failure/main.go` (L117–122) exactly. The post's description of the example's scope (an age check only; no snapshots or conditional writes) is accurate, and the listed test coverage matches the seven `Test*` functions. → none.
3. [altitude] About 1,520 words including the table, code, and guidelines. That is within the 900–1,600 range. → none.
4. [cohesion] The post stands alone: no "as we saw in Chapter N." The previous-post bridge defines everything it uses. → none.

### Cohesion with neighbors
- From ch07.02 (context assembly pipelines): the bridge paragraph defines pipeline, plan, context, and manifest.
- To ch07.04 (hydration coverage and retrieval success): the closing line, keeping the "proposed" qualifier.

### Phase 3 checklist
- Front matter present (title, subtitle, module, mood, scheduled): yes.
- Diagram: absolute raw GitHub image link with a caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` are committed and were not changed by Astra.
- Code: excerpt ≤15 lines, links to the examples folder; `go.mod` present; gofmt clean, `go vet` and `go test` pass.
- `## Guidelines`: 6 imperative rules.
- Links: all absolute.
- Title matches `thumbnail.html` ("Fast Is Not Fresh"), so no thumbnail re-render was needed.
- Astra changed only `post.md` and `astra-summary.md`.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
