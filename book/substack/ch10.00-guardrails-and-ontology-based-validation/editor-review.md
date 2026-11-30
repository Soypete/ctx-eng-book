## Editor Review — book/substack/ch10.00-guardrails-and-ontology-based-validation/draft.md (Post mode)

### Verdict
ship (for persona review). The cohesion findings below were fixed in `draft.md` during this pass. Nothing worse than minor remains.

Note: there was no cold-read subagent in this run. The concept trace comes from `term-trace.txt` (helper output) plus a manual top-to-bottom read.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| guardrail | L8 (hook, loosely) | L18 | ok. The hook uses it the everyday way, and L18 defines it before the argument relies on it |
| context (model's) | L18 | L18 | fixed: was used without a gloss; now "everything the model is shown when it answers" |
| host | L29 | L29 | ok |
| proposal (model proposes fields) | L29 | L29 | ok |
| boundaries: input / retrieval / output / execution / postcondition | L33–39 | L35–39 | ok. Each bullet says what the boundary protects |
| tool call | L41 | L41 | fixed: was never explained; now glossed inline |
| side effect | L38 | n/a | common engineering vocabulary |
| ontology | L49 | L49 | ok |
| RDFS / OWL | L51 | L51 ("ontology languages ... built for inference") | ok for this audience. The example sentence shows the behavior |
| JSON Schema, database constraints | L53 | n/a | common vocabulary |
| SHACL | L53 | L53 | ok |
| principal | L55 | L55 | fixed: the old draft used it in the chain (L60) and defined it after the code block |
| policy version | L55 | L55 | fixed: same as principal |
| idempotency key | L69 / L76 | L69 | fixed: the old draft defined it after the Go excerpt that used it |
| `h`, `p`, `key`, `h.decide` in the excerpt | L71–85 | L69 | fixed: the excerpt's identifiers are now named before the code |
| companion Go example | L69 | L69 ("runs that chain against invented data") | ok, linked |
| fail open / fail closed | L98, L109 | L98 | fixed: "fail closed" was used in Guidelines without explanation |
| closed-world check | Guideline 4 | never | fixed: reworded to "Reject with a validator, not an ontology" |
| Lexicon / Semantics / Pragmatics | not used | — | intentionally left out. That is book framing a post reader doesn't need |

Introduction order this post needs: failure scene → guardrail → four questions → host and proposal → five boundaries (with context and tool call) → ontology vs validator → principal and policy version → validation chain → idempotency key and excerpt identifiers → code → failure outcomes, fail closed → measurement → guidelines → bridge to personalization.

### Findings (most severe first)
1. [cohesion] L55–67 (old): `principal` and `policy version` were defined after the chain that uses them → move the definitions before the chain → **fixed**.
2. [cohesion] L69–90 (old): `idempotency key` was defined after the excerpt, and `h`/`p` were never named → name all excerpt identifiers before the code → **fixed**.
3. [cohesion] L41: "tool call" was never explained, and the post doesn't otherwise mention tools → inline gloss → **fixed**.
4. [cohesion] Guideline 4 used "closed-world," which the body never sets up → reword → **fixed**.
5. [cohesion] Guideline 6 used "fail closed" without explanation → define fail open/closed at L98 → **fixed**.
6. [cohesion/neighbors] L12: the bridge from the previous post (context precision and recall, ch09.05) was written from that module's outline because its draft doesn't exist yet. It summarizes the previous post in one clause and doesn't depend on it. → Check the wording against the ch09.05 draft once that draft exists → author.
7. [evidence] L8: the $900 scenario is labeled invented (L10), and the post introduces no statistics. The claim that RDFS/OWL infer types instead of rejecting records (L51) matches the module's Chapter 8 reference. → none.
8. [voice] L100: a run of four questions in a row reads a little list-like. → Optional tightening by the author or Astra.
9. [argument] Guidelines 2 and 6 (authorize before retrieval; fail closed on outage) are argued in the post but not exercised by the companion code. They are still testable as written. → Optionally add a validator-outage test to the example later → author.

### What's working
- The hook shows the thesis instead of stating it: the filter worked and still failed, because it stood at the wrong door.
- The four questions (what, where, evidence, failure) give readers a concrete test for the word "guardrail."
- The code excerpt is the post's sharpest claim made executable: an earlier allow counts as evidence, not authority. A test (`TestCommitReauthorizesAfterRevocation`) backs it.
- The close bridges to the next post (personalization as governed data access) without previewing that post's content.

### Next step
Send to the three persona reviews.
