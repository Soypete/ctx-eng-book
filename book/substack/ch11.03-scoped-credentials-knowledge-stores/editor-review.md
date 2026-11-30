## Editor Review — ch11.03-scoped-credentials-knowledge-stores/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 editor pass, 2026-11-29. Four cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. A cold-read subagent was not available in this run; the trace below is a manual read plus `term_trace.py` (raw output in `term-trace.txt`).

### Concept trace

Line numbers refer to `draft.md` (front matter is L1–6). Draft body is ~1,500 words.

| term | first use | explained at | status |
|---|---|---|---|
| bearer token / 401 (hook) | L8 | common engineering vocabulary | fine |
| context engineering | L12 (series name) | L18 | used as a series name before the definition; acceptable |
| credential | L10 | L16 | explained at introduction of the section that depends on it |
| agent | title, L16 | L16 | explained |
| host | L16 | L16 | explained |
| credential broker | L26 | L26 | explained |
| "knowledge store" (rejected name) | L26 | L26 | explained, and why it is wrong |
| actor / task / purpose | L31 | L31 (in-line list) | explained in context |
| policy | L32 | L32 (fixed) | fixed: was used without saying what it is |
| fail closed | L32 | L32 ("nothing runs, and the decision is audited") | explained |
| handle | L33 | L33 | explained |
| audience | L33 | L33 | explained |
| grant | L33 | L33 (fixed) | fixed: was used at L41/L47 without definition |
| executor | L34 | L34 | explained |
| resource server | L34 | L34 | explained |
| sidecar | L41 | L41 (fixed: "a sidecar process running next to the executor") | fixed |
| companion Go example, `g`, `h` | L45–47 | L45–47 | explained |
| replay | L69 | L69 (fixed) | fixed: was used without definition |
| self-contained credential / introspection | L75 | L75 | explained |
| reference token | L77 | L77 | explained |
| delegation / attenuation | L81 | L81 | explained |
| workload attestation | L81 | L81 | explained |

Introduction order: credential → agent/host → context engineering → credential broker (and why not "knowledge store") → policy → handle/audience/grant → executor/resource server → diagram → code (redemption checks) → replay → self-contained vs reference tokens → delegation/attenuation → operating the broker → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L32: "policy" decided the call with no explanation of what it was. Now "the rules from your authorization model."
2. [cohesion, fixed] L41/L47: "grant" appeared before it was introduced. L33 now names the grant as the broker's record of the authority behind a handle.
3. [cohesion, fixed] L69: "replay" used without definition. Now "someone reusing a captured credential."
4. [cohesion, fixed] L41: "sidecar" was jargon; now "a sidecar process running next to the executor."
5. [evidence, note] The hook (token leaked through an error summary) is explicitly invented. All mechanisms — handles, audience/task binding, reference vs self-contained validation, short-lifetime tradeoff, atomic single use on the resource server, attenuation, attestation as optional and not proof of intent, logging hashes not tokens, fail-closed, the test and metric lists — come from the module. No numbers or citations added.
6. [argument, note] L69: the example enforces single use in the broker; the post and the example README both state that production single use must be enforced atomically by the resource server, matching the module. Keep this caveat through the rewrite.

### Neighbor check

- From: ch11.02 (RBAC, ABAC, delegation, capabilities). Its draft did not exist at the time of this pass; the bridge (L12) was written from the ch11.02 module and outline and quotes its closing design rule ("the model sees an interface and a scoped result, never the authority material"). The hook does not reuse ch11.02's framing. Re-check the bridge once the ch11.02 draft/post exists.
- To: ch11.04 (retrieval and execution boundaries). L103 points to "a credential good enough to retrieve evidence should not automatically be good enough to change anything," which is the module's own closing line and ch11.04's argument.

### Code

The 14-line excerpt matches `Redeem` in `book/examples/ch11.03-scoped-credentials-knowledge-stores/broker.go` verbatim. `gofmt -l .` clean, `go vet .`, `go test -race .`, and `go run .` pass. Every test claim in L67 has a corresponding test in `broker_test.go`.

### What's working

- One argument from hook to close: the model proposes operations; a broker outside the model holds and narrows authority.
- The "knowledge store" naming trap is kept as a short, opinionated aside instead of a section.
- Diagram caption names the one thing to notice (the model is never on the credential path).
- Seven imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5).
