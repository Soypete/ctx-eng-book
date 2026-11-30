## Editor Review — ch14.06-ner-vs-llm-extraction-costs/post.md (Post mode, Phase 3)

### Verdict

**ship.** The Astra rewrite holds one argument: price the accepted assertion over a lifecycle, against one shared contract. One accuracy finding (the post described a bug in the companion code) is fixed in both the code and the post. Nothing else is open. Line numbers refer to the current `post.md`. The earlier draft-stage review is replaced by this one.

### Concept trace

I ran `.claude/skills/editor/scripts/term_trace.py post.md` and saved the raw candidates to `term-trace.txt`. The table below is my manual review of them.

| term | first use | explained at | status |
|---|---|---|---|
| accepted assertion | L15 | L15 | explained at introduction |
| information extraction, NER, LLM | L19 | L19 | each one is expanded and defined when it first appears |
| relation extractor | L21 | L21 (by contrast with the tagger) | acceptable |
| assertion contract | L23 | L23 | explained at introduction |
| provenance | L23 | L23 | explained at introduction |
| trained extractor | L11 ("Train a model"), L38 | L38 | plain English at L11, defined at L38 |
| abstain | L40 | L40 | defined before the diagram uses it |
| horizon | L48 | L48 | explained at introduction |
| `c`, `h`, `AcceptRate`, `ReviewRate`, `ErrorRate`, `ChangeCost` | L56 | L56 | glossed before the excerpt |
| `Rank`, `PerAccepted` | L70, L72 | L70, L72 | explained in context |
| regression testing | L84 | L84 (em-dash gloss) | explained at introduction |
| distribution drift | L86 | L86 | explained at introduction |

Introduction order: the cleanup-cost hook, then the unit question, the bridge, and the accepted assertion. Next come extraction/NER/LLM, the assertion contract and provenance, the trained extractor, abstention, the diagram, the horizon, the code, the evaluation set, change and drift, and the guidelines. Every term of art is introduced before it is used.

### Findings (most severe first)

1. [accuracy, fixed] L72: the rewrite told readers that the companion `PerAccepted` "returns zero when no assertions are accepted" and that "the source needs that guard." The post was describing a known bug in its own example. I fixed the example: `PerAccepted` now returns `+Inf` when nothing is accepted, `Rank` sorts that candidate last, and the new `TestZeroAcceptedRanksLast` covers it. L72 now describes the guard as behavior worth copying. Guideline 2 ("never rank zero accepted output as free") is unchanged and is now backed by a test.
2. [evidence, note] The post contains no prices, percentages, or citations. The "no universal break-even" list (prices, batching, document length, label stability, review rates, error consequences, change frequency) and the change/drift/provenance claims match module L37 and L47. The example's figures are labeled as invented at L54 and in the README.

### Neighbor check

- Previous (ch14.05, "Fewer Tokens Is Not the Goal"): L13 bridges in one sentence: efficiency means comparing costs within the task's constraints. That matches the ch14.05 argument, and its hook is not reused.
- Next (ch14.07, extraction method selection): the closing line points to routing each assertion type to the cheapest safe method, which matches that outline's argument.
- Stands alone: there are no chapter references or internal artifacts. The series link is absolute.

### Code and diagram

- The excerpt (L58–68) is 9 code lines plus a comment. It matches `TotalCost` in `book/examples/ch14.06-ner-vs-llm-extraction-costs/cost.go` exactly. `gofmt -l` is clean, and `go vet`, `go test` (4 tests), and `go run .` all pass. The example has its own `go.mod`.
- `diagram-1.png` is embedded by its absolute raw GitHub URL, with alt text and an italic caption. The post has no Mermaid block. `diagram-1.mmd` and the PNG are both committed, and Astra left them unchanged.

### Phase 3 checklist

- [x] Front matter (title, subtitle, module, mood, scheduled). The body is about 1,420 words.
- [x] Diagram: absolute raw URL, caption, and committed `.mmd` and `.png`
- [x] Code excerpt is 15 lines or fewer, matches the example, and links to the folder
- [x] `## Guidelines` with 6 imperative rules
- [x] All links are absolute, and no new numbers or claims were added
- [x] Miriah's notes: all three sections are empty (author OK'd the rewrite without notes)
- [x] Astra changed only `post.md` and `astra-summary.md`
- [x] Thumbnail title matches the post title ("Price the Assertion, Not the Call"), so no re-render was needed
- [x] `scripts/substack_draft.py --dry-run` succeeds and produces a non-empty body
