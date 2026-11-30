## Editor Review — ch13.04-loops-retries-and-bounded-autonomy/post.md (Post mode)

### Verdict

**ship**. Phase 3 pass on Astra's `post.md`, 2026-11-30. No open cohesion, argument, or evidence findings. A cold-read subagent was not available in this run; the trace was done by hand plus `term_trace.py` (raw output in `term-trace.txt`, regenerated against `post.md`). The Phase 1 review of `draft.md` (2026-11-29) is superseded by this one.

### Concept trace

Line numbers refer to the current `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| `max_iterations` | L9 | L11 ("An iteration limit keeps the bill finite") | explained in context |
| durable execution / checkpoint | L13 | L13 ("saving workflow state at checkpoints so work can recover after a crash") | explained at introduction |
| terminal state | L13 | L13 ("the named reason a run ended") | explained at introduction |
| agent / tool / harness | L9 (scene), L17 | L17 | explained at introduction; the scene's "refund agent" is readable without it |
| invariants | L21 | L21 | explained at introduction |
| bounded autonomy | L31 | L31 | explained at introduction |
| required outcomes | L35 | L35 | explained at introduction (the table at L23–29 says "what the task requires", not the term) |
| progress | L37 | L37–39 | explained at introduction, then narrowed for the example |
| no-progress window | L41 | L41 | explained at introduction |
| transient / invalid / denial / ambiguous / permanent | L51–56 | L51–56 | explained in the taxonomy list |
| exponential backoff, jitter | L52 | L52 | explained at introduction |
| reconciliation | L55 | L55 | explained at introduction |
| idempotency key | L58 | L58 | explained at introduction |
| circuit breaker | L64 | L64 | explained at introduction |
| `Policy.Required`, `Step.Filled`, `Run.Filled`, `p`, `s`, `r` | L68 | L68 | explained before the excerpt |
| `completed`, `no_progress` | L83 | L83 | explained in context |
| provenance | L87 | L87 | explained at introduction |
| `needs_reconciliation`, `denied` | L93 | L93 | readable from the taxonomy at L54–55 |
| plan version | L95 | never | note only: "plan" appears at L37 ("plan dependency"); common enough for the audience |

Introduction order: refund-loop scene → iteration limit is not productivity → series bridge (durable execution, terminal state) → agent / tool / harness → self-assessment is a signal → invariant-based decision split → bounded autonomy → required outcomes → progress and the example's narrower rule → no-progress window → stop conditions and budgets → outcome taxonomy (jitter, reconciliation) → idempotency key → diagram → circuit breaker / shared limits → code → example limits (provenance, freshness) → terminal-state handoff → guidelines → bridge to cost.

### Findings (most severe first)

1. [voice, note] L87–89: two consecutive paragraphs of example caveats ("The example trusts…", "The example also records…"). Accurate and useful for a reader who runs the code; trim only if the author wants a tighter middle.
2. [cohesion, note] L95: "plan version" is not set up. Low risk; could become "starting state and plan" or drop "version".
3. [evidence, ok] Every claim traces to the module: stop conditions and self-grading as a signal not an oracle (module L33), circuit breaker plus jitter, backpressure, global limits (L74), measures by terminal state (L80), idempotency/reconciliation and provenance/freshness. The refund story is labelled invented (L11). No new numbers or citations.
4. [altitude, ok] The 10-line excerpt is verbatim from `loop.go` L100–109 and is explained before and after.

### Evidence and neighbor check

- Bridges: L13 picks up ch13.03 (durable execution, crash recovery without repeating a payment) without depending on it; L106 points to ch14.01 (token and context economics, cost per successful outcome). Both links are absolute.
- Code: `book/examples/ch13.04-loops-retries-and-bounded-autonomy/` has `go.mod`; gofmt clean, `go vet .`, `go test -count=1 .` (6 tests pass), `go run .` ends in `no_progress` as the hook describes.
- Diagram: `diagram-1.png` linked by raw GitHub URL with caption; `.mmd` and PNG unchanged by Astra and committed; no ```mermaid block in the post.
- Length: 1,454 words (in range). Guidelines: 6 imperative, testable rules.
- `substack_draft.py --dry-run` succeeds with a non-empty body; title matches `thumbnail.html`.

### What's working

- One argument from hook to close: the exit belongs to software, not the model's completion claim.
- The hook's repeated invalid call is the exact case the example's first test and guideline 2 check.
- The decision table makes the model/software split concrete without new terms.

### Next step

Mark `ready`. Miriah's notes sections were empty; the rewrite ran without notes.
