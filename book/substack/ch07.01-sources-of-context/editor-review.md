## Editor Review — ch07.01-sources-of-context/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| invocation context | L18 | L18: **Invocation context** is the bounded input supplied to one model call. It can include the user request, application policy, workflow progress, database results, documents, and tool observations. A **tool observation** i | explained at introduction |
| tool observation | L18 | L18: **Invocation context** is the bounded input supplied to one model call. It can include the user request, application policy, workflow progress, database results, documents, and tool observations. A **tool observation** i | explained at introduction |
| source contract | L28 | L28: A **source contract** states what a contributor can support and the conditions under which the application may use it. A tenant is the active organization or workspace boundary. For an order-status task, I would write a  | explained at introduction |
| tenant | L28 | L28: A **source contract** states what a contributor can support and the conditions under which the application may use it. A tenant is the active organization or workspace boundary. For an order-status task, I would write a  | explained at introduction |
| provenance | L39 | L39: Each inventory row also needs temporal meaning and a budget. **Provenance** identifies the source record and transformations behind the supplied value. **Effective time** tells us when the source says a value applies; re | explained at introduction |
| effective time | L39 | L39: Each inventory row also needs temporal meaning and a budget. **Provenance** identifies the source record and transformations behind the supplied value. **Effective time** tells us when the source says a value applies; re | explained at introduction |
| source adapter | L49 | L49: The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.01-sources-of-context) wraps fake source adapters, meaning functions that fetch and validate a source's response. It uses in | explained at introduction |
| projection | L80 | L80: Event streams describe changes under particular ordering and delivery guarantees. A **projection** computes a current view from those events. If you need current shipment state, define how duplicate, late, or replayed ev | explained at introduction |
| companion example | L49 | L49: The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.01-sources-of-context) wraps fake source adapters, meaning functions that fetch and validate a source's response. It uses in | explained at introduction |

### Findings (ordered by severity)

1. [cohesion, resolved] Moved tenant definition before the source-inventory table. Defined adapters before introducing the wrapper.
2. [argument] Empty means no matching records within a successful scoped query, not a universal absence claim. The draft states this immediately after the snippet.
3. [evidence] The example does not enforce real deadlines or freshness. Those adapter-level obligations are named separately from the tested result classification.

### Evidence and neighbor check

Checked module, outline, and ch07.02 neighbor. The source distinctions and failure vocabulary are architectural claims from the module, not product endorsements; no numerical research claims are added.

Moves from ch06.03 state placement into the source contract. The close points to ch07.02’s assembly pipeline and machine-readable assembly record, without requiring the reader to know either chapter.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
