## Editor Review — ch08-knowledge-graphs-and-semantic-context/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-29. No open cohesion or evidence findings. Miriah's notes sections were empty in all three reviews (author OK), so there were no notes to apply.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| store / relationship (hook) | L11 | L11 in context | fine for a hook; formalized at L53–55 |
| proposal (extraction output) | L13 | L13 ("a proposal until it is validated") | explained at introduction |
| knowledge graph, node, edge | L15 | L15 | explained at introduction (fixes the Phase 1 minor note) |
| semantics | L19 | L19 | explained at introduction |
| schema, taxonomy, ontology | L23 | L23 | explained at introduction |
| identity, provenance, time, scope/authority, coverage | L27–31 | L27–31 | explained at introduction |
| open-world / closed-world assumption | L33 | L33 | explained at introduction; supported by the chapter's "turn absence into negation" and defined in ch08.01/ch08.02 |
| meaning layer | L41 | L41 | explained at introduction |
| companion Go example | L51 | L51 (invented vendors, no model, no graph DB) | explained at introduction |
| assertion, predicate, `has_signed_dpa` | L53 | L53 | explained at introduction |
| `Covered` | L55 | L55 | explained at introduction |
| `Ask`, `t`, `expired` | L57 | L57 | explained before the excerpt |
| `Answer` / `Status` / `Reason` / `Evidence` | L77 | L77 | explained at introduction |
| BM25, embedding-similarity search, reranking | L95 | L95 | explained in context |
| multi-hop questions | L97 | L97 | explained at introduction |

No two-names-for-one-thing issues: the rewrite unified the hook's "link" to "relationship" in prose; "edge" appears only in the definition and the code comment. No internal references leak ("curriculum" and notebook names are absent).

### Findings

None open. Checked and passing:

- Front matter: `title`, `subtitle`, `module`, `mood: confused`, `scheduled: 2026-12-25`.
- Length: ~1,450 words (900–1,600).
- Stands alone; bridge from the previous post (extraction as proposal) at L13 and to ch08.01 (schemas, taxonomies, ontologies) in the close.
- Diagram: `diagram-1.png` embedded with absolute raw GitHub URL and caption; no mermaid block; `diagram-1.mmd` and PNG both exist and Astra did not change the diagram.
- Code: 13-line excerpt matches `semantic.go` L52–64 verbatim; folder linked, program not pasted. `gofmt -l` clean, `go vet` clean, `go test -count=1` passes (6 tests, including `TestSameAssertionWasYesWhileInForce`, which the post cites); `go run .` prints yes / no / unknown for Ridgeline / Harbor / Copperleaf as the post says.
- Guidelines: 5 imperative, testable rules, each traceable to a section.
- Links: all absolute. No numbers or citations; claims trace to the chapter intro (least elaborate representation, distinctions, the model's forbidden silent decisions, graphs not universal memory, steelman baseline with BM25 and reranking over the same pages with per-edge provenance). The coverage-section advice (snapshot, cutoff, failed vs. unprocessed) is argued design guidance, framed as "I would," and stated as a limit of the example.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- Thumbnail: `thumbnail.html` title matches `post.md`; no re-render needed.

### Cohesion with neighbors

- Overlap watch remains: ch08.05 (instance coverage) and ch08.06 (property completeness) should not reuse the vendor DPA scenario.
