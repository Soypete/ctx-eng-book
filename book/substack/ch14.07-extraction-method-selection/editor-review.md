## Editor Review — book/substack/ch14.07-extraction-method-selection/draft.md (Post mode)

### Verdict
ship (after the in-place cohesion fixes listed below; no open cohesion findings)

### Concept trace
Candidates from `python3 .claude/skills/editor/scripts/term_trace.py draft.md` (saved as
`term-trace.txt`) plus a manual read. Line numbers refer to the current `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| LLM, PDF, XML, JSON, ISO date, regex | L8, L36, L41 | — | common vocabulary for the audience; no explanation needed |
| e-invoice | L8 | L8 ("XML e-invoice") | ok after fix (was unexplained "e-invoice") |
| contract (bridge) | L12 | L12 ("the same definition of a correct result") | ok after fix (was used before the assertion contract was defined at L20) |
| accepted assertion (bridge) | L12 | L12, reworded to "an extracted fact that survives validation and review" | ok after fix (was "accepted assertion" before "assertion" was defined) |
| information extraction | L16 | L16 | ok |
| assertion | L16 | L16, with three examples | ok |
| assertion type | L18 | L18 (deterministic fields / ambiguous language / relationships) | ok |
| assertion contract | L20 | L20–27 (bulleted parts) | ok |
| source span, provenance, abstention | L22–26 | same lines | ok |
| consequence / acceptance policy | L27 | L29 (search date vs payment date) | ok |
| route | L31 heading | L33 ("I call each one a route") | ok after fix (heading used it with no definition) |
| parser / rules / trained model / LLM / human review | L35–39 | same lines | ok |
| trained model vs specialized model | L37, L41 | — | fixed: was two names for one thing; now "trained model" throughout |
| router | L47 | L47 | ok |
| hybrid pipeline | L47 | L47 ("pipelines that mix methods") | ok after fix (was used before explained) |
| promoted / escalated | L47 | L47 | ok after fix (was first used in the alt text and L74 with no definition) |
| companion Go example | L53 | L53 (invented document, fake extractors, link) | ok |
| `Contract`, `AutoCeiling` | L53 | L53 | ok after fix (`Contract` now tied explicitly to the assertion contract) |
| `Choose`, `Decision` | L53 | L53 ("a route plus the reason for it") | ok after fix (`Decision` was unexplained) |
| routing-policy version | L72 | L72 ("the version of the routing policy itself") | ok after fix |
| grounding | L76 | L76 ("the span really appears in the source") | ok after fix (cardinality / entity identity also reworded to plain language) |
| `Reconcile` | L82 | L82 (sends disagreements to review) | ok |
| precision, recall, latency | L86 | — | common vocabulary for the audience |
| cost per accepted assertion | L86 | L86 ("one that passed validation") | ok after fix |

Introduction order this piece needs: one-extractor failure → information extraction →
assertion → assertion type → assertion contract (span, labels, provenance, abstention,
consequence) → routes → router → promotion/escalation → companion code (`Contract`,
`Choose`, `Decision`) → shared validation → agreement vs. disagreement → evaluating the
router → guidelines → next post. The draft now follows this order.

Cold read: no subagent was available in this run, so the trace above is the author-side
read only. The persona reviews (step 5) act as the cold read.

### Findings (most severe first)
All cohesion findings below were fixed in `draft.md` during this pass.
1. [cohesion] L12: bridge used "contract" and "accepted assertion" before either was defined → reworded to plain-language definitions in the bridge itself → fixed.
2. [cohesion] L31–33: "route" was a heading term with no definition → L33 now names each candidate method a route → fixed.
3. [cohesion] L47: "hybrid pipelines" and "promoted" were used before being explained (promotion first appeared in the diagram alt text and the code walkthrough) → defined in L47 → fixed.
4. [cohesion] L37/L41: "trained model" and "specialized model" were two names for one route → unified on "trained model" → fixed.
5. [cohesion] L53: `Decision` and the link between `Contract` and the assertion contract were unexplained → one sentence each → fixed.
6. [cohesion] L76: "source grounding, cardinality, temporal rules, entity identity" was a jargon list → reworded in plain language → fixed.
7. [altitude] L53–70: the router excerpt was 16 lines including the function signature → trimmed to the 14-line `switch` body, with comments mirrored in `main.go` so excerpt and example match → fixed.
8. [argument, minor, open] diagram vs. code: the diagram sends human review into shared validation (as the module does); the example only queues review items and stops. Not a contradiction, but a reader who runs the code won't see reviewer output validated. Leave as is, or add one clause at L74 ("the example stops at the review queue") → author / Astra.

### Cohesion with neighbors
- Series: L12 names the series with a link.
- Bridge from ch14.06 (NER vs. LLM extraction costs): L12 restates its point in one sentence (compare against the same contract; price the validated fact, not the call) without depending on it, and does not reuse its hook (lifecycle cost / break-even volume).
- Bridge to ch14.08 (cost-aware extraction pipeline design): L102 points to whole-pipeline costs: storage, caching, correction, deletion. Matches that module's argument.

### Evidence
No unsupported numbers. All dates, IDs, and company names are invented and labeled as
invented (L10, L53). Claims (rules drift on format change, agreement is not proof when
methods share inputs, disagreement should escalate, evaluate the router against
single-method baselines, tolerances tied to consequence) all come from the module.

### What's working
- The hook is concrete and maps straight onto the five routes: the XML field (parser) and the penalty clause (review) bracket the argument, and the thumbnail card repeats them.
- "The order is the argument" (L72) makes the code excerpt carry the thesis instead of decorating it.
- The renewal-terms escalation in the run output gives readers a visible failure that shared validation catches.
- Guidelines are imperative and each maps to a section: contract (L20), parser (L35), consequence-first (L53), recorded route (L72), shared validation (L76), disagreement (L78), baselines (L88).

### Next step
Send `draft.md` to the three persona reviews (substack-prep step 5).
