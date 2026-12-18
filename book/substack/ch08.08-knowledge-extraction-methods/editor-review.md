## Editor Review — ch08.08-knowledge-extraction-methods/post.md (Post mode)

### Verdict

**ship** — Phase 3 pass on Astra's rewrite, 2026-11-29. Two cohesion findings were fixed in `post.md` (below); no open cohesion, argument, or evidence findings. Line numbers refer to the fixed `post.md`. The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Manual review below.

| term | first use | explained at | status |
|---|---|---|---|
| language model | L9 | common for the audience | ok |
| regular expression | L11 | L11 ("a rule for matching a text pattern") | explained at introduction |
| extraction, field | L13 | L13 | explained at introduction |
| previous post / series | — | L15 | fixed (rewrite dropped the bridge from ch08.07; one-line bridge added) |
| schema | L15 | L25 | common engineering vocabulary; formal gloss follows before the table. Acceptable |
| error budget | L21 | L21 | explained at introduction |
| supervised tagger, NER, classifier | L23 | L23 | explained before the table |
| OpenIE, span, schema | L25 | L25 | explained before the table |
| candidate, extraction contract | L40 | L40 | explained at introduction |
| normalization, provenance | L42 | L42 | explained at introduction |
| knowledge graph, promotion, quarantine | L44 | L44 | explained at introduction |
| constrained language-model extractor | L46 | L46 | explained at introduction |
| cascade | L52 | L52 | fixed (was "The module calls this a cascade" — internal reference leaking to readers) |
| abstain | L54 | L54 | explained at introduction |
| `Candidate` fields | L60 | L60 | listed in prose (fullstack review asked for this) |
| `k`, `c`, `doc`, `rule`, `ok` | L62 | L62 | explained before the excerpt (`rule` now explained, per fullstack review) |
| precision, recall | L101 | L101 | explained at introduction |
| replay | L105 | L105 | explained at introduction |
| shadow mode | L107 | L107 | explained at introduction |
| F1 | L109 | L109 | explained at introduction |

Introduction order: invented TLS failure → extraction/field → thesis → series bridge → error budget → method vocabulary → method table → candidate/contract → normalization/provenance → graph/promotion/quarantine → diagram → cascade → abstain → code → evaluation (precision/recall, replay, shadow mode, F1) → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L15: Astra's rewrite removed the bridge from the previous post ("Your Ontology Is Not a Prompt"). Added one line naming the series and restating the previous argument without depending on it.
2. [cohesion, fixed] L52: "The module calls this a cascade" leaked the book's working context. Now "Call this a **cascade**".
3. [evidence, checked] Every claim traces to the module: per-field ambiguity/volume/consequence and "cheapest inspectable method" (module L5), tendencies-not-rankings and domain-trained classifiers (L16), cascade (L41–52), retain spans and method versions for replay (L50), reviewed corpus with negation, modality, coreference, conflicting claims, adversarial text (L56), shadow mode and the two F1 cases (L58; "controls access" paraphrases "authorization-sensitive"). No numbers or citations were added. The ticket and all values are invented and labeled so.
4. [altitude, note] The post keeps both caveats from Phase 1: the substring span check is a stand-in for source-support review, and the example has no trained classifier or OpenIE. It also now states what the toy replay record cannot reconstruct (no pinned document revision, no contract-migration lifecycle), answering the data reviewer.

### Neighbor check

- Bridge in: L15 restates ch08.07's argument (schema in inspectable checks, not just the prompt). ch08.07 closes promising "choosing the extraction method ... field by field, as an experiment rather than a default"; this post delivers that.
- Bridge out: L119 points to the promotion boundary and why model confidence isn't a reason to accept a fact, matching ch08.09 ("Validated Is Not the Same as True").

### Code

The 15-line excerpt matches `Contract.Validate` in `book/examples/ch08.08-knowledge-extraction-methods/main.go` (L56–71) verbatim except that the in-code comment moved onto the lookup line. `gofmt -l .` is clean; `go vet .`, `go test .`, and `go run .` pass, and `go run .` prints the accept/accept/review/reject outcomes the post's table describes.

### What's working

- The two-causes confusion from the fullstack review is resolved with a side-by-side table of value, span, and outcome.
- Metrics are grouped by the decision they inform instead of one eleven-item sentence.
- The diagram caption names the one thing to notice: one validation box, rules included.
- Five imperative, testable guidelines, each traceable to a section.

### Next step

Ready.
