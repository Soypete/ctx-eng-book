## Editor Review — ch13.03-durable-and-event-driven-execution/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 editor pass, 2026-11-29. Four cohesion findings were fixed in the draft (below); none remain open. Line numbers refer to the current `draft.md`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. No cold-read subagent was available in this run, so the trace is from a single read.

| term | first use | explained at | status |
|---|---|---|---|
| agent | L8 ("AI support agent") | L12 (model proposing actions in a loop while code executes them) | acceptable: L8 marks it as AI; full definition four lines later, before any section depends on it |
| worker | L8 | L8 ("the background process running that job") | fixed (was never explained) |
| harness | L12 | L12 | explained at introduction |
| checkpoint | L22 | L22 | explained at introduction |
| side effect | L22 | L22 | fixed (was used in the L26 checklist before its L30 definition) |
| idempotency key | L22 | L22 | fixed (same move as side effect) |
| optimistic concurrency | L27 | L27 ("so two workers can't both advance it") | explained in context |
| dispatched | L32 | L32 ("mark it dispatched as you send"), then diagram and `StepDispatched` | fixed (diagram and code used "dispatched" without a prose anchor) |
| ambiguous outcome / crash window | L36–38 | L38 | explained at introduction |
| reconciliation | L40 | L40 | explained at introduction |
| at-least-once delivery | L46 | L46 (parenthetical) | explained at introduction |
| transactional outbox, saga | L48 | L48 | explained at introduction |
| event | L52 | L52 | explained at introduction |
| per-conversation ordering / version check | L56 | L56 | explained at introduction |
| context window | L56 | — | fixed: replaced with "prompt", which the series audience needs no definition for |
| companion example, `cp`, `w.Mailer`, `e` | L60 | L60 | explained before the excerpt |
| replay (three meanings) | L83 | L85–89 | explained at introduction |

Introduction order: agent/worker → harness (bridge) → transcript vs. state → side effect + idempotency key → checkpoint → dispatched → ambiguous outcome → reconciliation → diagram → at-least-once / outbox / saga → event → per-conversation ordering + version check → code → replay → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L22–30: the checkpoint checklist listed "side effects" and "idempotency key" before the paragraph defining them. Definitions moved ahead of the list.
2. [cohesion, fixed] L8: "worker" was used as the subject of the hook and never explained. Added a parenthetical.
3. [cohesion, fixed] L32 / diagram / L65: "dispatched" was the diagram's and the code's name for the in-flight state but had no prose anchor. The rule sentence now says "mark it dispatched as you send."
4. [cohesion, fixed] L56: "context window" was AI jargon in a sentence about partition keys. Replaced with "prompt".
5. [evidence, note] L24–28, L46–48: the checkpoint contents, the exactly-once caution, and the outbox/queue/saga distinctions all come from the module's prose. No numbers or citations appear; the refund incident is labeled invented (L10).
6. [altitude, note] L62–75: the excerpt is the `dispatch` method's switch, verbatim from `main.go`; L77 summarizes the commit step that follows it rather than showing it, keeping the excerpt at 12 lines.

### Neighbor check

- Previous post (ch13.02, "Harnesses and State Machines"): no draft exists yet; the bridge (L12) was written from its outline and module. It restates the harness in one sentence so the post stands alone, and does not reuse that module's opening (a demo hiding control flow in one handler).
- Earlier series overlap: ch05.03 ("A Failed Notification Is Not a Failed Transfer") already covered timeouts and idempotency keys for one tool sequence. This post's hook (a deploy crash with a transcript-only restart) and its center (checkpoint contents, event ordering, replay) are distinct; idempotency is used, not re-argued.
- Next post (ch13.04, "Loops, Retries, and Bounded Autonomy"): L103 points to retry classification, progress vs. spinning, and software-owned termination, matching its outline.

### Code check

`book/examples/ch13.03-durable-and-event-driven-execution/`: `gofmt -l .` clean, `go vet .` and `go test .` pass (8 tests), `go run .` prints one email sent across a crash and redelivery. Tests cover each crash point the post names (L79), duplicate delivery, out-of-order events, per-conversation independence, stale commits, effect-free replay, and the naive transcript-only restart that double-sends.

### What's working

- One argument from hook to close: a crash should land in a known state with a safe next action.
- The diagram caption names the one property to notice (every crash path goes through the provider).
- The limits paragraph (L81) says what the in-memory example does not prove and what to check about a real provider.
- Seven imperative guidelines, each testable and traceable to a section.

### Next step

Persona reviews (step 5).
