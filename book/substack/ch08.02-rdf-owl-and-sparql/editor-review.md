## Editor Review — book/substack/ch08.02-rdf-owl-and-sparql/post.md (Post mode, Phase 3 after the Astra rewrite)

### Verdict
ship. Astra's rewrite (no author notes; author approved) keeps the single argument, defines every term before the post depends on it, and fixes the open first-pass findings. One small mechanical fix was made in this pass (finding 1). Findings 2–4 are minor and left to the author.

Line numbers refer to `post.md` (1,449 words of body text, front matter excluded).

### Concept trace
Generated with `term_trace.py` (saved in `term-trace.txt`) and then checked by reading `post.md` top to bottom. No cold-read subagent was run in this pass.

| term | first use | explained at | status |
|---|---|---|---|
| reasoner | L9 | L9 ("the software that derives facts from declared rules") | ok |
| LLM | L11 | L11 (expanded) | ok |
| ontology | title, L13 | L13 | ok |
| context / series | L15 | L15 ("building the information a model sees") | ok |
| knowledge graph | L19 | L19 | ok |
| RDF, triple, IRI | L19 | L19 | ok |
| RDFS, domain, range | L21 | L21 | ok |
| entailment, asserted graph | L23 | L23 | ok |
| OWL, OWL profile | L25 | L25 ("a supported subset of the language") | ok: the first-pass "OWL profile" gap is closed |
| open-world assumption | L27 | L27 | ok |
| SHACL, shape | L33 | L33 | fixed in this pass: the acronym is now expanded |
| closed-world | L33 | L33, by contrast with L27 | ok |
| ingestion boundary | L35 | L35 | ok |
| `incoming`, `schema`, `activeVendor`, `ex:`, `RDFType` | L39 | L39, before the code block | ok |
| entailment regime | L45 (code comment) | L58, the sentence after the block | ok: explained right after the verbatim excerpt |
| `rdfs:range` | L44 (code comment) | L21 ("range") | minor: the `rdfs:` prefix itself is not named; readable from context |
| SPARQL | L66 | L66, before the diagram | ok |
| quarantine | diagram node, L72 | L72 | ok |
| provenance, dataset version | L74, L76 | L74, L76 | ok |

Introduction order this piece needs: typo hook → reasoner → ontology → knowledge graph / RDF triples / IRIs → RDFS domain and range → entailment vs asserted graph → OWL → open world → SHACL shapes as the closed-world check at the ingestion boundary → validation order (code) → SPARQL retrieval and the diagram → quarantine, provenance, freshness → bounded and checked queries → smallest-mechanism close. `post.md` follows this order.

### Findings (most severe first)
1. [cohesion] L33: "SHACL" was the only standard named without its expansion → added "(Shapes Constraint Language)". **Fixed.**
2. [evidence] L21, L44–L58: the range-inference typo remains an illustration the post adds; the module states the domain case (module L33). It follows from the RDFS rules and the companion tests pin it. Carried over from first-pass finding 8; the author may want the range sentence added to the module. → author / write
3. [evidence] Astra dropped the Allemang & Sequeda numbers (72% / 8% / 20%) and kept only the scoped description and link (L84). Nothing new was added; the claim is weaker than the module's but still accurate. → author, optional
4. [flow] L80: "the query for electronics suppliers" refers to the example's `VendorsInCategory` call, which the post doesn't show. The sentence still reads ("In the Go example…"). → leave

### Cohesion with neighbors
- Bridge (L15): names the series and summarizes the previous post (ch08.01, "Your Graph Edge Forgot the Contract") without depending on it. ch08.01 ends by promising "RDF, OWL, SHACL, and SPARQL… assign each invariant… to the mechanism that actually enforces it"; this post delivers that (Guideline 1). The hooks differ (stale contract edge vs range-inference typo).
- Forward pointer (L99): entity resolution and permission-scoped traversal, matching ch08.03.

### Checklist (Phase 3)
- Front matter present (title, subtitle, module, mood, scheduled); 1,449 words; stands alone, no chapter references.
- Diagram: absolute raw GitHub PNG link with caption, no mermaid block; `diagram-1.mmd` and `diagram-1.png` both exist; Astra did not change the diagram.
- Code: the 12-line excerpt matches `book/examples/ch08.02-rdf-owl-and-sparql/graph_test.go` L22–33 verbatim; gofmt clean, `go vet` and `go test` pass, `go run .` prints the claimed outputs; the post links the folder.
- `## Guidelines`: 6 imperative rules, each traced to a section.
- Links all absolute. Numbers and citations are in the module (RDF, OWL, SHACL, SPARQL specs; Allemang & Sequeda 2024).
- Miriah's notes: empty on all three reviews, by approval.
- Thumbnail title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- `astra-summary.md` is empty (Astra's 3-line reply wasn't captured); cosmetic.

### What's working
- The hook resolves inside the post's own code: same input, same shape, opposite answers.
- "Keep the rejection path visible" gives quarantine an operational meaning the draft lacked.
- The close ("An ontology tells a reasoner what follows. A validator gives your application grounds to refuse a record.") states the thesis in two lines.

### Next step
Mark ready. Optional author calls: findings 2 and 3.
