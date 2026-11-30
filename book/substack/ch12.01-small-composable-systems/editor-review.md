## Editor Review — ch12.01-small-composable-systems/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-30. One cohesion finding (missing bridge from the previous post) was fixed in `post.md`; one mechanical code mismatch was fixed in the example. No open cohesion, argument, or evidence findings. No cold-read subagent was run.

(The Phase 1 review of `draft.md`, 2026-11-29, also returned **ship** after five cohesion fixes; this review replaces it.)

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `post.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| vector search / embeddings | L9 | L9 ("matches text through numeric representations called embeddings") | explained at introduction |
| retriever | L9 | L9 ("the component that searches for relevant documents") | explained at introduction |
| empty list vs error semantics | L11 | L11–13 | explained at introduction |
| context | L15 | L15 (series definition) | explained at introduction |
| UNIX lesson; Ritchie and Thompson | L19 | L19 (focused programs that work together; linked 1974 paper) | explained at introduction |
| version skew | L21 | L21 ("components running incompatible versions of a shared format") | explained at introduction |
| contract | L23 | L23 | explained at introduction |
| provenance / freshness | L25 | L25 | explained at introduction |
| schema version | L29 | L29 (in table) | explained at introduction |
| retrieval adapter, validation and policy, context envelope, model gateway, tool executor | L40 | L40 (one sentence each, before the diagram) | explained at introduction |
| failing closed | L42 | L42 | explained at introduction |
| careless / corrected vector adapter, keyword retriever | L56 | L56 | explained at introduction |
| `req`, `scores`, `ErrDeadline` | L58 | L58 | explained at introduction |
| recorded fixtures | L86 | L86 ("saved requests and expected behavior") | explained at introduction |
| shadow mode | L88 | L88 | explained at introduction |

Introduction order: retriever swap failure (empty vs error) → series + context + bridge from the previous post → UNIX heuristic → complexity moves to agreements → contract, provenance, freshness, contract table → pipeline components + fail closed → diagram → scope and partial results → where to split → contract test (example, excerpt) → limits of score normalization and of the example → fixtures, shadow mode, provenance for tracing → model is not the guard → guidelines → bridge to typed envelopes.

### Findings (most severe first)

1. [cohesion, fixed] L15: the rewrite dropped the one-line bridge from the previous post (ch11.05, "Allowed Is Not the Same as Needed"). Added: "The last post asked which data a request actually needs; this one asks where the boundaries that enforce that answer should sit." It does not depend on having read that post.
2. [code, fixed] L66: the excerpt carries an inline comment (`// An unfinished search cannot establish absence.`) that was not in `main.go`. Added the comment to `book/examples/ch12.01-small-composable-systems/main.go` so the excerpt matches verbatim; gofmt clean, `go vet` and `go test -count=1` pass.
3. [note] The rewrite removed the McIlroy/Pinson/Tague 1978 foreword attribution and the output block; the post still stands alone and the excerpt (15 lines) is within limit.
4. [note] `astra-summary.md` is empty (0 bytes); Astra did not write its change summary. Not blocking.

### Evidence and neighbor check

- Module support: complexity moving into agreements, version skew and partial failure (module L21); Ritchie and Thompson's 1974 paper with the same URL (L39); split criteria verbatim (L43); "do not split … merely because their algorithms differ" and "one coherent reason to change" (L51); swappability beyond method names — score scales, provenance, authorization, latency, empty-result semantics, schema version, deadlines, ordering (L55); contract tests, recorded fixtures, shadow mode, injected timeouts/malformed responses, rollback (L57); the model is not "the filter", the pipeline owns authorization, validation, state, effects, recovery (L61); source ownership, provenance, freshness, authority (L13). No numbers or new empirical claims; the opening failure is labeled invented.
- Diagram: `diagram-1.mmd` and `diagram-1.png` unchanged by the rewrite and both tracked; image link is the absolute raw GitHub URL with an italic caption; no Mermaid block in the post.
- Bridges: opens from ch11.05 (fixed above); closes by pointing to ch12.02 (typed envelopes carrying source, authority, freshness, errors), matching that post's title "Pipe Envelopes, Not Prose".
- Code: the 15-line excerpt matches `main.go` (`vectorContract.Retrieve`); `go run .` shows `vector-drop-in` with 4 violations (two scores outside [0,1], HR source outside scope, deadline miss as empty success), matching the post's description. The post states the example's limits (word-count embeddings, simulated latency, no caller cancellation).
- Links: all absolute. Title matches `thumbnail.html`; thumbnail not re-rendered.
- Length: ~1,510 words including front matter, code, and the table; within 900–1,600.

### What's working

- The hook's mechanism (a failed search reported as "found nothing") is exactly what the contract test catches, and the post says so.
- The contract table turns "swappable" into six testable questions.
- The post is honest about what the example does not prove (score comparability, real deadlines, relevance).
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark the schedule row `ready`.
