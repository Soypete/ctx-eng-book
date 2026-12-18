## Editor Review — ch11.03-scoped-credentials-knowledge-stores/post.md (Post mode)

### Verdict

**ship** — Phase 3 editor pass on the Astra rewrite, 2026-11-30. Two cohesion findings were fixed in `post.md` (below); no open cohesion, argument, or evidence findings. No cold-read subagent was run; the trace is a manual read plus `term_trace.py`. (The Phase 1 review of `draft.md` is superseded by this one.)

### Concept trace

Line numbers refer to `post.md` (front matter is L1–7). Body is ~1,450 words including the code excerpt.

| term | first use | explained at | status |
|---|---|---|---|
| API key / authorization error (hook) | L9 | common engineering vocabulary | fine |
| context engineering | L13 (series name) | L19 | series name before definition; acceptable |
| credential | L9 ("API key"), L13 | L17 | fine |
| agent / host | L17 | L17 | explained |
| tool handler | L23 | common vocabulary | fixed: L23 used "executor" before it was defined at L27 |
| credential broker / trusted executor / resource server | L27 | L27 | explained |
| actor | L29 | L29 | explained |
| policy / fail closed | L35 | L35 | explained in the step |
| handle / grant / audience | L36 | L36 | explained |
| sidecar | L43 | L43 | explained |
| the Go example, `h`, `p`, `handle` | L49–51 | L49–51 | explained before the excerpt |
| `strings.HasPrefix` | L71 | L71 (why it is not an exact boundary) | fine |
| replay | L73 | L73 | explained |
| self-contained credential / introspection | L77 | L77 | explained |
| reference token | L79 | L79 | explained |
| delegation / attenuation | L81 | L81 | explained |

Introduction order: invented leak → bridge from previous post → credential / agent / host → context engineering → broker / executor / resource server → actor → policy → handle / grant / audience → diagram → code (executor and error path) → prefix-match and single-use limits → self-contained vs reference tokens → delegation / attenuation → audit and operations → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] L13: Astra dropped the bridge from the previous post (ch11.02, "OAuth Is Not Least Privilege"). Added one sentence restating its conclusion (each authorization decision reaches the service as narrow, task-scoped authority) without depending on it, worded to avoid using "grant" before L36.
2. [cohesion, fixed] L23: "an executor that returns request headers" used the term before L27 defines it. Now "a tool handler".
3. [evidence, note] Hook is labeled invented. Mechanisms (handles, audience/task binding, self-contained vs reference tokens, lifetime tradeoff, atomic single use at the resource server, attenuation, hashed audit fields, fail closed, the test and metric lists) all come from the module. No numbers or citations. Astra dropped workload attestation; fine, it is optional in the module. The `strings.HasPrefix` caveat is accurate to `broker.go`.
4. [voice, note] L69–73 stack three caveats about the example (error paths, prefix match, single use). Each is specific and actionable; keep, but don't add more.

### Neighbor check

- From ch11.02: its `post.md` closes by pointing to "the broker that keeps credentials out of the model's context"; L13 now bridges back.
- To ch11.04 ("Read Access Is Not Permission to Act"): the close points to why authority to retrieve evidence must not authorize a change. Matches.

### Code

The 14-line excerpt matches `Host.executor` in `book/examples/ch11.03-scoped-credentials-knowledge-stores/main.go` (L63–75) verbatim, including the comment. `gofmt -l .` clean; `go vet .`, `go test -race .`, and `go run .` pass.

### What's working

- The opening leak is closed by the code excerpt itself (fixed resource-error message), so the hook and the code argue the same point.
- The numbered sequence plus diagram makes the credential path explicit; the caption names the one thing to notice.
- Seven imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`.
