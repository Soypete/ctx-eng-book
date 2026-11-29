## Editor Review — ch06.03-user-session-workflow-state/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| principal | L18 | L18: A **principal** is the authenticated person or service acting in the system. **User state** is retained information associated with that principal, such as preferences and account settings. It needs identity binding, acc | explained at introduction |
| user state | L18 | L18: A **principal** is the authenticated person or service acting in the system. **User state** is retained information associated with that principal, such as preferences and account settings. It needs identity binding, acc | explained at introduction |
| session state | L20 | L20: **Session state** supports a bounded interaction: selected tabs, recent messages, partial forms, and temporary references. Its expiration should be explicit. Some values can disappear harmlessly when the interaction ends | explained at introduction |
| workflow state / checkpoint | L22 | L22: **Workflow state** records the progress of one execution: validated inputs, approvals, attempted operations, confirmed effects, and remaining work. A **checkpoint** is a saved version of that progress from which the appl | explained at introduction |
| promotion | L36 | L36: Call that a **promotion**: a named operation that moves an observation into a representation with different authority or persistence. A promotion should retain its source and the rule that allowed it. It should also leav | explained at introduction |
| idempotency | L48 | L48: A workflow should have a stable execution ID. Its state should name the approved report version, operation identity, and confirmed result. **Idempotency** means repeated delivery of the same intended operation is handled | explained at introduction |
| compare-and-set | L52 | L52: A different failure happens when two workers read the same checkpoint and both try to advance it. **Compare-and-set** means accepting an update only if the stored version still matches the version the worker read. One wo | explained at introduction |
| host | L54 | L54: The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.03-user-session-workflow-state) isolates that second boundary. It has separate user, session, and workflow records, plus an  | explained at introduction |
| mutex | L71 | L71: This store is in memory, so the example does not prove crash durability. Its mutex, a lock that admits one updater at a time, makes the version check and update one indivisible operation within the process. Production st | explained at introduction |
| tenant | L79 | L79: Session isolation matters too. Bind the session to its principal and tenant, meaning the active organization or workspace. Switching workspaces should not carry a selected record into a new scope merely because the brows | explained at introduction |
| companion example | L54 | L54: The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.03-user-session-workflow-state) isolates that second boundary. It has separate user, session, and workflow records, plus an  | explained at introduction |

### Findings (ordered by severity)

1. [cohesion, resolved] Explained the mutex in ordinary words rather than assuming familiarity with the Go concurrency primitive.
2. [argument] The in-memory checkpoint example does not solve the opening crash case by itself. The text says durable atomic storage and remote reconciliation are needed, then identifies the narrower placement/version-invariant proof.
3. [flow] The comparison table makes ownership and lifetime concrete before promotion and recovery are introduced. Keep the table in Phase 2.

4. [diagram, resolved] Kept user preference retention separate from report approval; the visual no longer suggests that a user preference can authorize a report submission.

### Evidence and neighbor check

Checked module and outline. No external performance or vendor claims. Expense workflow and source promotion are faithful applications of the module; all IDs and operations in code are fictional.

Follows ch06.02 authoritative copies with owners and lifetimes. Ends at the ch07.01 source inventory rather than expanding into the later orchestration chapter.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
