## Editor Review — ch10.03-provenance-and-derived-context/post.md (Post mode)

### Verdict

**ship**. Phase 3 pass on Astra's `post.md`, 2026-11-29. Two cohesion findings were fixed in `post.md`; none remain open. The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Single-reader manual review below.

| term | first use | explained at | status |
|---|---|---|---|
| embedding | hook | hook (parenthetical: the vector the search index uses) | explained at introduction |
| context item / derived context | "Shorter does not mean unrestricted" | same paragraph | explained at introduction |
| child / parents | same section | same paragraph | explained at introduction |
| purpose / retention / tenant | same section | same paragraph | explained at introduction |
| provenance / lineage | "Keep the path" | same paragraph | explained at introduction |
| effective vs retrieval time | lineage record list | next paragraph | explained right after use |
| tombstone | before the diagram | before the diagram | explained at introduction |
| `Derive`, `Usable`, `id`/`tenant`/`purpose` | "Put the rule where context enters" | lead-in to the excerpt | explained at introduction |
| context assembly | "Make deletion reach the answer" | same sentence | fixed (was used without a gloss) |
| replay | "Make deletion reach the answer" | same paragraph | explained at introduction |
| orphaned items | evaluation checks | same bullet | explained in context |

### Findings (most severe first)

1. [cohesion, fixed] Bridge in was missing: Astra dropped the sentence linking to the previous post (ch10.02, "Authorize Before You Rank"). Restored as one standalone sentence after the hook.
2. [cohesion, fixed] "context assembly" was used without explanation; now glossed as the step that gathers items into the model's prompt.
3. [evidence, note] No numbers or citations. Lineage fields, inheritance rule ("at least as restrictive"), hashes/protected stores, deletion through derived artifacts and indexes, the test list, and the metrics all come from the module. "Do not restart the retention clock" and "replay does not reproduce the model's answer" are direct inferences from the module's "derivation does not shed retention" and replay-of-assembly framing, not new claims. The scenario is labeled invented.

### Neighbor check

- Series: closing line names and links the series.
- Bridge in: one sentence summarizing ch10.02 (authorization shapes what each store returns before ranking or caching); the post does not depend on it.
- Bridge out: points to ch10.04 (permission to read is not permission to use for every job).

### Code

Excerpt (`Usable`, 13 lines incl. doc comment) matches `main.go` verbatim. `gofmt -l .` clean, `go vet .`, `go test .` (4 tests) pass. The post's description of the example's limits (no expiry check, no real authz, no index purge) matches the code.

### What's working

- One argument from hook to close, and an honest "what the example does not prove" paragraph.
- Diagram caption names the two things to notice.
- Six imperative, testable guidelines, each traceable to a section.
