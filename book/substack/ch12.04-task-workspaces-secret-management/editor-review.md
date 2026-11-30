## Editor Review — book/substack/ch12.04-task-workspaces-secret-management/post.md (Post mode, Phase 3)

### Verdict
ship. One cohesion fix applied in place; no open findings.

### Concept trace
Helper output: `term-trace.txt` (same folder, regenerated from `post.md`). Line numbers refer to `post.md` (front matter is L1–7).

| term | first use | explained at | status |
|---|---|---|---|
| agent | L9 | L9 (inline: "a model that proposes tool calls in a loop") | ok |
| context | L9 | L9 ("the information available to it for this task") | ok |
| `env`, API token | L9 | common engineering vocabulary | ok |
| UNIX framing of this part of the series | L15 | L15 | ok |
| previous post (layout names, does not isolate) | L15 | L15, self-contained one-sentence bridge | ok |
| host | L19 | L19 | ok |
| task workspace | L19 | L19 | ok |
| handle | L31 | L31 | **fixed**: the definition used "the executor" twelve lines before executor is defined (L43); now "the code running a tool" |
| `/secrets` | L31 | L31 | ok |
| policy version, mount manifest, scoped view | L35 | L35 | ok |
| provenance, freshness | L37 | L37 | ok |
| executor, broker, credential lease | L43 | L43 | ok |
| capability | L49 | L49 ("an action the task may cause") | ok |
| companion Go example; `tool`, `handle`, `list_tickets`, `h_` | L57 | L57 | ok |
| `b`, `h`, `task`, `l` in snippet | L59 | L59, named before the fence | ok |
| durable checkpoint | L88 | L88 | ok |
| promotion | L86 | L86 | ok |

### Findings (most severe first)
1. [cohesion] L31: "handle" was defined in terms of "the executor", which is defined at L43. → Reword to "the code running a tool". → **fixed in post.md**.
2. [evidence, minor] Hook scenario (agent runs `env` during a ticket-sync debug) is illustrative, framed with "Imagine"; no statistics appear. Every factual claim (env vars leak through child processes, crash dumps, logs, diagnostics, accidental reads; concurrent workers; recycled workspaces and stale mounts; output promotion after policy revocation; no secrets or unnecessary personal data in audit) traces to the module. → none.
3. [altitude, minor] Code excerpt (12 lines) is `Broker.Invoke` from `workspace.go` with the mutex lines removed; the lead-in says "with locking trimmed". → none.
4. [argument] The in-process broker caveat and the "no automatic lease expiry" limit are stated once each (L80–82) and match the example README. → none.

### Cohesion with neighbors
- Bridge from ch12.03 ("A Path Is Not a Boundary"): "a directory layout names things; it does not isolate them" restates that post's thesis without requiring it; no reused hook.
- Pointer to ch13.01 ("Your Agent Is a Workflow in a Trench Coat"): "treating supervised execution as a durable workflow" sets up the next post without depending on it.

### What's working
- Two-beat hook (leak, then false cleanup) is answered by the two halves of the post (handles; lifecycle).
- Validation checks map one-to-one onto the example's tests (secret scan incl. audit events, revocation while files remain, wrong-task handle, symlink cleanup, root outside base, declared-output promotion).
- Guidelines are six imperative, testable rules, each traceable to a section.

### Next step
Mark `ready`.
