## Editor Review — ch13.02-harnesses-and-state-machines/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Six cohesion findings were fixed in the draft (listed below); one minor note remains for the author. Line numbers refer to `draft.md` after the fixes.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt` (captured before the fixes, so its line numbers are slightly off). Manual review below. No cold-read subagent was available in this run; the trace is a single-reader pass.

| term | first use | explained at | status |
|---|---|---|---|
| agent | L8 ("the research agent", informal) | L16 | minor: informal use in the hook, defined in the first section |
| ReAct | L12 | L12 (parenthetical: model alternating between reasoning and calling tools) | fixed (was never explained) |
| proposal | L12 | L12, L34 (model output treated as input to trusted code) | explained at introduction |
| harness | L16 | L16 | explained at introduction |
| control plane | L18 | L18 (same sentence and the next) | explained in context |
| invariant | L34 | L24 framing ("what must remain true when the model is wrong") | explained in context |
| idempotency | L30 | L30 (gloss: making a repeated request safe) | fixed (was never explained) |
| state machine / transition | L38 | L38 | explained at introduction |
| terminal state | L40 | L40 | explained at introduction |
| `READY` … `FAILED` | L40 | L40 | explained at introduction |
| transition check | L42–44 (diagram/caption) | L46, L50 (`transition()`) | consistent name; was "transition guard" at L84 and "guard" at L96 |
| `Run`, `evidence_verified`, `approved`, `Phase`, `ALLOWED` | L50 | L50 | fixed (`Phase` was used in the excerpt but never named) |
| fail closed | L68 | L68 (the run stays where it was) | fixed (was unexplained) |
| optimistic concurrency | L68 | L68 | explained at introduction |
| outbox event | L72 | L72 (notice that the change happened, written in the same transaction) | explained in context |
| companion example | L50 | L50 (link + description) | explained at introduction |

Introduction order: failure hook → series bridge (ReAct, proposals) → agent/harness → enforcement list → state machine, transitions, terminal states → diagram → `transition()` excerpt → optimistic concurrency, outbox → failure-path questions → what to persist and measure → guidelines → bridge to durable execution.

### Findings (most severe first)

1. [cohesion, fixed] L12: "ReAct-style agents" was never explained. Added a one-clause gloss.
2. [cohesion, fixed] L50/L53: `Phase` appears in the code excerpt without being named in prose. L50 now says it is the five states as an enum.
3. [cohesion, fixed] L84/L96: "transition guard" / "guard" was a second name for the transition check introduced at L44–46. Both now say "check".
4. [cohesion, fixed] L84: "outcome policy" was undefined jargon. Now "a rule for how the run ends".
5. [cohesion, fixed] L30: "idempotency" unexplained for AI/data readers. Glossed inline.
6. [cohesion, fixed] L68: "fail closed" unexplained. Added "the run stays where it was".
7. [cohesion, minor, open] L8: "research agent" appears in the hook before L16 defines agent. Readers will follow it from everyday use; acceptable, but the author may prefer "research assistant" in the hook.
8. [evidence, note] The post has no numbers or citations. Every claim traces to the module: the enforcement list, finite operational states around non-deterministic behavior, commands checked by software, the approval guard, optimistic version check, outbox in one transaction, the research workflow's failure questions, what to persist, and what to measure. The `evidence_verified` flag makes the module's "validated artifact" concrete; it is not a new claim. The module's Lexicon/Semantics/Pragmatics framing was left out deliberately (book-internal vocabulary).

### Neighbor check

- Previous post (ch13.01, Planning and ReAct): its `draft.md` does not exist yet (parallel run). The bridge at L12 is written from its outline (model output and plans as proposals; plans kept as state outside the model). The hook avoids that module's "workflows wearing a trench coat" opening.
- Next post (ch13.03, Durable and Event-Driven Execution): L100 points to crashes and duplicate delivery, matching that outline's argument.
- Overlap with ch05.03 ("A Failed Notification Is Not a Failed Transfer"), which also introduced a state machine: this post uses a different scenario (research, not payments) and a different point (who commits a transition, not retry boundaries).

### Code check

- 13-line excerpt (L53–65) matches `book/examples/ch13.02-harnesses-and-state-machines/harness.py` verbatim.
- `python3 harness.py` prints the rejected completion and the refetch; `python3 -m unittest` passes 8 tests; `python3 -m py_compile` passes. Standard library only.

### What's working

- One argument from hook to close: the model proposes, trusted code commits.
- The demo replays the opening failure with the harness in place, so the code proves the hook.
- The diagram caption names the one thing to notice (only the check has an arrow into COMPLETE).
- Seven guidelines, each testable and traceable to a section.

### Next step

Persona reviews (step 5) on `draft.md`.
