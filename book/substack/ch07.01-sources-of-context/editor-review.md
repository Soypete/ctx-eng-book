## Editor Review — ch07.01-sources-of-context/post.md (Phase 3)

### Verdict

**ready**. Reviewed 2026-11-29 against the Astra rewrite (`post.md`) after the fixes below. The Phase 1 review of `draft.md` is superseded.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py` on `post.md`; the raw candidate list is in `term-trace.txt`. Manual review below. The opening scene uses plain language; every term of art is defined in the sentence that introduces it, before any section depends on it.

| term | first use | explained at | status |
|---|---|---|---|
| invocation context | L17 | L17 | explained at introduction |
| tool observation | L17 | L17 | explained at introduction |
| source contract | L27 | L27 | explained at introduction |
| tenant | L27 | L27 | explained at introduction (before the inventory table) |
| provenance | L27 | L27 | explained at introduction |
| effective time / retrieval time / freshness target | L29 | L29 | explained at introduction |
| schema | L44 | L44 | glossed in the same sentence |
| source adapter | L54 | L54 | explained at introduction |
| `fetch`, status labels | L56 | L56 | explained before the excerpt |
| `s.Required`, `r`, `decision` | L58 | L58 | explained before the excerpt |
| `stop`, `limited_answer`, `answer` | L58/L71 | L71 | explained right after the excerpt |
| projection | L87 | L87 | explained at introduction |

Introduction order: invented failure → invocation context → source contract (tenant, provenance, time) → inventory table → diagram → typed outcomes in code → per-source-type contracts → guidelines.

### Findings (ordered by severity)

1. [cohesion, resolved] Astra dropped the bridge from the previous post (state ownership and lifetimes). Restored it as one sentence in the third paragraph, linked to the series; it does not depend on the reader having read that post.
2. [internal reference, resolved] Two "the module" references leaked book framing to readers ("the module's bounded SQL lookup", "the module supplies no universal freshness tolerance"). Reworded to stand alone; the link to the source chapter remains.
3. [code match, resolved] The excerpt's first line is a comment that was not in `main.go`. Added the same comment to `book/examples/ch07.01-sources-of-context/main.go`, so the eight-line excerpt matches the file verbatim. gofmt, vet, and tests pass.
4. [voice, minor, not changed] The example section stacks several limitation caveats (what the example does not prove). They are accurate and the reviewers asked for that honesty, so they stay; a future trim is optional.

### Evidence and neighbor check

Checked against the module: tenant/user-filtered `LIMIT 5` query, database snapshot vs. cross-service consistency, timeouts not becoming empty arrays, contract tests and versioning, index derivation, projection versions, aggregate definition/window/cutoff, and the wrong-tenant/superseded/pagination/concurrency fixtures all appear in `ch07.01-sources-of-context.md`. No new numbers or citations. Miriah's notes sections in all three reviews are empty, so there were no notes to apply.

Bridges from ch06.03 (retained state) and points to ch07.02 (assembly pipeline with a record of how the input was built).

### Checklist

- Front matter (title, subtitle, module, mood, scheduled): present. Length: ~1,510 words.
- Diagram: `diagram-1.png` linked by raw GitHub URL with caption; no mermaid block; `.mmd` and PNG unchanged by Astra and already tracked.
- Code: 8-line excerpt matches `book/examples/ch07.01-sources-of-context/main.go`; post links to the folder.
- `## Guidelines`: six imperative, testable rules.
- All links absolute. `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- Thumbnail title matches `post.md`; no re-render needed.
