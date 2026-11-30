## Editor Review — ch10.01-personalization-as-retrieval/draft.md (Post mode)

### Verdict

**ship** (for persona review). Five cohesion findings were fixed in the draft. No open cohesion, argument, or evidence findings remain. Phase 1 pass, 2026-11-29.

### Concept trace

I ran `.claude/skills/editor/scripts/term_trace.py draft.md`. The raw candidates are in `term-trace.txt`, which was generated before the fixes, so its line numbers are approximate. The table below adds a manual top-to-bottom read. Line numbers refer to the current `draft.md`.

No cold-read subagent was available in this run. The persona reviews in step 5 are the first readers who see only the draft.

| term | first use | explained at | status |
|---|---|---|---|
| tenant | L8 | L8 ("one customer organization's slice of a shared system") | explained at introduction |
| tool call | L10 | L10 | fixed (was used at L10, but only implied at L30) |
| memory (as a feature) | L14 | L14 | explained at introduction |
| personalization | L18 | L18 | explained at introduction |
| retrieval / context | L20 | L20 | explained at introduction |
| Lexicon / Semantics / Pragmatics | L24 | L24 | explained at introduction; now says "whose data it is" instead of the bare word "subject" |
| agent / host | L30 | L30 | explained at introduction |
| envelope | L32 | L32, with the JSON right after it | explained at introduction |
| principal / actor / purpose | L36–39 (JSON) | L46 | explained right after the example; acceptable |
| authorization decision | L52 | L52 | explained at introduction |
| retrieval adapter | L54 (L56 caption, L60) | L54 | fixed (was used in the caption and the ABAC paragraph without a definition) |
| ABAC | L60 | L60 | explained at introduction |
| policy version | L68 | L68 ("the policy version that allowed it"); the decision record at L90 | explained in context |
| companion example, `f`, `env`, `s.Revoked` | L72 | L72 | explained at introduction |
| decision record | L90 | L90 | explained at introduction |

Introduction order: tenant → tool call → personalization → retrieval/context → Lexicon/Semantics/Pragmatics → agent/host → envelope → principal/actor/purpose → authorization decision → retrieval adapter → diagram → ABAC → purpose limits on use → code → decision record → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L10: "tool call" was the mechanism of the opening failure, but it wasn't explained, and "agent" only arrives at L30. L10 now defines it in one clause.
2. [cohesion, fixed] L54/L56/L60: "retrieval adapter" or "adapter" appeared in the diagram caption and the ABAC paragraph without a definition. L54 now says an adapter is the code behind each door that turns a request into a query against that one store.
3. [cohesion, fixed] L10/L30/L90: the hook (a cross-tenant leak) and the host section (the model chooses the user) described two different failures. The hook now names both causes: the user ID came from the tool call, and tenant was never checked. L30 and L90 now point back to both halves, and the tests cover both.
4. [cohesion, fixed] L66: "support agent" could mean a human or the defined term *agent*. It now reads "support workflow".
5. [cohesion, fixed] L24: "subject" was used as a term of art before anything explained it. It now reads "whose data it is". The code excerpt's `f.Subject` is clear in context.
6. [evidence, note] Every substantive claim traces to the module: an envelope built from authenticated state rather than model arguments; decision separated from enforcement at every boundary; ABAC's costs and its alternatives; consent, purpose, and retention limits; the address and household-inference example; recording purpose and policy version; tests for cross-tenant access, purpose mismatch, revoked consent, and caches after logout. The post has no numbers and no citations. The opening failure is labeled as invented. "ABAC is recommended a lot" is the author's framing, not a sourced claim.
7. [altitude, note] L74–87: the 13-line excerpt is the `deny` switch from `book/examples/ch10.01-personalization-as-retrieval/main.go`, without its expiry case and final return. The prose says it is "abridged" and that "the full adapter also checks expiry". gofmt is clean, and `go vet .`, `go test .`, and `go run .` all pass.
8. [voice, note] The module's internal "curriculum" asset (`Three_Kinds_of_Memory.py`) and its Mermaid were left out of the post, because they are the author's working context. The post uses a simpler diagram focused on the envelope.

### Neighbor check

- Series: L12 names the context engineering series and links to it.
- Bridge in: L12 picks up the previous post's argument (ch10.00: a guardrail is an enforceable check at a named boundary) in one sentence, and the post doesn't depend on having read it. The ch10.00 draft did not exist when this pass ran, so the bridge comes from its outline. The hook (a support assistant leaking an address) doesn't repeat ch10.00's expense-action example. Recheck the wording once that post's title is settled.
- Bridge out: L92 and L104 point to ch10.02 (scoped hydration across several stores: caches, indexes, and service credentials as side doors), which matches its outline.

### What's working

- One argument runs from the hook to the close: a prompt can't do authorization; the envelope plus enforcement in the adapter can.
- The code tests exactly the two halves of the opening failure, plus purpose, consent, supersession, and expiry.
- The post is honest about scope (one store, in memory), and that limit leads straight into the next post.
- Seven imperative guidelines, each with a test and each traceable to a section.

### Next step

Run the persona reviews (step 5) against `draft.md`.
