## Editor Review — ch06.01-the-myth-of-model-memory/post.md (Phase 3)

### Verdict

**ship** — `post.md` passes the Phase 3 checklist. Reviewed 2026-11-29 after the Astra rewrite. The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py` on `post.md`; the raw candidate list is in `term-trace.txt`. The table below is the manual review.

| term | first use | explained at | status |
|---|---|---|---|
| parameters | L19 | L19 (bold definition) | explained at introduction |
| invocation context | L21 | L21 | explained at introduction |
| durable state | L23 | L23 | explained at introduction |
| provenance / effective time | L31 | L31 | explained at introduction |
| tenant | L31 | L31, before the example uses tenant scope | explained at introduction |
| derived search index | L33 | L33 | explained at introduction |
| invocation ID / trace fields | L41–L53 | L41 ("identifies the particular model call"); fields labelled as invented | explained at introduction |
| SQLite, companion example | L70 | L70 ("a local database") | explained at introduction |
| `scope`, `source_event`, `version` | L74 | L74, before the excerpt | explained at introduction |
| promotion rule (Guideline 4) | L116 | implied by L103 (event vs approved setting), not named | minor; reads as plain language |

Introduction order: what survives a call (parameters → invocation context → durable state) → the preference's data path (provenance, effective time, tenant, derived index) → trace and failure classification → code proving the store's part → model-use test → evidence vs authority → guidelines.

### Findings (ordered by severity)

1. [cohesion, minor, not blocking] "promotion rule" in Guideline 4 is the only term the body does not name. L103 supplies the idea (an event may support a proposed preference but is not an approved change). Optional: use "promote" once in L103.
2. [evidence, OK] The only citation (Orogat & Mansour, arXiv 2605.26252: ingestion, revision, forgetting, retrieval as state-level operations) appears in the module at L38–L41. No numbers, benchmarks, or product claims were added in the rewrite.
3. [argument, OK] The post keeps model misuse as a real fault class after correct context delivery, and makes the model-use test concrete with an explicit expected answer (current-request override). The trace table and the model-use evaluation are both labelled as proposed or hypothetical, not program output.
4. [code, OK] The 9-line excerpt matches `read()` in `book/examples/ch06.01-the-myth-of-model-memory/example.py` verbatim. Claims about tests (wrong-user, wrong-tenant, outdated writer, deletion) match `test_example.py`. The limits stated (no auth, index, backup, model, or crash durability) match the README.

### Neighbor check

Bridges from ch05.04 (tool traces as evidence about an execution) in one line without depending on it. Points to ch06.02 ("Your Search Index Is Not the Source of Truth"): stale indexes and deleted records. States the series and links it absolutely. No "as we saw in Chapter N".

### Checklist

- Front matter: title, subtitle, module, mood, scheduled. Body is 1,546 words (range 900–1,600).
- Diagram: absolute raw GitHub PNG link with italic caption; no Mermaid block; `diagram-1.mmd` and `diagram-1.png` tracked; unchanged by Astra.
- Code: excerpt ≤15 lines; example passes `py_compile`, `python3 -m unittest` (1 test, OK), and `python3 example.py`; post links to the folder.
- `## Guidelines`: 6 imperative, testable rules, each traceable to the body.
- Links: all absolute. Miriah's notes were empty in all three reviews (author approved the rewrite without notes).
- Astra wrote only `post.md`, `astra-summary.md` (plus the `astra-prompt.md` input). Thumbnail title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- Phase 3 fix: the example README now links to `post.md` instead of `draft.md`.
