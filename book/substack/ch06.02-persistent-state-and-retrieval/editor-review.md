## Editor Review — ch06.02-persistent-state-and-retrieval/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| persistent state / source of truth / read and write paths | L14 | L14: Here, persistent state means records kept outside a model call. A source of truth is the authoritative record for a fact; the read path selects it, and the write path changes it. | explained at introduction |
| access pattern | L20 | L20: An **access pattern** is a concrete operation the application must support, such as fetching a current preference by user ID or finding prior support cases related to a question. Those operations have different requireme | explained at introduction |
| derived index / candidate | L24 | L24: Authority is specific to a fact, rather than a property of every record in a store. A **derived index** is a searchable representation built from other records. A candidate is a possible match that still needs eligibilit | explained at introduction |
| proposed state change | L32 | L32: A **proposed state change** is information offered for persistence before the application accepts it. Model-generated summaries and extracted preferences belong in that category. They can merge identities, remove excepti | explained at introduction |
| projection | L36 | L36: Then name each derived representation: index, cache, summary, or projection. A **projection** is state computed from underlying records or events. Give it a version and a rebuild path. If an extraction bug produced bad p | explained at introduction |
| tenant | L48 | L48: A tenant is an organization or workspace boundary. The caller's permitted tenant and user scope are supplied by the application. Candidate generation applies that scope before producing candidates. The query then joins c | explained at introduction |
| state trajectory | L72 | L72: **A state trajectory** is the sequence of changes a record and its representations undergo. Testing that sequence catches failures that a single successful read cannot. | explained at introduction |
| companion example | L46 | L46: The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.02-persistent-state-and-retrieval) uses SQLite tables for canonical records and a deliberately stale candidate index. It | explained at introduction |

### Findings (ordered by severity)

1. [cohesion, resolved] Added early definitions of persistent state, source of truth, and read/write paths; introduced candidate and tenant before the query.
2. [argument] Excluding stale candidates can lower coverage. The draft explicitly states that freshness checks do not establish complete retrieval and names an authoritative fallback for tasks requiring it.
3. [evidence] SQLite fixture is not distributed consistency or complete authorization. The draft distinguishes source revalidation from current execution permission; retain that distinction.

### Evidence and neighbor check

Checked module, outline, memory ledger entry, and the same governed-evolving-memory source. The query is an authored illustration of lifecycle requirements, not an empirical result or vector-search implementation.

Builds on ch06.01’s fault model, then sets up user/session/workflow ownership in ch06.03.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
