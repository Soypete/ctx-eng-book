## Editor Review — ch05.03-tool-selection-routing-validation/post.md (Post mode)

### Verdict

**ship** — Phase 3 rerun on the Astra rewrite, 2026-11-29. Two minor cohesion findings were fixed in place (below); no open cohesion, argument, or evidence findings.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| tool | L13 | L13 ("an application operation the model can propose calling") | explained at introduction |
| agent | L19 | L19 | explained at introduction |
| host | L19 | L19 ("the application code that controls what actually executes") | explained at introduction |
| routing | L19 | L19 | explained at introduction |
| state machine | L23 | L23 | explained at introduction |
| idempotency key / operation key | L33 / L42 | L33, now names the "operation key" alias | fixed (was two names for one thing) |
| reconciliation | L35 | L35 | explained at introduction |
| terminal state | L37 | L37 | explained at introduction |
| attempt / recovery budget | L37 / L44 | L37, now introduced before the table uses it | fixed (was used before explained) |
| state names (`ready_to_transfer`, `transfer_unknown`, `reconciliation_required`, `notification_pending`, `notification_failed`, `completed`, `denied`) | L42–47 | the table rows themselves, plus L49 for the two terminal failure states | explained in context |
| companion example, `w`, `advance` | L61, L63 | L61–63 | explained at introduction |
| checkpoint | L89 | L89 | explained at introduction |
| provenance | L95 | L95 | explained at introduction |

Introduction order: tool → agent/host/routing → state machine → idempotency (operation) key → reconciliation → terminal state + attempt budget → transition table → diagram → code → checkpoint → provenance → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L33/L42: the post defined "idempotency key" and then used "operation key" in the table, code prose, and checkpoint section. L33 now says the key is called the operation key from there on.
2. [cohesion, fixed] L44/L46: the table's "recovery budget" / "notification budget" arrived before any budget was mentioned (L81). L37 now introduces "a fixed attempt budget for each recovery path" before the table.
3. [evidence, note] L89–97: checkpoints, atomic claims/version checks, key retention, and audit-record fields go beyond the module's prose. They are worded as the author's production requirements ("I would require…", "not properties the in-memory example demonstrates"), add no numbers or citations, and follow from the module's "recovery deterministic" and provenance requirements. Acceptable; keep the framing if edited.

### Evidence and neighbor check

- Module support: idempotency key on transfer, timeout ≠ failure, message failure must not roll back or repeat a committed transfer, terminal states in software (`completed`, `denied`, …), attempts bounded by tool and error class, identity/scope before authorization, provenance, credentials outside the prompt. All present in the module.
- No numbers, benchmarks, or citations in the post; the failure is explicitly invented.
- Bridges: opens from the published ch05.02 post ("5 Tests Every Tool Needs Before an Agent Can Call It"), ends pointing to ch05.04 (traces and frequent sequences as a design hypothesis), which matches the ch05.04 draft.
- Code: 13-line excerpt matches `book/examples/ch05.03-tool-selection-routing-validation/main.go` verbatim; gofmt clean, `go vet .`, `go test .`, `go run .` pass (a `go.mod` was added so the post's `go run .` / `go test .` instructions work).

### What's working

- One argument held from hook to close: recovery is a workflow-state decision, not a prompt.
- The transition table plus the diagram caption make the "no route back to transfer" property concrete.
- Honest scope limits on the example (in memory, fake services, no notification dedup).
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`; Miriah schedules it on Substack.
