## Editor Review — ch13.03-durable-and-event-driven-execution/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 editor pass on Astra's `post.md`, 2026-11-30. One cohesion finding fixed in `post.md`; none open. Line numbers refer to the current `post.md`. (The Phase 1 pass on `draft.md`, 2026-11-29, fixed four cohesion findings; see git history.)

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Single-read manual review below.

| term | first use | explained at | status |
|---|---|---|---|
| worker | L9 | L9 ("the background process running the job") | explained at introduction |
| agent, harness | L13 | L13 | explained at introduction |
| side effect, idempotency key, checkpoint | L21 | L21 | explained at introduction |
| concurrency version / conditional update | L27 table | L32 | acceptable: table row, defined in the sentence right after the table |
| event | L32 table | L34 | acceptable: same pattern |
| provenance | L34 | L34 | explained at introduction |
| artifact rule ("the module's") | L36 | — | fixed: referred to a book module the Substack reader hasn't seen; rephrased as the author's own rule |
| dispatched | L42 | L42 | explained at introduction, before diagram and `StepDispatched` |
| ambiguous outcome | L44 | L44 | explained at introduction |
| reconciliation | L46 | L46 | explained at introduction |
| at-least-once delivery, exactly once | L56 | L56 | explained at introduction |
| transactional outbox | L58 | L58 | explained at introduction |
| per-conversation ordering, `Seq` | L64–66 | L64–66 | explained at introduction |
| `cp`, `e`, `w.Mailer` | L74 | L74 | explained before the excerpt |
| replay | L97 | L97 | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] L36: "My application of the module's artifact rule" assumed the reader had read the book module. Now "I preserve that draft before dispatch and recover from it."
2. [evidence, note] Checkpoint contents (table), exactly-once caution, outbox, per-conversation ordering with a version check, crash-injection points, and the operational metrics (unresolved outcomes, stuck runs, operator interventions, recovery time) all appear in the module (L37, L43, L48, L59, L61, L91). No numbers or citations; the incident is labeled invented.
3. [altitude, note] L77–89: the excerpt is 12 lines, verbatim from `main.go` L160–171. The limits paragraph (L91) states what the fake store and provider do not prove.

### Neighbor check

- Previous (ch13.02, harnesses and state machines): L13 restates agent and harness in one sentence each; post stands alone.
- Next (ch13.04, loops, retries, bounded autonomy): closing line bridges to retry classification and spinning loops.

### Checklist (Phase 3)

- Front matter: title, subtitle, module, mood, scheduled. Body ~1,400 words (excl. code). No "as we saw in Chapter N".
- Diagram: absolute raw GitHub URL with caption; no mermaid block; `diagram-1.mmd` and `.png` committed.
- Code: excerpt matches `book/examples/ch13.03-durable-and-event-driven-execution/main.go`; `go.mod` present; gofmt clean, `go vet` and `go test` pass; post links to the folder.
- `## Guidelines`: 7 imperative, testable rules.
- All links absolute. Miriah's notes sections are empty (rewrite ran with "no notes; author OK").
- Astra's diff: only `post.md` and `astra-summary.md`.
- Thumbnail title matches post title ("Restarting Is Not Recovering"); no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### Next step

Mark `ready`.
