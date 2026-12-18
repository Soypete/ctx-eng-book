## Editor Review — ch08.01-schemas-taxonomies-and-ontologies/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-29. One cohesion finding was fixed in place in `post.md`; no open cohesion, argument, or evidence findings. Miriah's notes sections in all three reviews were empty (author OK to rewrite without notes).

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Manual review below; line numbers refer to `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph | L9 | L9 ("a store of entities and the named relationships between them") | explained at introduction |
| semantics | L13 | L13 | explained at introduction |
| semantic modeling | L19 | L19 | explained at introduction |
| provenance | L19 | L19 (em-dash gloss) | explained at introduction |
| competency question | L21 | L21 | explained at introduction |
| schema / taxonomy / ontology | L27–29 | L27–29 | explained at introduction |
| axioms | L29 | L29 | explained at introduction |
| namespace / display name | L37 | L37 | explained at introduction |
| triple | L45 | L45 | explained at introduction |
| RDF / W3C | L45 | L45 | explained at introduction |
| supply assertion | L47 | L47–49 | explained in context |
| `Agreement`, `Validate`, `CanSupply`, the example | L59 | L59 | explained at introduction |
| validation / inference | L96 | L96 | explained at introduction |
| RDF Schema, OWL | L98 | L98 | explained at introduction |
| open-world reasoning / closed-world validation | L98 | L98 | explained at introduction |
| reasoner | L98 | L98 | fixed (Astra dropped the gloss; restored) |
| SHACL | L98 | L98 | explained at introduction |
| SPARQL | L116 | L116 ("the graph query language") | explained at introduction |
| invariant | L116 | L116 ("a rule the system must maintain") | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] L98: "A supplier-type declaration can infer a type rather than reject a bad record" was vague and had lost the draft's "reasoner" gloss. Rewritten to the module's point (domain/range declarations infer types rather than reject statements): declaring that anything which `supplies` is a supplier lets a reasoner infer the type instead of rejecting the record.

### Phase 3 checklist

- Front matter: `title`, `subtitle`, `module`, `mood`, `scheduled` present. Title matches `thumbnail.html`; no thumbnail re-render needed.
- Length: about 1,430 words of prose (code, table, and image excluded), within 900–1,600.
- Stands alone: no "as we saw in Chapter N"; bridges from the ch08 intro post (semantics: what validated facts mean, for this task, at this time) and to ch08.02 (RDF, OWL, SHACL, SPARQL; invariants to enforcing mechanisms), which matches the previous post's forward pointer to this one.
- Diagram: `diagram-1.png` embedded by absolute raw GitHub URL with a caption; no ```mermaid block; `diagram-1.mmd` and PNG both exist and are unchanged by Astra.
- Code: 14-line excerpt matches `book/examples/ch08.01-schemas-taxonomies-and-ontologies/main.go` lines 74–87 verbatim; `gofmt -l .` clean, `go vet .` and `go test .` pass. The post links to the example folder. The test table and "ambiguous vendor name / missing source" sentence match `TestFlatEdgeOverclaims`, `TestAgreementCarriesSource`, `TestAmbiguousNameIsNotIdentity`, `TestInvalidAgreementNeverAuthorizes`.
- Guidelines: seven imperative rules, each traceable to a section.
- Links: all absolute (GitHub tree, raw GitHub diagram, Substack profile).
- Claims: no numbers or citations beyond the module. The added limits (invalid records skipped silently, first match returned, no arrival timestamp) describe the example's actual code, not new external claims. Freshness/lifecycle governance traces to the module's "Explicit Does Not Mean Correct" section.
- Astra scope: per `astra-summary.md`, only `post.md` changed; the module folders are untracked, so `git diff` has no baseline to compare against.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
