## Editor Review — ch11.02-rbac-abac-capability-based-access/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion findings were fixed in `draft.md` in place (below); no open cohesion, argument, or evidence findings. No cold-read subagent was available in this run; the trace below is manual plus `term_trace.py` (raw output in `term-trace.txt`).

### Concept trace

Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| OAuth / access token | L8 / L10 | L10 ("the credential an app gets when a user delegates access to it"), L33 in full | fixed (was used in the hook, explained at L33) |
| scope | L10 | L10 in context (`reports.read`), L33 ("a string describing what the token may do") | ok |
| Acme / Globex | L10 | L10 ("Globex is a different customer") | fixed (Globex was implied only as "another customer") |
| least privilege | L12 | L16 | ok: title claim, defined at the start of the first section |
| RBAC, ABAC, relationship policy, capability | L18–21 | L18–21 | explained at introduction |
| agent | L23 | L23 | explained at introduction |
| grant | L25 | L25 ("authority handed to one caller for one operation") | fixed (was "delegated grant" with no gloss) |
| enforcement point | L25 | L25 | explained at introduction |
| client, resource server | L33 | L33 | ok ("report server" in the hook is plain English) |
| audience | L37 | L37 | fixed (was "audience restriction" one sentence before audience was defined) |
| resource indicators, token exchange, proof-of-possession | L37 | not explained | fixed: proof-of-possession cut; the other two framed as named "OAuth extensions," not concepts the argument depends on |
| host, broker | L39 | L39 | fixed (was "a trusted host, broker, or proxy" with no definitions, then "broker" used in the code section) |
| OpenID Connect, ID token | L43 | L43 | explained at introduction |
| self-contained / reference / bearer token | L51 | L51 | explained at introduction |
| sender-constrained | L51 | L51 ("bind a token to the client it was issued to") | fixed (was unexplained) |
| JWT | L53 | L53 ("JSON Web Token", a format) | fixed (acronym was unexpanded) |
| companion example, `ReportServer`, `Broker`, `grants` | L57 | L57 | explained at introduction |

Introduction order: OAuth/access token/scope (hook) → least privilege → RBAC/ABAC/relationship/capability → agent → grant → enforcement point → diagram → client/resource server → audience → host/broker → OIDC/ID token → token kinds → companion code → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L10: hook leaned on "OAuth," "access token," and "scope" that were explained only at L33. Added a one-clause gloss for access token in the hook; OAuth remains named and is defined at L33.
2. [cohesion, fixed] L39/L57: "host" and "broker" appeared without definitions, and the code section depended on "broker." L39 now defines both.
3. [cohesion, fixed] L25: "short-lived delegated grant" introduced a term the diagram, code, and guidelines all rely on. Now glossed.
4. [cohesion, fixed] L37: "audience restriction" preceded the definition of audience; reordered.
5. [cohesion, fixed] L37/L51: proof-of-possession and sender-constrained were jargon with no gloss. Cut the first; glossed the second.
6. [cohesion, fixed] L10/L76: Globex introduced only as a path segment; now named as a different customer.
7. [accuracy, fixed] L76: "Every empty `case` falls through to deny" was wrong for Go (empty cases exit the switch). Reworded to "exits the switch and lands on the deny path."
8. [evidence, note] L82–88: guidelines 1, 4, 5, 6 cite tests; the example audit records subject, resource, policy version, and outcome but not issuer/audience/scope — guideline 7's field list comes from the module (“Derive Grants Outside the Model”), not the example. Acceptable.

### Evidence and neighbor check

- Module support: RBAC/ABAC/relationship/capability definitions; composition (RBAC for task classes, ABAC for tenant/classification, short-lived grant for one operation, enforcement at the resource regardless of caller); OAuth as delegation framework (RFC 6749) and broad scopes not expressing row/field/purpose/task; model never handles codes/tokens/secrets; OIDC ID token is not the access token (OIDC Core 1.0); capability constraints; self-contained vs reference vs bearer tradeoffs; JWT is only a format; audit fields; test list (substitution, wrong audience, stale claims, replay, role change, task widening, revocation). All present in the module. The post adds no numbers; the hook scenario is explicitly invented.
- Bridges: L12 bridges from ch11.01 (authorization as part of context: who may use which information, for what purpose, how long) without depending on it. The ch11.01 draft did not exist at prep time, so the bridge was written from its outline and module; this post's hook (a cross-tenant read through a broad scope) does not reuse ch11.01's refund-policy example. L90 points to ch11.03 (trusted brokers keeping credentials out of context, narrow purpose-bound authority), matching its outline.
- Code: 14-line excerpt matches `book/examples/ch11.02-rbac-abac-capability-based-access/main.go` verbatim; `gofmt -l .` clean, `go vet .`, `go test .`, `go run .` pass.
- Length: ~1,450 words of prose, within 900–1,600.

### What's working

- One argument from hook to close: a protocol name, token format, or scope string is not least privilege; the grant is derived outside the model and enforced at the resource.
- The hook's failure is exactly what the code's first test reproduces (scope-only check approves Globex; grant denies it).
- Diagram caption names the property to notice (the model's arrow never reaches the policy decision).
- Seven imperative guidelines, each testable and traceable to a section.

### Next step

Run the three persona reviews on `draft.md`.
