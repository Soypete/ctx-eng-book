## Editor Review — book/substack/ch12.04-task-workspaces-secret-management/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; no open cohesion findings)

### Concept trace
Helper output: `term-trace.txt` (same folder). No cold-read subagent was run in this batch, so the trace is from a top-to-bottom read plus the helper. Line numbers refer to the current draft (front matter is L1–6).

| term | first use | explained at | status |
|---|---|---|---|
| agent | L8 (hook) | L16 | ok: the hook uses it in its everyday sense; the definition follows before any argument depends on it |
| `env`, API token, trace | L8 | common engineering vocabulary | ok |
| context | L12 | L12 | ok |
| UNIX framing of this stretch of the series | L12 | L12, now one sentence ("borrows old UNIX ideas…") | fixed — the close (L96) and the permissions caveat (L85) relied on a UNIX frame that was never set up |
| previous post (namespaces vs. isolation) | L12 | L12, one-sentence bridge that stands alone | ok |
| host | L16 | L16 | ok |
| task workspace | L16 | L16 | ok |
| `/secrets` | L30 | L30 | ok |
| policy version | L36 | L36 | ok |
| mount / mount manifest | L36 | L36, now defined ("data sources attached to the workspace as read-only or scoped views") | fixed — "what is mounted" and later "mount versions" (L83) were undefined |
| executor | L40 (heading) | L42 | ok: heading only, defined in the first sentence under it |
| handle | L42 | L42 | ok |
| lease | L42 | L42, now defined ("a grant to use one secret for one task until it is revoked") | fixed — used in passing and then again in the code (`b.leases`, `l`) |
| broker | L42 | L42 | ok |
| workload identity | L44 | L44, "attaches the credential at the network edge" | ok |
| companion Go example | L54 | L54 | ok |
| `b`, `h`, `task`, `l` in snippet | L57–68 | L54, now named before the fence | fixed |
| promotion | L77 (lifecycle list) | L79 | ok: list item reads naturally; defined one paragraph later |
| symlink escape, quotas, orphan cleanup | L81–83 | common ops vocabulary | ok |

Introduction order this piece needs: env-var leak + deletion is not revocation → context / UNIX frame / bridge → agent and host → task workspace and layout → no `/secrets` → ownership, mount manifest, policy version → executor, handle, lease, broker → why env vars leak, fallback rules → diagram → companion code and tests → lifecycle, promotion, safe cleanup → observability and tests → limits of the UNIX permission analogy → guidelines → next post.

### Findings (most severe first)
1. [cohesion] L96 / L85: "The UNIX lesson" in the close had nothing to point back to; a reader landing on this post never learned this part of the series is about UNIX ideas. → One clause in the series paragraph. → **fixed in draft** (L12).
2. [cohesion] L36, L83: "mounted" / "mount versions" used as a term of art without explanation. → Define the mount manifest where it first appears. → **fixed in draft**.
3. [cohesion] L42: "credential lease" was used without saying what a lease is, and the code then depends on it. → Define in-line. → **fixed in draft**.
4. [cohesion] L54–68: the Go excerpt used `b`, `h`, `task`, `l` without naming them. → Name them before the fence. → **fixed in draft**.
5. [argument] Guideline 1 originally said to run the secret scan "in CI", but a task workspace exists at run time, not in CI. → Reworded to "in your tests", which is what the companion test does. → **fixed in draft**.
6. [altitude, minor] L56–68: the excerpt omits the mutex lock/unlock lines from `Broker.Invoke` in `workspace.go`. The lead-in says "locking trimmed". → Keep that note through the rewrite, or show the full function if Astra prefers exact match. → Astra.
7. [evidence, minor] The hook scenario (agent runs `env` to debug a ticket sync) is invented to illustrate the module's claim that env vars "leak through child processes, crash dumps, logs, diagnostics, and accidental reads". It is not a reported incident; keep it as an illustration, not a statistic. No numbers appear in the post. → Astra.
8. [argument, minor] L73: the example's broker runs in-process, so it demonstrates the handle contract, not containment. The draft says so explicitly; keep that caveat through the rewrite. → Astra.

### Cohesion with neighbors
- Bridge from ch12.03 (mounts, namespaces, isolation): one sentence restating that a layout is a naming scheme, not a security boundary. That post's draft did not exist at prep time, so the bridge was written from its module/outline; its likely hook (a path prefix like `/tenant/acme` is not isolation) is not reused here.
- Pointer to ch13.01 (planning and ReAct): "workflows wearing a trench coat", plan as a proposal the code checks. It sets up the next post without depending on it.

### What's working
- The hook has two beats, the leak and then the false sense of cleanup, and the post's two halves (handles; lifecycle) answer each one.
- "Notice what is missing" makes the module's key example (no `/secrets` in the tree) visible without a lecture.
- The diagram's caption names the one thing to notice: the secret store only connects to the broker.
- The tests map one-to-one onto the guidelines, so every rule is testable as written.
- Honest limits are stated once each (in-process broker; UNIX bits vs. capabilities) rather than hedged throughout.

### Next step
Run the three persona reviews on `draft.md`.
