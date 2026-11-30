## Editor Review — ch06.03-user-session-workflow-state/post.md (Phase 3)

### Verdict

**ready** — Phase 3 pass on Astra's `post.md`, 2026-11-29. One cohesion fix applied (restored the bridge from the previous post). Earlier Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py` on `post.md`; raw output is in `term-trace.txt`. Manual review below (line numbers are `post.md` lines).

| term | first use | explained at | status |
|---|---|---|---|
| principal | L17 | L17 ("the authenticated person or service acting in the system") | explained at introduction |
| tenant | L17 | L17 ("the active organization or workspace") | explained at introduction |
| user state | L19 | L19 | explained at introduction |
| session state | L21 | L21 | explained at introduction |
| workflow state / checkpoint | L23 | L23 | explained at introduction |
| long-term | L31 | L31 ("a retention horizon, not another owner") | explained at introduction |
| promotion | L39 | L39 | explained at introduction |
| effective time | L48 | L48 ("when it starts applying") | explained at introduction |
| operation identity / idempotency key | L58 | L58 | explained at introduction |
| idempotency | L58 | L58 | explained at introduction |
| compare-and-set | L60 | L60 | explained at introduction |
| worker | L60 | L60 (next sentence: "an application process trying to advance the execution") | explained in same paragraph; acceptable |
| `submitting` / `submitted` | L66 | L66–70 (states in the numbered ordering) | clear from context |
| companion example | L74 | L74 (link + "small program with separate user, session, and workflow records") | explained at introduction |
| `expected` / `allowed` | L74 | L74 | explained at introduction |
| mutex | L89 | L89 ("a lock admitting one updater at a time") | explained at introduction |

No two-names-for-one-thing problems (the draft's "host" no longer appears). No internal references (curriculum, ledger, chapter numbers) leak to readers.

### Findings (ordered by severity)

1. [cohesion, resolved] Astra dropped the draft's bridge from the previous post (authoritative copies, ch06.02). Restored one sentence after the hook linking the series and framing this post's question. The close still bridges to the next post (source inventory).
2. [argument, ok] The post now separates what compare-and-set protects (checkpoint transitions) from what idempotency and the remote service's guarantees protect, and orders the checkpoint before the attempt. Remote reconciliation is presented as the author's reasoning, consistent with the module's "Recovery reads that state before deciding whether to retry."
3. [evidence, ok] No numbers or external citations. Expense workflow, idempotency key, `submitting`→`submitted`, compare-and-set, terminal states, source/authority/effective time/scope/deletion policy, principal and tenant binding, and "long-term is a retention horizon" all appear in the module. The scenario is labeled invented.
4. [code, ok] The 10-line excerpt matches `advance` in `book/examples/ch06.03-user-session-workflow-state/main.go` verbatim. Test claims (receipt survives session expiry; stale worker, changed report, missing receipt, and reopening rejected) match `main_test.go`. Added a `go.mod` so `go vet`/`go test` run like the other examples.

### What's working

- One argument, an explicit concrete failure in the first three sentences, short paragraphs, light humor ("Great conversation, terrible accounting").
- Honest scope for the example: it proves placement and transition rules, not crash recovery or remote duplicate prevention.
- Six imperative, testable guidelines, each traceable to a section.

### Recommended next step

Mark `ready`. Miriah's notes sections were empty (author OK'd the rewrite without notes).
