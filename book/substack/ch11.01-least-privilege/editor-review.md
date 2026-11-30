## Editor Review — ch11.01-least-privilege/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. Six cohesion findings were fixed in the draft (below), and none are still open. Line numbers refer to `draft.md` after the fixes. Raw candidate terms from `.claude/skills/editor/scripts/term_trace.py` are in `term-trace.txt`. No cold-read subagent was available in this run, so the trace below is a manual read plus the script.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| support assistant / service account | L8 / L10 | L8 scenario; L18 splits "the assistant" into model, tool, host | ok (common vocabulary, decomposed at L18) |
| provenance coverage / lineage | L12 | L12, same sentence | explained at introduction |
| least privilege | L14 | L14, same sentence | fixed (was used at L14 before any definition) |
| model, tool, host | L18 | L18 | explained at introduction |
| blast radius | L22 | L22 | explained at introduction |
| prompt injection | L22 | L22 parenthetical | explained at introduction |
| confused deputy | L22 | L22 | explained at introduction |
| agent | L24 | L24 | fixed (was "autonomous agents," never defined) |
| grant | L24 | L24 parenthetical | fixed (L22 used "the grant" before L24; L22 now says "authority") |
| principal / resource / action / temporal-quantitative scope | L30–33 | L30–33 | explained at introduction |
| tenant | L31 | L31 | explained at introduction |
| task-scoped authority envelope | L35 | L35 | explained at introduction |
| policy / purpose | L35 | L35 ("Policy says what a purpose may do") | explained at introduction |
| enforcement point | L41 (diagram caption) | L45 | ok: the diagram node names it and L45 defines it in the next paragraph |
| companion example, `Derive`, `Authorize`, `e`, `r`, `reason` | L49–65 | L49 describes Derive/Authorize; excerpt comment states where it runs | explained in context |
| support lead | L68 | L68, tied back to "the person the task runs for" | fixed (was introduced without a tie to the hook) |
| RBAC, ABAC, capabilities | L74 | L74 (expanded acronyms; capabilities defined) | explained at introduction |
| bearer token | L76 | not explained | ok for the audience |
| OAuth, OpenID Connect | L95 | not explained | ok: next-post pointer only |

Introduction order: scenario → bridge (provenance) → least privilege → model/tool/host → blast radius, prompt injection, confused deputy → agent, grant → four scopes, tenant → envelope, policy → diagram → enforcement point → code → mechanisms (RBAC/ABAC/capabilities) → read vs act → tests and metrics → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L14: "least privilege" carried the argument before being defined. L14 now defines it as the authority a task needs, for only as long as it needs it, enforced outside the model.
2. [cohesion, fixed] L8/L18: "assistant" in the hook and "model" from L18 on read as two names for one thing. L18 now says "the assistant" is really three parts (model, tool, host).
3. [cohesion, fixed] L45/L90: "tool host" collided with "host" (the application code around the model). Both now say "the host" or "the service behind the tool."
4. [cohesion, fixed] L22/L24: "the grant" appeared before "grant" was introduced. L22 now says "authority," and L24 defines grant.
5. [cohesion, fixed] L24: "autonomous agents" was never explained. It now has a one-clause definition.
6. [cohesion, fixed] L68: "the support lead" appeared out of nowhere. It is now tied to the hook's "person it was working for."
7. [evidence, note] No numbers or citations. Every claim traces to the module: four scopes, grants derived outside the model, enforcement at the resource or proxy, capabilities not being the only mechanism, broad bearer tokens, separate read and act grants, the refund example, and the test and metric list. The hook scenario is labeled invented.
8. [voice, minor] L20 and L70 both scope limits ("I want to be careful", "What the example does not do"). They are different limits (the claim vs the code), so this is not a repeated hedge. Leave as is unless the personas flag it.

### Neighbor check

- Previous (ch10.05, provenance coverage metrics): no draft existed at review time, so the bridge was written from its outline. L12 summarizes it in one sentence and does not reuse its framing (evidence contracts and release gates). No repeated hook.
- Next (ch11.02, RBAC, ABAC, delegation, and capabilities): L95 points to comparing RBAC, ABAC, OAuth delegation, and capabilities, and to OIDC being mistaken for authorization. This matches the ch11.02 outline.
- Series: L12 names the series and the post number (50).

### Code check

The 14-line excerpt (L52–65) matches `Authorize` in `book/examples/ch11.01-least-privilege/envelope.go`, plus a comment. `gofmt -l .` is clean, and `go vet .`, `go test .` (6 tests and 3 subtests), and `go run .` all pass.

### What's working

- One argument from hook to close: authority is a bounded input that the host derives and enforces, and least privilege limits blast radius rather than fixing reliability.
- The diagram caption ("the model's arrow points at the enforcement point, never at the envelope") makes the "model can't mint authority" claim visible.
- Six testable guidelines, each traceable to a section.
- Honest scope: the post does not claim that permissions cause noisy context, and it notes what the example omits.

### Next step

Persona reviews (Phase 1 step 5).
