## Editor Review — ch12.01-small-composable-systems/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the persona reviews will serve as the first cold read.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| vector search / embeddings | L8 | L8 ("matches on meaning by comparing numeric embeddings of the text instead of exact words") | fixed (was never explained) |
| retriever, `Retrieve(query)` | L8 | L8, in context (the component behind the search) | explained in context |
| empty list vs error semantics | L10 | L10 | explained at introduction |
| context | L14 | L14 (series definition) | explained at introduction |
| UNIX maxims | L18 | L18 (quoted) | explained at introduction |
| version skew | L24 | L24 (parenthetical) | fixed (was never explained) |
| contract | L26 | L26 ("a written, tested agreement about what crosses it") | explained at introduction |
| provenance | L26 | L26 | explained at introduction |
| retrieval adapter, context envelope, model gateway, tool executor | L30 | L30 | fixed (were explained after the diagram that uses them) |
| fail closed | L30 | L30 | fixed (diagram caption used it unexplained) |
| `lexical` / `vector-drop-in` / `vector-contract`, `ErrDeadline` | L52 | L52 | fixed (output block named them before the prose did) |
| companion Go example | L52 | L52 (link + one-line description) | explained at introduction |
| shadow mode | L80 | L80 (parenthetical) | fixed (was never explained) |
| retry amplification | L86 | L86 (parenthetical) | explained at introduction |

Introduction order: retriever swap failure (empty vs error) → series + context → UNIX heuristic → composition moves complexity to seams → contract + provenance → pipeline boxes + fail closed → diagram → where to split → contract test (example, output, excerpt) → production replacement practice (shadow mode) → model as a stage → what to measure → guidelines → bridge to envelopes.

### Findings (most severe first)

1. [cohesion, fixed] L30/L32: the diagram and its caption relied on "retrieval adapter," "context envelope," "model gateway," "tool executor," and "fail closed" before the paragraph that defined them. The definitions paragraph now precedes the image and defines failing closed.
2. [cohesion, fixed] L8: "vector search" carried the hook without a plain explanation; added one clause.
3. [cohesion, fixed] L24: "version skew" was unexplained; added a parenthetical.
4. [cohesion, fixed] L80: "shadow mode" was unexplained; added a parenthetical.
5. [cohesion, fixed] L52–60: the output block introduced `vector-drop-in`, `vector-contract`, and `ErrDeadline` before prose named them; L52 now maps each description to its name.
6. [evidence, note] L18: the draft names the *Bell System Technical Journal* as the venue of the 1978 McIlroy, Pinson, and Tague foreword; the module says only "1978 UNIX foreword." The venue is correct (BSTJ vol. 57, no. 6, 1978) but is a detail beyond the module. Keep, or trim to the module's wording if the author prefers no additions. No numbers or new empirical claims were added; the opening failure is labeled invented.
7. [length, note] ~1,450 words of prose plus a 10-line code excerpt and output block; inside 900–1,600. Persona edits that add material should cut elsewhere.

### Evidence and neighbor check

- Module support: composition moves complexity to contracts; split at enforceable boundaries (the five boundary kinds verbatim); "one coherent reason to change," not one function per service; swappability requires more than matching method names (score scales, provenance, authorization, latency, empty-result semantics); contract tests, recorded fixtures, shadow mode, injected timeouts/malformed responses, rollback; model as a probabilistic stage, not "the filter"; the metrics list. All present in the module. The module's Lexicon/Semantics/Pragmatics framing and the compaction aside were cut as not serving the single argument.
- Diagram: the module's composition flow, with one added edge (retrieval adapter deadline miss → fail closed) that ties the picture to the hook. `diagram-1.mmd` has role classes; `diagram-1.png` exported with the brand theme.
- Bridges: L14 opens from ch11.05 ("necessary access": allowed vs needed, policy check before the prompt) without depending on it, and does not reuse its hook (refund / `SELECT *`). The ch11.05 draft's close promises "small, composable components whose boundaries line up with the ones we have been drawing, and what that buys you when one of them fails," which this post delivers. The close points to ch12.02 (typed envelopes carrying source, authority, freshness, errors; plain-text pipes erasing them), matching that module's outline.
- Code: the 10-line excerpt matches `book/examples/ch12.01-small-composable-systems/main.go` verbatim, and the output block matches `go run .`. gofmt clean; `go vet .` and `go test .` (3 tests) pass. The post states the example's limits (word-count "embeddings," simulated latency).

### What's working

- A concrete, ordinary hook whose mechanism (empty list vs error) is exactly what the contract test catches.
- The UNIX framing is kept as a heuristic with correct attribution, not a mandate.
- Six imperative, testable guidelines, each traceable to a section (split criteria, contract contents, deadline semantics, shared contract suite, shadow cutover, fail-closed paths).

### Next step

Run the three persona reviews (step 5) on `draft.md`.
