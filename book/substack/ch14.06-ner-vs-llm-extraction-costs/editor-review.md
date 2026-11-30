## Editor Review — ch14.06-ner-vs-llm-extraction-costs/draft.md (Post mode)

### Verdict

**ship** (for persona review). Four cohesion findings were fixed in the draft (below). Nothing open except one evidence note. Line numbers refer to the current `draft.md`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; the raw candidates are in `term-trace.txt`. I added the manual review below. No cold-read subagent was available in this run, so the trace is from my own read only.

| term | first use | explained at | status |
|---|---|---|---|
| LLM | L10 | L10 ("large language models (LLMs)") | fixed (was an unexpanded acronym) |
| accepted assertion | L14 | L14 (one-clause gloss), expanded at L22 | fixed (was used at L14, explained at L22) |
| NER vs. LLM | L14 | L14 gloss, full definition L18 | fixed (was used before explained) |
| information extraction / NER | L18 | L18 | explained at introduction |
| provenance | L22 | L22 (inline) | explained at introduction |
| assertion contract / assertion | L22 | L22 | explained at introduction |
| trained extractor | L30 | L30 | fixed (L30 said "supervised extractor" and L71 said "trained extractor", two names for one thing) |
| abstain / abstention | L32 (diagram L34) | L32 | fixed (the diagram label "Review or abstain" came before any explanation; abstention was only defined at L80) |
| lifecycle | L14 | L28–32 | acceptable; plain-English word, made concrete at L28 |
| horizon | L53 | L53 | explained at introduction |
| companion Go example, `c`, `h`, `TotalCost`, `Rank` | L55–72 | L55, L68, L72 | explained in context |
| versioned evaluation set | L78 | L78 | explained in context |
| drift | L88 | L88 ("the documents themselves drift") | acceptable for the audience |

Introduction order: the per-call slide (hook) → LLM → accepted assertion (gloss) → NER vs. information extraction → assertion contract / assertion / provenance → lifecycle → abstention → diagram → cost model → horizon → companion example → evaluation set and slices → change and drift → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L14: "accepted assertion" and "NER vs. LLM" carried the thesis paragraph before L18–22 defined them. L14 now glosses both in a clause.
2. [cohesion, fixed] L34/L80: the diagram's "Review or abstain" arrived before abstention was explained. L32 now defines abstaining ("declines to answer").
3. [cohesion, fixed] L30/L71: "supervised extractor" and "trained extractor" named the same thing. Both now say "trained extractor".
4. [cohesion, fixed] L10: "LLMs" was not expanded. Expanded on first use.
5. [evidence, note] L8, L55–74: the two-cents vs. tenth-of-a-cent slide and all example figures are invented. The post says so at L10 and L55, and the example README repeats it. The module has no numbers; the post adds no citations or measured claims. The "no universal break-even" claim and the lifecycle cost list come straight from the module. Keep the "invented" framing if anyone edits these lines.

### Neighbor check

- Series: L12 names the series and bridges from ch14.05 (context efficiency is constrained multi-objective comparison, not one number) in one sentence. The post does not depend on that post. The ch14.05 draft did not exist at drafting time, so the bridge came from its outline. Its hook is not reused here.
- Next: L101 points to ch14.07 (route each assertion type to the cheapest safe method), matching that module's outline.
- Stands alone: there are no chapter references and no internal artifacts ("the ledger", "the curriculum").

### Code and diagram

- The excerpt (L57–65) is 9 lines and matches `book/examples/ch14.06-ner-vs-llm-extraction-costs/cost.go` verbatim apart from the added comment. `gofmt -l` is clean and `go vet .`, `go test .`, and `go run .` all pass.
- The three bullets at L70–72 each map to a test: `TestCheapCallIsNotCheapContext`, `TestRankingFlipsWithHorizon`, and `TestRankRejectsMixedContracts`.
- `diagram-1.mmd` is the module's lifecycle flow with role classes; `diagram-1.png` is exported, and the caption says what to notice.

### What's working

- The post holds one argument from hook to close: price the accepted assertion over a lifecycle against a shared contract.
- The ruler-vs-surveyor line makes the contract point concrete.
- The example proves the "no universal break-even" claim by flipping the ranking, rather than just asserting it.
- There are six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5).
