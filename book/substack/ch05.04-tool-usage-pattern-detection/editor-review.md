## Editor Review — ch05.04-tool-usage-pattern-detection/post.md

### Verdict

**ready** — Phase 3 editor pass on the Astra rewrite, 2026-11-29. No cohesion or evidence findings block publication.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py` on `post.md`; raw output is in `term-trace.txt`. Every term of art is explained in the sentence that introduces it, before it is used operationally.

| term | first introduction | explanation | status |
|---|---|---|---|
| tool / agent | L17 | operation exposed by an application; model that proposes such operations in a loop | explained at introduction |
| trace / run | L17 | records one task attempt (run): proposals, checks, executions, results, ending | explained at introduction |
| trajectory | L19 | the ordered states, decisions, and results of a trace | explained at introduction |
| proposal / validation / authorization / execution | L21 | each stage defined in one sentence | explained at introduction |
| contract version / task slice | L27 | interface + behavior the caller received; comparable runs under one version | explained at introduction |
| denominator / eligible runs | L29 | eligible-run count, including zero-call runs; active/unknown excluded and reported | explained at introduction |
| observation cutoff | L31 | fixed point for the comparison; event time vs arrival time | explained at introduction |
| companion example / SQLite | L43 | runnable Python program, local database, invented events | explained at introduction |
| `LAG`, `LEFT JOIN`, `COALESCE` | L45, L66 | each explained in prose next to the excerpt | explained at introduction |
| clarification state | L76 | a state where the user chooses among stable candidates | explained at introduction |

### Findings (ordered by severity)

1. [cohesion, ok] Standalone: no chapter references; the bridge from the previous post (committed transfer vs failed notification, ch05.03) and to the next (memory, ch06.01) both match those posts.
2. [evidence, ok] No new numbers or citations. The opening failure is labeled invented. The TwiCal analogy from the draft was dropped, so no source is cited. Prescriptions (observation cutoff, deduplication, rollback condition, reviewed identity labels) are framed as "I would" engineering practice and extend the module's event-identity/timestamp, matched-baseline, and rollback-condition requirements.
3. [code, ok] The 14-line SQL excerpt matches `QUERY` in `book/examples/ch05.04-tool-usage-pattern-detection/example.py` verbatim; `py_compile` and `unittest` pass; the post's claims about what the tests check (run boundaries, version separation, zero-call denominator, sequence vs insertion order) match `test_example.py`.
4. [mechanical, fixed] The example README linked `draft.md`; it now links `post.md`.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled): present.
- Length: 1,419 words (900–1,600).
- Diagram: `diagram-1.png` as an absolute raw GitHub image with caption; no mermaid block; `.mmd` and PNG unchanged by Astra.
- Code: excerpt ≤15 lines, matches the example, links to the folder.
- Guidelines: 6 imperative rules, each traceable to a section of the post.
- Links: all absolute.
- Miriah's notes: all three sections empty; nothing to apply.
- Astra changed only `post.md`, `astra-summary.md` (plus `astra-prompt.md` from Phase 2).
- Thumbnail title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` produces a non-empty body.
