## Editor Review — ch08.03-entity-resolution-and-relationship-traversal/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-29. One cohesion finding (missing bridge from the previous post) was fixed in place. No open cohesion, argument, or evidence findings. Manual top-to-bottom read plus `term_trace.py` output (`term-trace.txt`, regenerated from `post.md`).

### Concept trace

Line numbers refer to `post.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| knowledge graph / node / edge | L9 | L9 ("records are nodes and typed relationships between them are edges") | explained at introduction |
| model context | L11 | L11 ("the information the model receives") | explained at introduction |
| ontology / reasoner / validator (bridge) | L13 | L13 (contrasted in one sentence) | fixed: added bridge from ch08.02 |
| entity resolution | L19 | L19 | explained at introduction |
| CRM | L19 | L19 ("customer relationship management system, or CRM") | explained at introduction |
| evidence tiers / embedding similarity | L23–28 | L23–28 ("comparing vector representations of records") | explained in context |
| assertion / domain identity | L34 | L34 | explained at introduction |
| companion Go program, `Assertion`, `Records`, `Revoke` | L36–49 | L36–49 (table and prose) | explained in context |
| unified customer | L53 | L53 ("a governed view over source records") | explained at introduction |
| traversal / path / provenance | L57 | L57 | explained at introduction |
| tenant | L59 | L59 | explained at introduction |
| `orderPlan()`, `MaxDepth`, `MaxNodes` | L65 | L65 | explained at introduction |
| `p`, `g`, `e`, `visited`, `excluded` | L69 | L69 | explained before the code |
| split identity, hub | L102 | L102 (inline glosses) | explained at introduction |

### Findings (most severe first)

1. [cohesion, fixed] L13: Astra's rewrite dropped the bridge from the previous post (ch08.02, "An Ontology Is Not a Validator"), so the post opened cold with no link back to the series' last step. Added three sentences: the ontology/validator split from last time, both assume identifiers point at the right thing, this post is about when they don't. No new claims.
2. [evidence, note] No numbers or citations beyond the example's own demonstration settings (`MaxDepth` 3, `MaxNodes` 20), which the post labels as demonstration settings. All substantive claims (shared/recycled contact data, households/employers as shared neighbors, thresholds route decisions, governed view with per-source authority, authorize during expansion because of ranking/counts/fetches, visible edge does not authorize its object, split identity/stale/hub/cross-tenant failure injection) appear in the module.
3. [altitude, note] The post is careful to state what the example does not do (no snapshot/replay, no per-user authorization, no freshness fields). That honesty is the module's own correction and should stay.

### Evidence and neighbor check

- Bridges: opens from ch08.02 (fixed) and closes pointing to ch08.04 ("when a knowledge graph justifies its operational cost"), matching that post's title "Make Your Knowledge Graph Earn Its Keep".
- Code: the 14-line excerpt matches `book/examples/ch08.03-entity-resolution-and-relationship-traversal/traverse.go` lines 66–79 (indentation reduced). The `Assertion` table values match `main.go`/`resolve.go`. The quoted exclusion line matches `go run .` output. `gofmt -l .` clean, `go vet .`, `go test .` pass.
- Diagram: `diagram-1.mmd` unchanged by Astra; `diagram-1.png` exists, linked by absolute raw GitHub URL with a caption.
- `substack_draft.py --dry-run` succeeds with a non-empty body.
- Miriah's notes: all three review files have empty notes sections; nothing to apply.

### Next step

Mark `ready`.
