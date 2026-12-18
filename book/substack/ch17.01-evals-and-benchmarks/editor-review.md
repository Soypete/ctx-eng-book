## Editor Review — ch17.01-evals-and-benchmarks/post.md (Post mode)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-30. Two cohesion findings were fixed in place (below); no open cohesion findings. Raw term candidates are in `term-trace.txt` (regenerated from `post.md`). No cold-read subagent in this run; the trace is a manual read plus the script output. The Phase 1 review of `draft.md` (2026-11-29, verdict ship) is superseded by this one.

### Concept trace

Line numbers refer to `post.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| candidate / baseline | L9 ("the new version") | L15 | ok: hook uses plain words; defined before technical use |
| evaluation / eval | L11 | L15 | ok: L11 uses it as an ordinary word |
| context | L17 | L17 | explained at introduction |
| five checkpoints (lexical, semantic, pragmatic, model, outcome) | L23–27 | L23–27, each label with its question | explained in context |
| rubric | L26 | L26 | explained at introduction |
| source authority vs authorization | L29 | L29 | explained at introduction |
| release gate / gate | L33 | L33 | explained at introduction |
| hard constraint, trial, paired wins, margin, guarded rollout | L33 | L33 | explained at introduction (dense but each glossed) |
| slice | L35 | L35 | explained at introduction |
| LLM judge | L53 | L53 | explained at introduction |
| paired comparison, captured dependencies | L57 | L57 | explained at introduction |
| companion program, `FirstFailure`, `Lexical`/`Outcome` | L63–78 | L63, L78 | explained in context |
| `investigate` / `reject` | L80 | L33 (gate outcomes) | ok |
| fixture | L82 | — | fixed: now "the example's invented data" |
| benchmark | L88 | L88 | explained at introduction |
| contamination | L90 | L90 | explained at introduction |

Introduction order this piece needs: invented failure → series bridge → eval / baseline / candidate → bounded claim → context → five checkpoints → authority vs authorization → release gate, hard constraints, trials, guarded rollout → slice → diagram → cases and labels → deterministic checks and LLM judge → paired comparison → variation and predefined thresholds → code → example limits → benchmarks and contamination → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L13: Astra's rewrite dropped the series framing and the one-line bridge from the previous post (ch16.03, production signals) → restored a short paragraph: series link, last post's signals give a hypothesis, this post tests it. Does not depend on having read ch16.03.
2. [cohesion, fixed] L82: "The fixture's better answers" used "fixture" with no introduction → reworded to "In the example's invented data, the candidate's better answers".
3. [voice, minor] L33: one long paragraph introduces five terms (release gate, hard constraints, trial, paired wins, margin, guarded rollout). Each is glossed, so it passes; the author may split it.
4. [evidence, note] The post adds no numbers or citations. Checkpoint, judge-calibration (agreement, false accept/reject, position and length sensitivity, judge-version stability), label/adjudication, paired-comparison, benchmark/contamination, and guarded-rollout claims all trace to module ch17.01 (L32, L34, L46, L48 and surrounding text). The opening scenario is labeled invented.
5. [argument, note] The title/subtitle claim (a better average is not permission; evidence must cover context to outcome) is reached: diagram, gate rules, worked example rejecting a better-average candidate, and the close.

### Neighbor check

- Series named at L13 and in the close; bridge from ch16.03 at L13; close points to ch17.02 (retrieval, context admission, and tool operations evaluated separately), matching that module's outline.

### Code check

- 10-line excerpt (L65–75) matches `book/examples/ch17.01-evals-and-benchmarks/gate.go` L36–45 verbatim.
- `gofmt -l .` clean, `go vet ./...` and `go test ./...` pass; `go run .` prints `verdict: reject` naming `acct-05 [security]`.
- The post's description of the example (supplied checkpoint results, win counting, no uncertainty estimate, single response-authorization failure) matches the code.

### What's working

- The rewrite sharpens source authority vs response authorization and is honest about where the example simplifies it.
- Replay question ("what if retrieval is the change?") makes the comparison boundary concrete.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`; Miriah reviews `post.md` and `thumbnail.png`.
