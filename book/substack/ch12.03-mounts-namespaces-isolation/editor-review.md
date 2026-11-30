## Editor Review — ch12.03-mounts-namespaces-isolation/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Five cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. A cold-read subagent was not available in this run; the trace below is a manual read plus `term_trace.py`.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `draft.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| tenant (Acme, Globex) | L8 | L8 by example ("a customer called Acme"), L16 defined | ok |
| host | L8 (was "The host checks") | L16 | **fixed**: L8 now says "the code around the model"; "host" first appears at L16 with its definition |
| context engineering / context | L12 | L12 | explained at introduction |
| agent | L16 | L16 | explained at introduction |
| namespace | L18 | L18 | explained at introduction |
| mount, mount table | L27 | L27 | explained at introduction |
| traversal, sibling prefix, symlink | L33–35 | L33–35, each with a concrete path | explained at introduction |
| resolver | L43 | L43 ("the host code that turns a model-visible path into a real file") | explained at introduction |
| sandbox | L45 (was first in the L47 caption) | L45 | **fixed**: defined in the paragraph before the diagram |
| backend / backend authorization | L45 (was first in the L47 caption) | L45 ("the database or service that owns the data"), L57 | **fixed**: defined before the diagram |
| OS filesystem and user namespaces | L53 | L53 | **fixed** (two meanings of "namespace"): L53 now says these are the operating system's own namespaces, a lower-level cousin of the post's namespace |
| `os.Root` | L77 (was first in the code comment, explained after the code) | L77 | **fixed**: explanation moved above the excerpt |
| companion example, `ns`, `p` | L63, L77 | L63, L77 | explained at introduction |
| noisy-neighbor impact | L105 | L105 | **fixed**: parenthetical added |
| `fork`/`exec` | L105 | not explained | ok: common UNIX vocabulary for this audience, and the sentence only uses it as a contrast |

Introduction order: failure (prefix check leaks) → series + bridge → agent/host/tenant → namespace → mount/mount table → three ways a prefix fails → host-bound tenant → resolver → sandbox/backend → diagram → real isolation mechanisms → backend authorization + resource limits → demo output → code → limits of the example → testing and measurement → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L8: "The host" appeared in the hook before L16 defined it. Reworded to "the code around the model."
2. [cohesion, fixed] L47: the diagram caption relied on "sandbox" and "backend authorization," which were explained only at L51–57. L45 now introduces both before the image.
3. [cohesion, fixed] L53: "filesystem and user namespaces" reused the word the post had just defined for something different. The sentence now names them as the operating system's namespaces and relates them to the post's term.
4. [cohesion, fixed] L77/L94: `os.Root` appeared in the code comment before it was explained. The explanation now precedes the excerpt.
5. [voice/evidence, fixed] L10: "I have seen versions of it in more than one … diagram" was an unsupported first-hand claim not in the module. Reworded to "it is easy to draw into a … diagram."
6. [cohesion, fixed] L45 and L57: two "the module this post comes from / from the module" references leaked the book's working context; removed.
7. [evidence, note] The demo table and the code excerpt come from the companion example, not the module. They add no numbers or citations; all tenants and data are invented, and L99 states the example is path resolution only.

### Evidence and neighbor check

- Module support: the lexicon/semantics/pragmatics namespace layout (`/task/`, `/evidence/`, `/tools/`, `/scratch/`), "a string prefix such as `/tenant/acme` is not a security boundary," binding tenant and task identity outside model control, the list of isolation mechanisms, denying undeclared network destinations, read-only mounts, symlink and alternate-path traversal, backend authorization inside a sandbox, the resource-limit list, the `fork`/`exec` caveat, and the test and measurement lists all appear in `book/chapters/ch12-the-unix-philosophy-of-ai-systems/modules/ch12.03-mounts-namespaces-isolation.md`. The `/output/` mount was dropped for length.
- No statistics or external citations in the post.
- Bridges: the previous post (ch12.02, typed envelopes and "mounted context as a view") had no draft yet; the bridge at L12 was written from its outline and module and does not reuse its hook. The close points to ch12.04 (per-task workspace, lifecycle, handles rather than secrets), which matches that module's outline.
- Code: the 15-line excerpt matches `resolve` in `book/examples/ch12.03-mounts-namespaces-isolation/namespace.go` line for line; the demo table matches `go run .` output (columns narrowed). `gofmt -l .` is clean; `go vet .` and `go test .` pass on Go 1.27rc3 (go.mod requires 1.25 for `os.Root.WriteFile`).
- Length: about 1,440 words of prose, about 1,640 including code and the output table.

### What's working

- The hook is the bug itself: a concrete path a reader can test in their head.
- One argument held throughout: a namespace names the view; only named, tested layers enforce it.
- The demo table makes all three failure modes of the prefix check visible next to the fix.
- The example's limits are stated plainly, so the post doesn't oversell path resolution as isolation.
- Seven imperative guidelines, each with a test, each traceable to a section.

### Next step

Run the three persona reviews on `draft.md`.
