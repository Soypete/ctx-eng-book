## Editor Review — ch17.01-evals-and-benchmarks/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion findings were fixed in the draft (below); no open cohesion findings. Raw term candidates are in `term-trace.txt`. No cold-read subagent was available in this run; the trace below is a manual read plus the script output.

### Concept trace

Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| candidate / baseline | L8 (plain-English "the candidate", "new version") | L18 | ok: hook uses them as ordinary words; defined before any technical use |
| eval | L14 | L14 (gloss) and L18 (definition) | fixed (was used at L14 before L18 defined it) |
| benchmark | L18 | L18 | explained at introduction |
| context | L20 | L20 | explained at introduction |
| lexical / semantic / pragmatic checkpoints | L26–28 | L26–28, each label followed by its question | explained in context |
| release gate / gate | L36 (L38 alt, L40 caption) | L36 | fixed (diagram and caption used "gate" with no definition) |
| hard constraint | L40 caption ("hard failure"), L56 | L56 | fixed: caption now says "must-never-happen check"; term itself first appears at L56 with its definition |
| slice | L44 | L44 | explained at introduction |
| versioned cases | L44 | L44 ("Version the cases and their labels") | explained at introduction |
| LLM judge | L48 | L48 | explained at introduction |
| rubric | L29 ("the standard"), L48 | L48 | fixed (added "the written scoring standard") |
| paired comparison | L54 | L54 | explained at introduction |
| captured dependencies | L54 | L54 | fixed (now "recorded dependency responses (retrieval results, tool replies)") |
| stochastic / effect size | L54 | — | fixed: replaced with "output varies from run to run" and "the size of the difference" |
| trial | L54 | L54 | fixed (code prose at L58 and the excerpt relied on it with no definition) |
| companion example, `Policy`, `p`, `d`, `FirstFailure` | L58–66 | L58 and the excerpt comment | explained in context |
| construct | L80 | L80 | explained at introduction |
| contamination | L82 | L82 | explained at introduction |
| guarded rollout | L40 diagram label, L84 | L84 | explained at introduction (diagram label is self-describing) |

Introduction order this piece needs: invented failure → bounded claim → eval / benchmark / baseline / candidate → context → five checkpoints in diagnostic order → release gate → diagram → cases, slices, versioning → deterministic checks and LLM judge → paired comparison, trials → predefined thresholds and hard constraints → code → benchmarks (construct, contamination) → guarded rollout → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L14: "eval result" used before L18 defined eval → gloss added in place.
2. [cohesion, fixed] L38–40: the diagram and caption relied on "gate" and "hard failure" before either was introduced → added a release-gate definition at L36 and reworded the caption.
3. [cohesion, fixed] L58: "trials" used in the code walkthrough without definition → L54 now defines a trial as one run.
4. [cohesion, fixed] L54: "captured dependencies", "stochastic", "effect sizes" were module jargon → replaced with plain wording that keeps the same claim.
5. [cohesion, fixed] L48: "rubric" unexplained → glossed.
6. [cohesion, fixed] L58: the example's data was not marked invented in the post until L74 → "with invented data" added where it is introduced.
7. [evidence, note] L74: "0.40 to 1.00" and "three paired cases" are outputs of the invented fixture, labeled as such; they are not claims about real systems. The post adds no other numbers or citations. Every checkpoint, judge-calibration, paired-comparison, hard-constraint, and benchmark claim traces to the module text.
8. [argument, note] The module mentions "fingerprints" (outline beat 4); the post drops it because it would need its own explanation and doesn't serve the single argument. Acceptable cut.

### Neighbor check

- Series framing at L12; the bridge from ch16.03 (aggregate production signals hand you a hypothesis; this post tests it) does not depend on having read that post. The ch16.03 draft did not exist at drafting time; the bridge was written from its outline (beat 5 and the "Turn Telemetry Into Evidence" section), and the hook does not reuse its subject (cost/latency/state).
- Close (L95) points to ch17.02: evaluating retrieval, context admission, and tool operations separately before judging the whole, matching that module's outline argument.

### Code check

- 11-line excerpt (L61–71) matches `book/examples/ch17.01-evals-and-benchmarks/gate.go` verbatim, including the comments.
- `gofmt -l .` clean, `go vet .` and `go test .` pass (5 tests), `go run .` prints the reject verdict naming `acct-05 [security]`.

### What's working

- One argument from hook to close: a higher average is not a release decision; the bounds and the checkpoints are.
- The hook's failure is the same one the code reproduces and the test asserts.
- Honest scope note on the example (counts, not confidence intervals; checkpoint results given, not produced).
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5) on `draft.md`.
