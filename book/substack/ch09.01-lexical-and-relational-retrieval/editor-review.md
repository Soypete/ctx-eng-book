## Editor Review — book/substack/ch09.01-lexical-and-relational-retrieval/draft.md (Post mode)

### Verdict
ship (after the cohesion fixes below, which were applied to draft.md in this pass)

Line numbers refer to the first draft, before fixes. Helper output is in
`term-trace.txt`. No cold-read subagent was available in this run, so the trace is
the helper plus a manual top-to-bottom read.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| context engineering | L14 | L14, same sentence | ok |
| retrieval | L8 ("runs a search"), L18 | L18 | ok (plain use before L18 is ordinary English) |
| lexical search | L20 | L20 | ok |
| BM25 | L20 | L49 (pointer "more on that below" at L20) | ok, forward reference is flagged in-text |
| dense search / embeddings | L21 | L21 | ok |
| graph traversal | L22 | L22 | ok |
| relational lookup | L23 | L23 | ok |
| candidate generator | L25 | L25 | ok |
| authority / semantics / scope / freshness / evaluation | L31–35 | L31–35 | ok |
| tenant | L33 | never | was: never explained (SaaS readers mostly know it; data/AI readers may not) → fixed: glossed at first use |
| analyzer | L51 | L51 | ok |
| the companion example | L51 | L74 | was: **used before explained** → fixed: introduced at L51 with link and one-line description; L74 now refers back |
| system of record | L59 | never (L23 says "the database that owns the fact") | was: **two names for one thing / never explained** → fixed: L23 now names it "the system of record" |
| keyword field | L53 | L53 | ok |
| effective time | L34 | L66 comment ("as of") | ok, the SQL comment makes it concrete |
| cosine similarity | L82 | never | was: never explained, and the "9 vs 0.8" numbers were illustrative but unsourced → fixed: removed the numbers and the term |
| fusion step | L82 | never | was: never explained → fixed: glossed as a step that deliberately combines rankings |
| judged queries | L84 | never | was: never explained → fixed: glossed as queries with known correct answers |

Introduction order this piece needs: invented failure (search answered an authority
question) → context engineering / series → retrieval and its four kinds →
candidates vs. authoritative lookups → five reliability questions → route first
(diagram) → BM25 + analyzer + companion example → scoped, versioned lookup (SQL) →
"not found" is an answer → planned hybrids → per-route evaluation → Guidelines → bridge
to dense retrieval.

### Findings (most severe first)
1. [cohesion] L51: "the companion example" is used before L74 introduces and links it → introduce it at first use with the link and one sentence (small Go program, invented data, no database or model) and make L74 refer back → fixed in draft.
2. [cohesion] L59: "system of record" appears without definition; L23 calls the same thing "the database that owns the fact" → use one name and define it at L23 → fixed in draft.
3. [evidence] L82: "a BM25 score of 9 and a cosine similarity of 0.8" introduces illustrative numbers and an undefined term not in the module → say scores from different retrievers are on different scales without inventing values → fixed in draft.
4. [cohesion] L82, L84: "fusion step" and "judged queries" never explained → one-clause glosses → fixed in draft.
5. [evidence] L49: "the things dense search tends to blur" is a comparative claim the module doesn't make (the module removed semantic/lexical absolutes) → state what BM25 is effective for without the comparison → fixed in draft.
6. [cohesion] L33: "tenant" unexplained for non-SaaS readers → gloss at first use → fixed in draft.

### Cohesion with neighbors
- Series: names the context engineering series and defines it in one line (L14).
- Bridge back: one line on the previous post (per-language extraction scores) that
  doesn't depend on having read it; the hook (a stale note answering a plan question)
  doesn't repeat that post's hook (a dashboard score and a mis-parsed amount).
- Bridge forward: closes by pointing to dense retrieval and governable semantic search,
  matching the next module (ch09.02).

### What's working
- The hook is concrete and the failure is the post's argument: the search "worked."
- The diagram adds something the prose doesn't: only the lookup path skips verification.
- The `ERR-4012` example shows BM25 ≠ exact match with a real, tested ranking rather than
  an assertion; the README and tests match the numbers in the post.
- "'Not found' is an answer" is a sharp, memorable rule that ties to Guideline 5.

### Next step
Send draft.md to the three persona reviews.

---

## Editor Review — book/substack/ch09.01-lexical-and-relational-retrieval/post.md (Post mode, Phase 3 after Astra)

### Verdict
ship (one cohesion fix applied to post.md in this pass)

Helper: `term_trace.py post.md` plus a manual top-to-bottom read. No cold-read subagent
in this run.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| context engineering | L13 | L13, same sentence | ok |
| retrieval | L19 | L19 | ok |
| lexical search / BM25 | L21 | L21 | ok |
| dense search / embeddings | L22 | L22 | ok |
| graph traversal | L23 | L23 | ok |
| relational lookup / system of record | L24 | L24 | ok (one name throughout) |
| candidates | L26 | L26 | ok |
| scope / tenant | L28 | L28 | ok |
| companion Go example, `Need` | L40 | L40 | ok (introduced with link before use) |
| `Route`, `codeLike` | L42 | L42, before the excerpt | ok |
| analyzer | L68 | L68 | ok |
| keyword field | L72 | L72 | ok |
| effective time | L78 | L78 | ok |
| provenance / fusion step | L94 | L94 | ok |
| judged queries | L96 | L96 | ok |

Introduction order: invented failure → context engineering / series → bridge from the
multilingual-extraction post → retrieval and its four routes → candidates vs. lookup →
scope/tenant → diagram → route before searching (companion example) → BM25 ≠ exact
match → lookup contract (freshness, authority, "not found") → deliberate hybrids and
per-route tests → Guidelines → bridge to dense retrieval.

### Findings (most severe first)
1. [cohesion] L13: Astra dropped the bridge from the previous post (ch08.10, per-language
   accuracy scores) that the draft had → restored as one sentence that doesn't depend on
   having read it → fixed in post.md.

No other findings. All glosses added in the draft pass survived the rewrite; no internal
references leak; every number/claim traces to the module (BM25 factors, analyzer and
keyword-field caveat, parameterization/row-level policy/isolation, judged queries and
lookup failure cases, the bridge to dense retrieval). The "not found" rule is worded as
the author's argument.

### Phase 3 checklist
- Front matter (title, subtitle, module, mood, scheduled) present; ~1,520 words.
- Stands alone; no "as we saw in Chapter N".
- diagram-1.png embedded by absolute raw GitHub URL with caption; no mermaid block;
  diagram-1.mmd and .png committed and unchanged.
- Code excerpt (11 lines) matches `Classify` in book/examples/.../retrieval.go;
  gofmt clean, go vet and go test pass; go.mod present; post links to the folder.
- `## Guidelines` has 7 imperative rules, each traceable to the post.
- All links absolute. Miriah's notes empty (author OK to proceed without notes).
- Only post.md is new in the module folder (astra-summary.md empty); thumbnail.html
  title matches post.md, so no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### Next step
Mark ready.
