## Editor Review — ch12.03-mounts-namespaces-isolation/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-30. One cohesion finding (missing bridge from the previous post) was fixed in `post.md`; no open cohesion, argument, or evidence findings. Trace is a manual read plus `term_trace.py` (raw candidates in `term-trace.txt`).

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| tenant (Acme, Globex) | L9 by example | L17 defined | ok |
| context | L13 | L13 ("everything we put in front of a model") | ok |
| agent, host, tenant | L17 | L17 | explained at introduction |
| namespace (`/task/`, `/evidence/`, `/tools/`, `/scratch/`) | L19 | L19 | explained at introduction |
| mount, mount table | L21 | L21 | explained at introduction |
| traversal, sibling prefix, symbolic link | L25–27 | L25–27, each with a concrete path | ok |
| resolver | L35 | L35 | explained at introduction |
| sandbox, backend authorization | L37 | L37, before the diagram caption uses them | ok |
| `tenantDir`, `scratch`, `ns`, `os.OpenRoot`, `os.Root` | L47 | L47, before the excerpt | ok |
| provenance | L89 | L89 ("the item's origin") | ok |
| stale mount | L91 | L91 (revoked-permission example) | ok |

### Findings (most severe first)

1. [cohesion, fixed] L13: the rewrite dropped the bridge from the previous post (ch12.02, "Pipe Envelopes, Not Prose"). Added two sentences linking that post's dropped source/authorization to this post's address problem; they do not reuse its hook.
2. [evidence, note] "Stale mount" is illustrated as a view still accessible after revocation; the module lists stale mounts and shared-cache leakage as tests (module L68) without that example. Illustrative, no new number or citation; left as is.

### Evidence and neighbor check

- Module support: namespace layout, prefix-is-not-a-boundary, host-bound identity, read-only mounts, symlink traversal, backend authorization inside a sandbox, provenance/freshness/jurisdiction/consistency, the resource-limit list, stdout/stderr/exit status/committed effects, and the test list (network, disk exhaustion, oversized output, stale mounts, shared-cache leakage, kill mid-operation) all appear in `book/chapters/ch12-the-unix-philosophy-of-ai-systems/modules/ch12.03-mounts-namespaces-isolation.md`.
- No statistics or external citations.
- Bridges: from ch12.02 (fixed above); close points to ch12.04 (per-task workspace, lifecycle, secrets), matching its module.
- Code: the 13-line excerpt matches the mount loop in `book/examples/ch12.03-mounts-namespaces-isolation/namespace.go` (L82–92, plus a comment line); the demo table matches `go run .` output (wording condensed). `gofmt -l .` clean; `go vet .` and `go test .` pass.
- Diagram: `diagram-1.mmd` unchanged by Astra; PNG committed; image link is the absolute raw GitHub URL with caption; no mermaid block.
- Guidelines: 5 imperative, testable rules.
- Links all absolute. Title matches `thumbnail.html`/`thumbnail.png`.
- Miriah's notes: all three review notes sections empty (author OK to rewrite without notes).
- Length: ~1,450 words including code and table.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### Next step

Mark `ready`.
