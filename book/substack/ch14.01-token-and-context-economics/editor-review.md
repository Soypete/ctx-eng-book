## Editor Review — ch14.01-token-and-context-economics/draft.md (Post mode)

### Verdict

**ship** (to persona review). Seven cohesion and evidence findings were fixed in the draft during this pass; none are open. Line numbers refer to `draft.md` after the fixes.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. The manual trace is below. No cold-read subagent was available in this run, so the persona reviews are the first cold read.

| term | first use | explained at | status |
|---|---|---|---|
| reliability target | L10 | L10, in plain words ("meets the reliability target you set for the task") | fine for the audience |
| loop (previous-post bridge) | L12 | L12 ("a model running in a loop, calling tools and deciding what to try next") | fixed (was used bare) |
| token | L16 | L16 | explained at introduction |
| context | L16 | L16 | explained at introduction |
| evidence / required evidence | L18 | L18 ("the evidence the task needs"), L48 | explained in context |
| validation / human review / escalation | L20–22 | plain engineering words | fine |
| terminal outcome | L26 | L26 | explained at introduction |
| cost per success | L26 | L26, formula L29 | explained at introduction |
| context window | L38 | L38 | explained at introduction |
| admission boundary | L40 | L40 | explained at introduction |
| assembler | L40 | L40 | explained at introduction |
| output reserve | L40 ("reserves space for the model's answer") | L40; the diagram and code reuse "output reserve" after it | fine |
| compact / compaction | L40 | L40 ("replace it with a shorter summary") | fixed (was never explained) |
| silent truncation | L46 | L46 | explained at introduction |
| derived state | L49 | removed; now "derived from its source, not a lossless copy" | fixed (book jargon) |
| tokenizer | L52 | L52 | fixed (definition was ambiguous in a comma list) |
| lean / full policy | L56 | L56 | explained at introduction |
| `left`, `items`, `dropped`, `Required` | L58, L75 | L58, L75 | explained in context |
| serving memory / prefix reuse | L81 | L81 ("memory on the servers running the model"; "reuse a prompt prefix that stays the same") | fixed (was "serving memory") |

Introduction order: invented failure → series bridge (loops and software-owned budgets) → token → context → why cost-per-call misleads → pipeline costs → terminal outcome → cost per success → context window → admission boundary / assembler / output reserve → diagram → silent truncation and compaction → tokenizer → code (lean vs full, Admit) → fit vs usefulness → measuring on representative tasks → guidelines → bridge to retrieval and tool costs.

### Findings (most severe first)

1. [cohesion, fixed] L40/L49: "compact" was used as a policy option and in a rule without saying what it means. L40 now glosses it ("replace it with a shorter summary").
2. [cohesion, fixed] L12: the bridge said "a loop needs software-owned budgets" to a reader who may not have seen the loop post. It now says what the loop is in one clause.
3. [cohesion, fixed] L49: "derived state" is the book's vocabulary. Now says a summary is derived from its source and keeps a pointer back to it.
4. [cohesion, fixed] L48–50: "required evidence" and "required inputs" named one thing two ways. Unified on "required evidence".
5. [cohesion, fixed] L52: the tokenizer definition read like a third item in a list. It is now a parenthetical definition.
6. [evidence, fixed] L16: "usually at a higher rate for output than for input" was not in the module. Now says only that input and output have separate rates.
7. [altitude, fixed] L81: "serving memory" was jargon. Now names the resource plainly.
8. [evidence, note] L8–10, L56: the hook is labeled invented, and every number in the example (rates, token counts, four failures out of ten) is labeled invented in the post and in the example README. The post makes no external numeric claims. Every substantive claim traces to the module: cost per successful outcome, the full lifecycle cost list, pricing in versioned config, the output reserve, admission reasons, silent truncation, summaries as non-lossless, model-specific tokenizers with a safety margin, fit vs usefulness, prefix reuse, and evaluation on representative tasks.
9. [flow, note] The post skips the module's Lexicon/Semantics/Pragmatics names and describes those stages in plain words (L22). That is deliberate: the names need a chapter of setup that a standalone post can't give.

### Neighbor check

- Previous (ch13.04, Loops, Retries, and Bounded Autonomy): its draft did not exist at writing time, so the bridge was written from the module outline. The hook (a halved prompt and a growing review queue) does not reuse that module's material (decision boundaries, retries, conversation restore).
- Next (ch14.02, Retrieval, Tool, and Latency Costs): the close points to retrieval and tool calls and to latency as a cost, matching that module's argument.

### Code check

- `book/examples/ch14.01-token-and-context-economics/`: `gofmt -l .` is clean; `go vet .`, `go test .`, and `go run .` pass.
- The 13-line excerpt matches `economics.go` `Admit` verbatim, including the comment.
- Tests cover the post's claims: lean is cheaper per call and more expensive per success; lean wins when it stops failing; zero successes returns an error; admission respects the output reserve, puts required items first, and reports drops; required overflow fails with no partial context.

### What's working

- One argument from hook to close: measure cost per successful outcome, and make the window an enforced admission boundary.
- The code shows both sides of the claim. Smaller loses with a failure tail and wins without one.
- The guidelines are testable and each one maps to a section.

### Next step

Run the three persona reviews on `draft.md`.
