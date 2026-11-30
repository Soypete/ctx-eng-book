## Editor Review — ch13.02-harnesses-and-state-machines/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-30. One cohesion finding fixed (bridge from the previous post restored); no open findings.

### Concept trace (post.md)

Ran `.claude/skills/editor/scripts/term_trace.py post.md`. Every term of art is explained at or before first use:

| term | first use | explained at | status |
|---|---|---|---|
| agent | L13 | L13 | explained at introduction (hook now says "research assistant", resolving the Phase 1 open note) |
| harness | L13 | L13 | explained at introduction |
| idempotency | L19 | L19 (making a repeated request safe) | explained at introduction |
| invariant | L23 | L23 | explained at introduction |
| state machine / transitions | L29 | L29 | explained at introduction |
| terminal states, `READY` … `FAILED` | L31 | L31 + transition table | explained at introduction |
| transition check | L43 | L43 | consistent name throughout |
| `Run`, `Phase`, `ALLOWED`, `StaleUpdate`, `replace`, `apply_proposal` | L52–54 | L52–54 | named before the excerpt |
| optimistic concurrency / atomic | L72 | L72 | explained at introduction |
| provenance, traces | L84, L104 | same sentence | explained in context |
| outbox event | L96 | L96 | explained at introduction |

### Findings

1. [cohesion, fixed] L11: Astra dropped the bridge from ch13.01 ("Your Agent Is a Workflow in a Trench Coat"), which ends by promising this post. Added one sentence: the previous post treated the model's next move as a proposal; this one builds the software that decides whether to accept it. No chapter reference, so the post still stands alone.
2. [evidence, ok] No numbers or citations. Claims trace to the module: the enforcement list (L19 ↔ module L11–17), non-agent pipelines (extraction, moderation ↔ L5), failure-path questions incl. approval after revision (↔ L88–94), outbox in one transaction (↔ L84), what to persist (↔ L98), what to measure (↔ L100). Provenance/freshness wording elaborates the module's "is approval still valid after revision" and "validated artifact"; the post states plainly that the example does not implement it.

### Neighbor check

- Previous (ch13.01): bridge restored at L11.
- Next (ch13.03): closing paragraph points to crashes and duplicate delivery, matching that module.

### Phase 3 checklist

- Front matter present (title, subtitle, module, mood, scheduled); 1,514 words; no "as we saw in Chapter N".
- Diagram: absolute raw GitHub URL with caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` committed and unchanged.
- Code: 13-line excerpt matches `harness.py` L43–55 verbatim; post links to the example folder; `python3 -m py_compile` OK, 8 unit tests pass, `python3 harness.py` output matches the post's description. Python example, so no go.mod.
- `## Guidelines`: 6 imperative, testable rules.
- Links all absolute. Miriah's notes sections are empty in all three reviews (author OK'd rewrite without notes).
- Astra changed only `post.md` and `astra-summary.md`.
- Thumbnail title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a 40-node body.

---

# Phase 1 review (draft.md)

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
