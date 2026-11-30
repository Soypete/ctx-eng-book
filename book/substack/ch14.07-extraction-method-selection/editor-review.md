## Editor Review — book/substack/ch14.07-extraction-method-selection/post.md (Post mode, Phase 3 rerun after Astra)

### Verdict
ship

### Concept trace
Candidates from `python3 .claude/skills/editor/scripts/term_trace.py post.md` (saved as
`term-trace.txt`) plus a manual read. Line numbers refer to the current `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| LLM, PDF, XML, regex-style rules | L9 | — | common vocabulary for the audience |
| e-invoice | L9 | L9 ("XML e-invoice attached") | ok |
| cheapest | L13 | L13 ("cost per extracted fact that survives validation and review") | ok |
| information extraction | L17 | L17 | ok |
| assertion / assertion type | L17 | L17 (three examples) | ok |
| assertion contract | L19 | L19–25 | ok |
| source span, provenance, abstention | L21–24 | same lines | ok |
| route | L31 | L31 | ok (no longer used in a heading before definition) |
| router, hybrid pipeline | L37 | L37 | ok |
| promoted / escalated | L39 | L39 | ok (defined before the diagram alt text uses them) |
| `Contract`, `Choose`, `Decision` | L47 | L47 | ok |
| `Consequence`, `AutoCeiling`, `Structured`, `LLMMeets` | L49 | L49 | ok |
| `ModelMeets`, `StablePattern` | L56/L60 (excerpt) | L72, L74 | ok — readable from the case labels and explained right after the excerpt |
| `Assertion`, `Outcome`, `Problems`, field names | L78 | L78 | ok |
| grounding | L82 | L82 ("whether the evidence appears in the source") | ok |
| `Reconcile` | L88 | L88 | ok |
| precision, recall, coverage, latency | L92–96 | — | common vocabulary for the audience |
| cost per accepted assertion | L96 | L13 (same idea), L39 (promoted) | ok |

Introduction order: one-extractor failure → cheapest-per-validated-fact → information
extraction → assertion → assertion contract → route → router / hybrid pipeline →
promoted / escalated → diagram → Go example (`Contract`, `Choose`, `Decision`) →
limits of the example → evidence vs. value / shared validation → agreement vs.
disagreement → evaluating the router → guidelines → next post. The post follows it.

No internal references leak (no "curriculum," "ledger," or "as we saw in Chapter N").

### Findings (most severe first)
1. [voice, minor, open] L70–76, L84: several consecutive "the example does not…" caveats
   (hardcoded flags, no prerequisite detection, stops at the review queue, no
   reprocessing). Each is accurate and answers a persona critique, but together they
   read as a hedging stack. Optional: fold two of them into one sentence → author.
2. [cohesion, minor, open] L13: the bridge from ch14.06 (NER vs. LLM extraction costs) is
   implicit — "cost per extracted fact that survives validation, not the price of a model
   call" restates that post's point, but doesn't say a previous installment compared
   methods. Stands alone either way; optional one-clause bridge → author.
3. Resolved from the previous review: finding 8 (diagram validates human review, code
   stops at the queue) is now stated explicitly at L84.

### Cohesion with neighbors
- Series named and linked (L13, L108).
- Bridge from ch14.06: implicit (see finding 2); hook is not reused.
- Bridge to ch14.08 (cost-aware extraction pipeline design): L108 points to storage,
  caching, correction, and deletion — matches that module.

### Evidence
No numbers or citations beyond invented fixture values. Every claim (separate validation
checks, agreement not proof with shared upstream parsing, disagreement escalates, track
precision/recall/coverage/abstentions/review rate/latency/cost per accepted assertion,
include format changes and adversarial inputs, compare against single-method baselines,
record route and extractor/policy versions) appears in the module
(ch14.07 L7, L19, L36, L40). Code statements match `book/examples/ch14.07-extraction-method-selection/main.go`
(fixtures L125–129, due-date automation at `Payment`, `Reconcile`, `Outcome`) and its
`go run` output, including `escalated: span not found in source`.

### What's working
- The hook maps onto the routes: XML field (parser) and penalty clause (review).
- The 14-line `switch` excerpt matches `main.go` L57–70 exactly and carries the thesis
  (consequence before cost).
- Value vs. span distinction (L82) is sharper than the draft's.
- Six imperative guidelines, each traceable to a section.

### Next step
Ready. Optional author polish on findings 1–2.
