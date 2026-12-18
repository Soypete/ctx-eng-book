## Editor Review — ch08.09-guardrails-for-extraction-validation/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-29. Two cohesion findings were fixed in place in `post.md`; no open cohesion, argument, or evidence findings. Single-reader trace (no cold-read subagent in this run).

### Concept trace (post.md)

Ran `.claude/skills/editor/scripts/term_trace.py post.md`, then read top to bottom.

| term | first use | explained at | status |
|---|---|---|---|
| extractor | hook | by action in the hook; "Extraction" defined in para 3 | fine |
| knowledge graph / relation / retrieval | para 3 | para 3 | explained at introduction |
| proposal / promotion | para 4 | para 4 | explained at introduction |
| gate | "Give validation a contract" | same sentence | explained at introduction |
| span, tenant, quarantine | gates 3, 4, 6 | same line | explained at introduction (quarantine before the diagram) |
| source class | gate 5 | — | fixed: now "the kind of record such as a support ticket or an access log" |
| calibration | "Keep confidence in its lane" | same paragraph | explained at introduction |
| `Proposal`, `Catalog`, `Record`, `Predicate`, `AllowedSources` | code section | described before the excerpt | fine |
| entailment check | "Test the hard gate" | same sentence | explained at introduction |
| decision record, superseded, replay | "Acceptance needs a history" | same paragraph | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] No bridge from the previous post: Astra dropped the ch08.08 link entirely. Para 4 now opens with the previous post's title ("Pick an Extractor per Field, Not per Fashion") and the hand-off: whichever method wins, its output needs a boundary before retrieval. Hooks differ (method choice vs. a negated false claim).
2. [cohesion, fixed] Gate 5 used "source class" without saying what a class is; the later code section relied on it (`support_ticket`, `access_admin_log`).
3. [evidence, note] All claims trace to the module: the six gates (module's seven with authority and conflicts merged), uncalibrated self-reported confidence, thresholds on a labeled set per relation type, consequence-based approval regardless of score, decision-record fields, the counterexample list, false acceptance/false rejection, downstream use of unapproved state, open-world absence (outline), and the multilingual close. No new numbers; the example's scores are labelled invented.

### Neighbor check

- Previous (ch08.08, "Pick an Extractor per Field, Not per Fashion"): its close promises "what validation can actually prove, and why model confidence isn't a reason to accept a fact" — this post delivers both; now bridged by title.
- Next (ch08.10, multilingual extraction): the close points to aggregate accuracy hiding per-language failures, matching the module's last line.

### Code

- 15-line `Validate` excerpt matches `book/examples/ch08.09-guardrails-for-extraction-validation/main.go` L89–103 verbatim.
- `go.mod` present; `gofmt -l .` clean, `go vet .`, `go test .` pass; `go run .` output matches the post (accept / reject at source / reject at authority / review at promotion for the access log).

### Phase 3 checklist

- Front matter present; ~1,530 words; stands alone (no chapter references).
- Diagram embedded via absolute raw GitHub URL with caption; no mermaid block; `.mmd` and PNG exist and are committed; Astra did not change the diagram.
- `## Guidelines` has 6 imperative rules, each traced to a gate or section.
- All links absolute. No author notes (approved rewrite without notes).
- Astra touched only `post.md` (untracked); `astra-summary.md` is empty.
- Title unchanged from `thumbnail.html`; thumbnail not re-rendered.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

---

## Editor Review — ch08.09-guardrails-for-extraction-validation/draft.md (Post mode)

### Verdict

**ship** (to persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in place in `draft.md` (below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is a single-reader trace.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| extractor | L8 | L8 by action ("reads it and emits"), L16 formally (extraction) | fine: the hook shows what it does |
| proposal | L12 | L12 ("a candidate statement nobody has checked yet") | fixed (was used before explained; section heading L14 relied on it) |
| knowledge graph / statement / relation | L16 | L16 ("statements that connect two entities through a named relation") | fixed (relation was implicit) |
| retrieval | L16 | L16 | explained at introduction |
| promotion | L18 | L18 | explained at introduction |
| validation contract | L20 | L20 (list of what validation can and cannot establish) | explained at introduction |
| calibrated | L28 | L28 | explained at introduction |
| consequence | L30 | L30 (by example) | explained at introduction |
| gate | L34 | L34 ("each one answering a single question") | explained at introduction |
| predicate / endpoint | L36–37 | — | fixed (two names for one thing: now "relation" and "the two entities it connects" throughout prose and Guidelines; `renews_with` stays as code) |
| span | L38 | L38 | explained at introduction |
| tenant | L39 | L39 | explained at introduction |
| quarantine | L41 (and the diagram) | L41 | fixed (was first explained at L79, after the diagram used it) |
| companion example, `Catalog`, `Proposal`, `Record` | L51–53 | L51 (what it does, no model), names readable in context | fine |
| entailment check | L73 | L73 | explained at introduction |
| decision record | L77 | L77 | explained at introduction |
| contract version | L77 | — | fixed (now "the version of the rules it was checked against") |
| RAGAS, DeepEval | L81 | L81, linked, framed as optional tools the reader may already use | fine |

Introduction order: failing example → series bridge + proposal → knowledge graph / extraction / retrieval → promotion → what validation can prove → why one confidence threshold fails (calibration, consequence) → six gates (span, tenant, quarantine) → diagram → code → decision record → testing and metrics → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L12/L14: "proposal" carried the section title before it was explained. L12 now defines it as a candidate statement nobody has checked yet.
2. [cohesion, fixed] L36–37, L88–89: "predicate" and "endpoint" were used alongside "relation" and "entities" for the same things. Prose and Guidelines now use relation/entities only.
3. [cohesion, fixed] L41/L43/L79: the diagram and gate 6 used "quarantine" before L79 explained it. The definition moved to gate 6.
4. [cohesion, fixed] L77: "contract versions" relied on an internal term. Reworded as the version of the rules the proposal was checked against.
5. [flow, fixed] L26: "The ticket above scored 0.97" attributed the extractor's score to the document. Now "The Acme statement scored 0.97."
6. [cohesion, note for Astra] L12: the bridge paraphrases the previous module (ch08.08, method per field) because its draft did not exist when this one was written. Once `ch08.08-knowledge-extraction-methods/post.md` exists, quote its title in the bridge and make sure its hook isn't also a negation example.
7. [evidence, note] The post has no numbers beyond the invented example's scores (0.97, 0.99, 0.62), which are labelled invented. All claims (validation is not truth, confidence is not calibrated by default, consequence-based promotion, authoritative-source requirement, decision-record fields, counterexample list, metrics) are in the module. "A fact missing from the graph is not evidence that it is false" is the module's open-world correction in plain words. RAGAS/DeepEval appear in the module; the post drops the module's internal "curriculum" framing and keeps them as an analogy.

### Neighbor check

- Previous (ch08.08, Knowledge Extraction Methods): bridged at L12 without depending on it; different hook (method choice vs. a negated false claim).
- Next (ch08.10, Multilingual Extraction Is an Evaluation Problem): the close points to aggregate scores hiding a failing language, which matches its outline.

### Code

- 15-line excerpt matches `book/examples/ch08.09-guardrails-for-extraction-validation/main.go` verbatim.
- `gofmt -l .` clean, `go vet .`, `go test .` (11 cases), `go run .` all pass. The run output matches what L71 claims (accept / reject at source / reject at authority / review at promotion).
- The README and L73 state the keyword negation check's limits.

### What's working

- The hook is a concrete, well-formed false claim that a schema check passes, which is exactly the post's argument.
- The narrow "what validation proves" contract appears early and the close returns to it.
- Each guideline is testable and traces to a gate the code implements.

### Next step

Persona reviews (step 5).
