## Editor Review — ch17.02-retrieval-and-tool-evaluation/draft.md (Post mode)

### Verdict

**ship** (to persona review) — Phase 1 pass, 2026-11-29. Six cohesion findings were fixed in the draft (below). No open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is a single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`).

### Concept trace

Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| search route / route | L8 ("a second way of searching") | L18 | fixed (hook used "search route" and "Recall" before L18/L20; reworded to plain language) |
| retrieval, operations | L12 | L12, again L18 / L57 | explained at introduction |
| candidates | L18 | L18 | explained at introduction |
| recall, required evidence | L20 | L20 (evidence now glossed as "the passages a correct answer depends on") | fixed (evidence was undefined) |
| candidate recall / admission recall | L22–23 | L22–23 | explained at introduction |
| admission | L23 | L25 | explained two lines later, inside the same list; acceptable |
| the example (support assistant) | L12 | L12 (invented), L27 (story) | explained in context |
| authorization / authority | L37 / L39 | L37 / L39 | explained at introduction |
| relevance judgment, unjudged | L41 | L41 | explained at introduction |
| pairwise preferences, adaptive samplers | L43 | L43 (inline glosses) | explained at introduction |
| ablation, oracle evidence | L45 heading / L47 | L47, L49 | explained at introduction |
| operation, tool | L57 | L57 | explained at introduction |
| idempotency key | L63 | L63 | explained at introduction |
| provider | L29 (diagram alt text and node) | L64 | fixed (alt text and diagram node renamed to "external effect"; "provider" now first appears at its definition) |
| postcondition | L29 (diagram) | L64 | used in diagram label before L64; the diagram caption does not depend on it; acceptable |
| trace | L66 | L66 | fixed (was used undefined) |
| evaluation case, `c`, `t`, `a` | L70 | L70 | fixed (`c` was "the evaluation case" with no gloss) |
| user vs actor | L62, diagram | — | fixed (two names for one thing; draft and diagram now say "user") |

Introduction order: retrieval / operations → route → candidates → recall and required evidence → candidate vs admission recall → admission → example story → diagram → authorization → authority → relevance judgment / unjudged → pairwise and adaptive signals → ablation / oracle → operation / tool → idempotency key → provider / postcondition → trace → companion example and excerpt → evaluation stack → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L8: hook said "search route" and "Recall jumps from 75% to 100%" before either was defined → reworded as "a second way of searching … now finds every document the test questions need, up from 75%."
2. [cohesion, fixed] L20: "required evidence" carried the whole recall definition without a gloss → added "(the passages a correct answer depends on)."
3. [cohesion, fixed] L29/L64: "provider" appeared in the diagram alt text and node label before L64 explained it → renamed to "external effect"; L64 now defines **provider** in place.
4. [cohesion, fixed] L62 and diagram: "actor" and "user" named the same thing → standardized on "user."
5. [cohesion, fixed] L66/L70: "trace" and "evaluation case" were used as terms of art without explanation → inline definitions added.
6. [cohesion, fixed] L70: "three configs" left the reader guessing → names the three configurations.
7. [evidence, note] All numbers (0.75, 1.00, 0.50, 75%) are outputs of the invented companion example and are labeled as such (L12, L70, L90). The module itself has no numbers. Removed an unsupported anecdote from the hook ("I've watched real teams argue for a week…"). Keep these numbers tied to the example if edited.
8. [argument, note] The module's Bradley–Terry and Thompson-sampling names were deliberately left out; L43 keeps the claim (pairwise and adaptive signals are allocation aids, not verification) in plain language. Reviewers may ask for the names; adding them needs a one-sentence gloss each.

### Evidence and neighbor check

- Module support: staged boundary (candidate retrieval → authority/authorization → final admission → interpretation → operation validation → effect/postcondition → outcome); candidate recall can rise while admission falls; incomplete recall denominators, pooling, unjudged items; relevance ≠ authority; pairwise and adaptive sampling as allocation aids, not gates; oracle / no-retrieval / per-route / hybrid / production ablations; schema, authorization, idempotency, postcondition; sandboxed providers and replay that cannot execute live effects; component → scenario → repeated → guarded production stack. All present in the module.
- Not carried over: latency/cost metrics, ranking metrics, freshness, retry classification and deadlines (cut to keep one argument).
- Bridges: opens from ch17.01 (draft not yet written in this parallel run; bridge written from its outline — the context-to-outcome pipeline as a bounded claim — and does not reuse a hook). Closes pointing to ch17.03 regression and scenario testing (versioned scenarios rerun against each candidate), matching its outline.
- Code: excerpt is 15 lines with two elision comments; it matches `firstFailure` in `book/examples/ch17.02-retrieval-and-tool-evaluation/main.go`. `gofmt -l .` clean, `go vet .`, `go test .` (6 tests) and `go run .` pass; output shows 0.75 → 1.00 candidate recall, 0.75 admission recall, 0.50 outcome for both configs, oracle 1.00.
- Length: ~1,400 words of prose, in range.

### What's working

- One argument from hook to close: a flat end-to-end score can be two failures trading places, so score each boundary.
- The diagram caption names the one thing to notice (finding ≠ admitting).
- The operation section mirrors the retrieval section ("correct selection can still be a wrong action"), so the second half doesn't read as a topic change.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews (step 5).
