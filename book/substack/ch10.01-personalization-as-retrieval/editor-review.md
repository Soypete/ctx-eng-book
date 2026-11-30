## Editor Review — ch10.01-personalization-as-retrieval/post.md (Post mode)

### Verdict

**ship**. Phase 3 pass on Astra's `post.md`, 2026-11-29. Two cohesion findings (a missing bridge from the previous post and one internal reference) were fixed in place. No open cohesion, argument, or evidence findings remain. The earlier Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

I ran `.claude/skills/editor/scripts/term_trace.py post.md` and then read the post top to bottom. Line numbers refer to the current `post.md`. No cold-read subagent was run in this pass.

| term | first use | explained at | status |
|---|---|---|---|
| tenant | L11 | L11 ("one customer organization's slice of a shared system") | explained at introduction |
| tool call | L13 | L13 | explained at introduction |
| guardrail (bridge) | L15 | L15 ("a check at a named boundary") | fixed: bridge added |
| memory (as a feature) | L15 | L15 | explained at introduction |
| personalization | L19 | L19 | explained at introduction |
| retrieval / context | L21 | L21 | explained at introduction |
| agent / host | L31 | L31 | explained at introduction; host is used consistently |
| envelope | L33 | L33 | explained at introduction |
| principal / actor | L33 | L33 | explained at introduction |
| companion example, `Session`, `Task`, `ToolArgs` | L35 | L35 | explained at introduction; labeled in-memory, invented data |
| `PolicyVersion`, `resolve_support_case` | L54 | L54 | explained right after the code |
| authorization decision | L62 | L62 | explained at introduction |
| retrieval adapter | L64 | L64 | explained before the diagram uses it |
| subject | L64 | L64 ("the person the fact describes") | explained at introduction |
| `Tenant`, `Subject`, `Explicit`, `Purposes`, `SupersededBy`, `ExpiresAt` | L74 | L72–74 (the data contract) | explained in context |
| derived context / summary | L80 | L78–80 | explained at introduction |
| decision record | L90 | L90 | explained at introduction |

Introduction order: tenant → tool call → bridge (guardrail) → personalization → retrieval/context → agent/host → envelope → principal/actor → code → authorization decision → retrieval adapter → diagram → data contract → derived context → decision record → tests → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L15: Astra dropped the bridge from the previous post (ch10.00, "Every Guardrail Needs an Address"). L15 now opens with one sentence naming the series and the guardrail-at-a-named-boundary argument, without depending on the reader having seen it.
2. [cohesion, fixed] L84: "The module's requirement" leaked the author's working context. It now reads "The requirement".
3. [evidence, note] Every substantive claim traces to the module: personalization as a data-access decision, memory not being an authorization model, the envelope derived from authenticated state and task policy, decision separated from enforcement at every boundary, the address versus inferred household example, recording purpose and policy version, minimizing fields and expiring context artifacts, derived state not escaping source restrictions, and tests for cross-tenant identity, purpose mismatch, changed consent, revoked access, and cached results after logout. The post has no numbers and no external citations. The opening failure is labeled as invented.
4. [voice, minor] L35, L56, L58, L70, L74, L84: scope caveats about the example recur in most sections ("not a complete resource-scope policy engine", "a teaching implementation", "I would not claim"). Each is accurate and the honesty is useful, but together they read as a hedging stack. Optional author trim; not a blocker.
5. [altitude, note] L38–52: the 14-line excerpt is `NewEnvelope` verbatim from `book/examples/ch10.01-personalization-as-retrieval/main.go` (L46–59). gofmt is clean; `go vet` and `go test` pass.

### Neighbor check

- Series: L15 and L104 name the context engineering series; L104 links to it.
- Bridge in: L15, from ch10.00's argument; the hook (support assistant leaking an address) does not repeat ch10.00's example.
- Bridge out: L104 points to applying the contract across different stores, which matches ch10.02 ("Authorize Before You Rank").

### What's working

- One argument from hook to close: a prompt cannot do authorization; an envelope built from trusted state plus enforcement at the adapter can.
- The tests cover both halves of the opening bug (model-supplied user ID, same ID in another tenant), plus purpose, supersession, expiry, and consent.
- Seven imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`; optionally trim the repeated example caveats (finding 4) by hand.
