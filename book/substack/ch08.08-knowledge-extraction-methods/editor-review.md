## Editor Review — ch08.08-knowledge-extraction-methods/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. Line numbers refer to the fixed `draft.md`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below.

| term | first use | explained at | status |
|---|---|---|---|
| language model / LLM | L8 / L20 | L20 expands "large language model (LLM)" | fixed (acronym was unexpanded) |
| knowledge graph | L12 | L12 | explained at introduction |
| extraction | L12 | L12 | explained at introduction |
| ontology | L12 | L12 ("the schema of entity types and relationships your domain recognizes") | fixed (was a loose gloss; now ties ontology to "schema", which the table uses) |
| extraction contract | L12 | L12 (fields, allowed values, checks) | fixed (named but not explained) |
| candidate | L12 | L12 ("proposed values that aren't facts yet") | fixed (used before explained) |
| field | L18 | L18 | explained at introduction |
| error budget | L20 | L20 | explained at introduction |
| supervised tagger, NER, OpenIE, span | table L24–29 | L22, now before the table | fixed (table used them before L31 definitions) |
| triples / tuples | L22 / L28 | L22 | fixed (two names for one thing; table now says "triples") |
| precision | L33 | L33 | fixed (was explained only at L86) |
| recall, F1 | L86, L90 | L86, L90 | explained at introduction |
| provenance, promotion, quarantine | L43 (diagram caption L41 says "promotion policy") | L43 | caption names the box; the paragraph right after explains it. Acceptable |
| cascade | L45 | L45 | explained at introduction |
| constrained model | L41 (alt text), L49 | L49 ("constrained to the contract's schema") | fixed |
| replay | L52 | L52 | fixed (was bare) |
| companion example, `k`, `c`, `doc`, `ok` | L58, L60 | L58, L60 | explained at introduction |
| abstain | L80 | L80 | explained at introduction |
| shadow mode | L88 | L88 | explained at introduction |
| spaCy | L90 | L90 ("an open-source NLP library") | fixed (never explained) |

Introduction order: invented failure → series + knowledge graph/extraction/ontology/contract/candidate (bridge) → field → error budget → method vocabulary (tagger, NER, OpenIE, span) → method table → precision → one contract (diagram) → provenance/promotion/quarantine → cascade → code → abstain → evaluation (recall, shadow mode, F1) → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L22–29: the method table used "supervised tagger", "OpenIE", "tuples", and "source spans" before the paragraph that defined them. Definitions moved ahead of the table; "span" added.
2. [cohesion, fixed] L12: "extraction contract" and "candidates" were used as if the reader knew them. Each now gets a clause.
3. [cohesion, fixed] L28: "tuples" in the table vs "triples" in the prose. Unified on "triples".
4. [cohesion, fixed] L33: "precision" used ten paragraphs before its definition. Defined in place.
5. [cohesion, fixed] L20: "LLM" unexpanded. Expanded at first use.
6. [cohesion, fixed] L49, L52: "constrained model" and "replay" were bare. Each now says what it means.
7. [cohesion, fixed] L90: "spaCy" unexplained. Glossed.
8. [evidence, note] L10 "a pattern I keep seeing" is the author's experience claim, not a statistic; keep it worded that way or cut it if Miriah doesn't want the claim. No numbers, rankings, or citations in the post; the ticket and all values are invented, and the method table, cascade, evaluation list, and the two F1 examples all come from the module.
9. [altitude, note] L80–82: the post is explicit that exact-substring span checks are a crude stand-in for source-support review, and that the example has no real classifier or OpenIE system. Keep both caveats in the rewrite.

### Neighbor check

- Bridge in: names the previous post ("Your Ontology Is Not a Prompt", ch08.07 draft) and restates its argument in one sentence without depending on it. Hooks differ: ch08.07 opens on a negated meeting-note relationship; this post opens on a ticket ID and an unsupported "TLS" cause.
- Bridge out: closes on the promotion boundary, what validation can prove, and model confidence not justifying acceptance, matching the ch08.09 outline.
- ch08.07 closes by promising "which extraction method should produce those candidates... field by field, and why that choice is an experiment rather than a default." This post delivers that.

### Code

The 15-line excerpt (L63–77, fenced L62–78) matches `Contract.Validate` in `book/examples/ch08.08-knowledge-extraction-methods/main.go` verbatim (the comment line included). `gofmt -l .` is clean; `go vet .`, `go test .` (6 tests), and `go run .` pass.

### What's working

- One argument from hook to close: method choice is per field and empirical, and validation is shared.
- The hook pays off in the code: the same invented ticket produces accept, review, and reject.
- The diagram caption names the one thing to notice (one validation box; rules don't skip it).
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (Phase 1 step 5).
