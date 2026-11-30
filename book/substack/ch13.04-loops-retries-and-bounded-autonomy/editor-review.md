## Editor Review — ch13.04-loops-retries-and-bounded-autonomy/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. The cohesion findings below were fixed in `draft.md`. No open cohesion, argument, or evidence findings. A cold-read subagent was not available in this run; the trace was done by hand plus `term_trace.py` (raw output in `term-trace.txt`).

### Concept trace

Line numbers refer to the current `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| durable execution / checkpoint | L12 | L12 ("saving workflow state at checkpoints so a crash doesn't repeat a payment") | explained at introduction |
| terminal state | L12 | L12 ("the named reason a run ended: completed, denied, out of budget") | fixed (was "terminal-state policy", unexplained) |
| agent | L16 (L8 "refund agent" is the scene) | L16 | explained at introduction |
| tool | L8 ("refund tool") | L16 | fixed; L8 is clear from the scene, L16 now defines it |
| harness | L16 | L16 | explained at introduction |
| invariants | L31 | L31 ("things that must be true on every run") | fixed (was never explained) |
| bounded autonomy | L31 | L31 | explained at introduction |
| required outcomes | L28 (table) → L35 | L35 | fixed: table cell reworded so the term first appears at L35 |
| no-progress window | L41 | L41 | explained at introduction |
| compaction | L48 | replaced with "summarize" | fixed (jargon removed) |
| transient / invalid proposal / authorization denial / known permanent | L54–58 | L54–58 | explained in the taxonomy list |
| jitter | L54 | L54 | explained at introduction |
| reconciliation | L12 (removed), L57 | L57 ("asking the payment service what actually happened") | fixed (was used at L12 and L57 without explanation) |
| circuit breaker | L64 | L64 | explained at introduction |
| backpressure | L64 | L64 (parenthetical) | fixed (was never explained) |
| companion example, `r`, `p`, `record`, `s` | L68 | L68; `s` is the step and readable from `s.Outcome` | explained in context |

Introduction order: refund-loop scene → series bridge (durable execution, terminal state) → agent / tool / harness → why self-judged progress fails → invariant-based decision split → bounded autonomy → required outcomes and stop conditions → no-progress window → context policy → outcome taxonomy (transient, jitter, reconciliation) → diagram → circuit breaker / global limits → code → grow autonomy → guidelines → bridge to cost.

### Findings (most severe first)

1. [cohesion, fixed] L12/L57: "reconciliation" appeared in the series bridge and the taxonomy without explanation. The bridge now describes durable execution without the term; L57 defines it.
2. [cohesion, fixed] L12: "terminal-state policy" was the thesis's key phrase and never explained. Now defined in a parenthetical with examples.
3. [cohesion, fixed] L28: the decision table used "required outcomes" seven lines before L35 defines them. Cell reworded.
4. [cohesion, fixed] L31, L48, L64: "invariants", "compaction", and "backpressure" were unexplained jargon. Defined or replaced.
5. [argument, fixed] L62: the diagram caption said "four of the exits are terminal"; the diagram has five terminal exits, one of them `Completed`. Caption now says every exit is chosen by the harness.
6. [evidence, note] L8–10: the refund story and its "fifty" iterations are explicitly invented. The no-progress window of three is the example's configuration, not a recommendation. No numbers or citations are introduced beyond the module.
7. [altitude, note] The module's "Restore Conversations Across Deploys" section is cut. It serves the previous post's durability argument more than this post's single argument (exit policy), and including it would push the post past 1,600 words.

### Evidence and neighbor check

- Module support: invariant-based decision split (table trimmed from six to four rows), progress definition, the six stop conditions, self-grading as a signal not an oracle, structured context instead of append-forever, retry taxonomy, circuit breakers plus jitter/backpressure/global retry budgets, growing autonomy one boundary at a time, and the measures list. All present in `book/chapters/ch13-agents-are-workflows/modules/ch13.04-loops-retries-and-bounded-autonomy.md`.
- Bridges: previous post (ch13.03, durable and event-driven execution) is bridged in one line without depending on it; its draft did not exist at the time of this pass, so the bridge was written from the ch13.03 outline and avoids its crash-window hook. Close points to ch14.01 (cost per successful outcome, not token count), matching that module's outline.
- Code: the 15-line excerpt is the outcome switch in `book/examples/ch13.04-loops-retries-and-bounded-autonomy/loop.go`, verbatim (the transient counter was folded into the `if` statement to fit the 15-line limit). gofmt clean, `go vet .`, `go test .` (6 tests), `go run .` pass.
- Length: ~1,520 words (in range).

### What's working

- One argument held from hook to close: a loop's stop reason belongs to software.
- The hook's failure (same invalid call, fifty times) is exactly what the example and the first two guidelines test.
- The diagram and caption show that no exit is the model's completion claim.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews against `draft.md`.
