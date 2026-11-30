## Editor Review — ch11.02-rbac-abac-capability-based-access/post.md (Post mode)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-30. One cohesion finding fixed in `post.md` in place; no open cohesion, argument, or evidence findings. The Phase 1 review of `draft.md` (2026-11-29, seven fixes) is superseded by this one. Trace is manual plus `term_trace.py` (raw output in `term-trace.txt`, regenerated on `post.md`).

### Concept trace

Line numbers refer to `post.md` (front matter included).

| term | first use | explained at | status |
|---|---|---|---|
| OAuth | L9 (hook) | L11 (delegation framework, RFC 6749 link) | ok: named in the hook, defined in the next paragraph |
| access token, scope, `reports.read` | L9 / L11 | L11 | ok |
| Acme / Globex | L13 | L13 ("Globex is a different customer") | ok |
| least privilege | L17 | L17 | ok: title claim defined before the first section |
| agent | L21 | L21 | ok |
| RBAC, ABAC | L25–26 | L25–26 | ok (relationship policy dropped by Astra; not needed) |
| capability, grant | L27 | L27 | ok |
| enforcement point | L29 | L29 | ok |
| host, broker | L37 | L37 | ok: both defined before the numbered flow and the code section |
| OpenID Connect, ID token | L59 | L59 | ok |
| audience | L63 | L63 | ok |
| reference / self-contained token | L65 | L65 | ok; "reference token" reused at L71 after definition |
| `case`/`default`, `ErrDenied` | L73 / L96 | in context | ok |

Introduction order: OAuth/access token/scope (hook) → least privilege → agent → RBAC/ABAC/capability/grant → enforcement point → host/broker → verified-task flow → diagram → attribute provenance → OIDC/ID token → audience → token kinds → code → limits → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L92 says moving the lookup "introduces the latency and availability dependency discussed above," but L65 only said "a lookup dependency." L65 now reads "a lookup dependency that adds latency and availability risk" (module: "Reference tokens ... add availability and latency dependencies").

### Evidence and neighbor check

- Module support: RBAC/ABAC/capability definitions and "unforgeable reference"; scopes not expressing row/field/purpose constraints; short expiry not replacing revocation or audience validation; OIDC ID token vs access token; issuer/freshness/semantics of user claims; self-contained vs reference token tradeoffs; model never handles credentials; test list (substitution, wrong audience, stale claims, role change, task widening, revocation). All in the module. No new numbers; the hook scenario is labeled invented.
- Bridges: the opening stands alone; it continues ch11.01 ("Grant the Task, Not the Assistant", which closes by promising a comparison of authorization mechanisms) without depending on it. The close points to ch11.03 (the broker keeping credentials out of the model's context), matching the schedule.
- Code: 14-line excerpt matches `book/examples/ch11.02-rbac-abac-capability-based-access/main.go` verbatim; `gofmt -l .` clean, `go vet .`, `go test .`, `go run .` pass.
- Length: ~1,475 words, within 900–1,600. No ```mermaid block; diagram is an absolute raw GitHub URL with a caption; `diagram-1.mmd` and `diagram-1.png` exist (diagram unchanged by Astra).
- Miriah's notes: all three review sections empty (author OK'd the rewrite without notes).

### What's working

- One argument from hook to close: "uses OAuth" starts the review; a grant derived outside the model and checked at the resource finishes it.
- Astra added the "what does the grant add" paragraph, which answers the obvious objection that the tenant check alone catches the hook.
- Honest limits paragraph: the example tests enforcement after verification, not task verification.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`.
