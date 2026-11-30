## Editor Review — book/substack/ch10.00-guardrails-and-ontology-based-validation/post.md (Post mode, Phase 3 after Astra)

### Verdict
ship. No cohesion finding blocks publication. Two minor notes for the author are listed below.

There was no cold-read subagent in this run. The concept trace comes from `term-trace.txt` (helper output, regenerated against `post.md`) and a manual top-to-bottom read.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| guardrail | L9 (hook, everyday sense) | L13 | ok. The hook uses the everyday sense and L13 defines it before the argument depends on it |
| host | L17 | L17 | ok |
| proposal | L17 | L17 ("the model proposes fields") | ok |
| principal | L21 | L21 | ok |
| context (the model's) | L22 | L22 | ok |
| boundaries: input / retrieval / model output / execution / postcondition | L21–25 | L21–25 | ok. Each bullet says what it checks |
| tool call | L29 | L29 | ok |
| prompt injection | L29 | L29 | ok |
| ontology / knowledge graph | L35 | L35 | ok |
| RDFS / OWL | L37 | L37 (behavior described in the same sentence) | ok for this audience |
| JSON Schema, database constraints | L39 | n/a | common vocabulary |
| SHACL | L39 | L39 ("defines constraints over graph data") | ok |
| policy version | L41 | L41 | ok |
| `h`, `p`, `principal`, `h.Policy.Version`, `h.CurrentPolicy()` | L53 | L53, before the excerpt | ok |
| idempotency key / `key`, `h.decide`, `Commit` | L55 | L55, before the excerpt | ok |
| `Pay` | L59 excerpt | L74 | ok. Its meaning is clear from the name and the surrounding prose |
| `Decision`, `Boundary`, `Outcome`, `Reason`, the outcome names | L80 | L80 | ok |
| fail closed / fail open | L88 | L88 | ok, and defined before Guideline 6 uses it |

Introduction order the post uses (and needs): failure scene → guardrail → host and proposal → principal, context → five boundaries → tool call, prompt injection → ontology versus validators → policy version → diagram → companion example and excerpt identifiers → idempotency key → code → limits → decision outcomes → audit, fail closed/open → measurement → guidelines → bridge to personalization.

### Findings (most severe first)
1. [cohesion/neighbors] L9–13: Astra's rewrite has no one-line bridge from the previous post (ch09.05, context precision and recall). The post still stands alone, says which series it belongs to, and points to the next post at L102, so this doesn't block it. → Optionally add one clause tying the hook to the previous post → author.
2. [cohesion] L51, L53, L76: the companion code is called "the full Go example," "the demo," and "the example." Readers can follow this, but "two names for one thing" is the pattern this pass flags. → Optionally settle on one name → author.
3. [evidence] Every claim checked traces to the module: ontology vs. validators and RDFS/OWL inference (module L34), the mechanism list and the graph-query limit (module L36), the five boundaries (module L24–28), and the measurement list (module L81). The hook scenario is labeled invented, and Astra dropped the draft's "$900" figure, so the post has no numbers. → none.
4. [argument] The post's description of the tests matches `main_test.go`: malformed amount, unknown category, unknown report, over limit, missing approval, revoked permission, stale policy, mismatched commit, and retry. Guidelines 2 and 6 (authorize retrieval; fail closed on outage) are argued in the post but not exercised by the example, and the post makes no claim that they are. → none.

### What's working
- The new "limits worth keeping visible" paragraph (L74) is honest about what the demo doesn't prove: no atomic authorization and payment, a callback for the current policy, and an in-memory ledger.
- Every identifier in the excerpt is named before the code. The excerpt (12 lines) matches `Commit` in `main.go` exactly.
- The hook still shows the thesis: the filter worked and still failed, because it stood at the wrong door.

### Phase 3 checklist
- Front matter: title, subtitle, module, mood, scheduled. ok
- Length: about 1,440 words (900–1,600). ok
- Stands alone; no "as we saw in Chapter N". ok
- Diagram: absolute raw GitHub PNG link with a caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` are committed and unchanged. ok
- Code: 12-line excerpt matches `book/examples/ch10.00-guardrails-and-ontology-based-validation/main.go`; `go.mod` present; gofmt, go vet, and go test pass; the post links to the folder. ok
- `## Guidelines`: 7 imperative, testable rules. ok
- Links: all three are absolute. ok
- Miriah's notes: all three review files are empty, so there was nothing to apply.
- Title matches `thumbnail.html`, so the thumbnail needs no re-render.
- `scripts/substack_draft.py --dry-run` runs without error and produces a non-empty body.

### Next step
Mark ready.
