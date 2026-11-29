## Editor Review — ch05.03-tool-selection-routing-validation/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| tool | L12 | L12: In the previous post in my [context engineering series](https://substack.com/@soypetetech), “5 Tests Every Tool Needs Before an Agent Can Call It,” the boundary was an individual tool. A **tool** is an application operat | explained at introduction |
| agent | L18 | L18: An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **host** is the application code that controls what actually executes. **Routing** is the decision about which operation | explained at introduction |
| host | L18 | L18: An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **host** is the application code that controls what actually executes. **Routing** is the decision about which operation | explained at introduction |
| routing | L18 | L18: An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **host** is the application code that controls what actually executes. **Routing** is the decision about which operation | explained at introduction |
| state machine | L22 | L22: I want a **state machine** here: named states with allowed transitions enforced by software. That can be a small switch statement. It does not require a new orchestration platform or a diagram with enough boxes to qualif | explained at introduction |
| terminal state | L32 | L32: A terminal state ends automatic execution for this workflow. | explained at introduction |
| idempotency key | L34 | L34: An **idempotency key** identifies one intended operation so repeated requests can resolve to the same effect. Its behavior depends on the receiving service's contract. The host should retain the key with the approved ope | explained at introduction |
| provenance | L74 | L74: Each transition should receive the fields it needs: the resolved recipient, approved amount, operation identity, or authoritative receipt. **Provenance** is the record of where a value came from. Preserve that record so  | explained at introduction |
| companion example | L46 | L46: The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.03-tool-selection-routing-validation) starts after identity, amount, and permission have been checked. It uses fake transfer | explained at introduction |

### Findings (ordered by severity)

1. [argument, resolved] A diagram with bounded reconciliation needs a matching code limit. Added an unknown-transfer attempt budget and a test that routes exhausted attempts to reconciliation_required. Notification failures remain a separate retry path.
2. [cohesion, resolved] Added a plain explanation of terminal states before the guidelines depend on them.
3. [evidence] Transfer and notification fixtures prove routing properties only. The draft explicitly excludes durable recovery, real payment integrations, and atomic cross-service commits; retain these limits in Phase 2.

### Evidence and neighbor check

Checked module and outline: identity, approval, typed transitions, idempotency, unknown outcomes, notification separation, and explicit completion. No benchmark figures or prospective safety-paper results are introduced.

Picks up the author-confirmed ch05.02 title and individual-tool tests, then moves to sequence recovery. Ends at ch05.04 trace analysis.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
