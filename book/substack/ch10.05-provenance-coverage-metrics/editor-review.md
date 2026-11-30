## Editor Review — book/substack/ch10.05-provenance-coverage-metrics/post.md (Post mode, Phase 3)

### Verdict
ship (two small fixes applied in place; no open cohesion findings)

### Concept trace (post.md)
| term | first use | explained at | status |
|---|---|---|---|
| citation vs. traceability | hook | para 2-3 ("a citation is a pointer, not a lineage") | ok |
| context item | "Give the check something to check" | same sentence | ok |
| provenance / lineage | same section | same paragraph | ok |
| graph path | per-type list | inline dash gloss | ok |
| provenance contract | after per-type list | same sentence, then summary-contract table | ok |
| `Item` / `Contracts` / `Missing` | before excerpt | sentence before the code block | ok |
| confidence | governance paragraph | "items that represent uncertainty" | ok |
| item / field coverage | "Name the denominator" | formulas | ok |
| included vs. candidate denominator | denominator-trap paragraph | same paragraph | ok |
| assembly / assembly manifest | "Put the check where context is assembled" | bolded definitions | ok |
| role / gate | same section | bolded definitions before the manifest table | ok |
| release gate | before diagram | bolded definition | ok |
| adapter | regression paragraph | bolded definition at first use | ok |
| fingerprint the case set | same paragraph | dash gloss | ok |
| replay | deletion section | bolded definition at first use | ok |
| claim-support coverage | boundary paragraph | formula in prose | ok |
| agent | closing bridge | "a model that calls tools in a loop" | ok |

### Findings (most severe first)
1. [cohesion with neighbors] (fixed): Astra's rewrite dropped the bridge from ch10.04 ("Access Is Not Permission for Every Use"), whose closing promises this topic. Added one sentence before the thesis: access is not permission for every use, derived records must remember their sources, and this post asks whether that evidence survives assembly. It still reads standalone.
2. [standalone] (fixed): "The module supplies no universal numeric release threshold" referred to the book. Reworded to "There is no universal numeric release threshold; consequence determines the gate."
3. [evidence] ok: the 6/6, 2/6, and per-field counts match `go run .` output in `book/examples/ch10.05-provenance-coverage-metrics`. The post correctly says the example measures the whole supplied sample, not just included items. Per-type evidence lists, the confidence rule, the separation of governance fields, the claim-support formula, the consequence-based thresholds, adapter and transformation-version segmentation, and the test list all trace to the module. Invented opening scenario is labeled as invented.
4. [code] ok: the excerpt is 15 lines and matches `Missing` in `provenance.go` verbatim (including the doc comment). The `Gate` behavior described (unknown role falls to Exclude) matches the source.
5. [persona edits] addressed by Astra: the denominator contradiction (data), showing a contract (full-stack), a manifest example (full-stack), closing the deletion loop (both), and the empty-evidence product decision (full-stack). Miriah's notes sections were empty; the author OK'd proceeding.

### What's working
- One argument throughout, and the closing paragraph restates it without overclaiming.
- The summary-contract table and three-row manifest make the abstract terms buildable.
- Explicit limits: presence is not validity, coverage is not correctness, claim support is measured separately.

### Next step
Ready. Paste `post.md` into Substack with `thumbnail.png` as the header.
