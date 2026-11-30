## Editor Review — ch11.01-least-privilege/post.md (Post mode, Phase 3)

### Verdict

**ship.** Phase 3 pass on the Astra rewrite, 2026-11-30. Two cohesion findings were fixed in `post.md` (below); none remain open. Line numbers refer to `post.md` after the fixes. Raw candidate terms from `.claude/skills/editor/scripts/term_trace.py` are in `term-trace.txt`. No cold-read subagent was run; the trace is a manual read plus the script. The Phase 1 review of `draft.md` is superseded by this one.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| support assistant | L9 | L17 splits it into model, tool, host | ok |
| provenance coverage / lineage | L13 | L13, same sentence | fixed (bridge restored, see 1) |
| least privilege | L15 | L15, same sentence | explained at introduction |
| model, tool, host | L19 | L19 | explained at introduction |
| service account | L21 | not explained | ok (common vocabulary); fixed dangling reference (see 2) |
| blast radius | L23 | L23 | explained at introduction |
| prompt injection, confused deputy | L25 | L25 | explained at introduction |
| agent, grant | L27 | L27 | explained at introduction |
| principal / resource / action / time and quantity, tenant | L33–36 | L33–36 | explained at introduction |
| task-scoped authority envelope, policy, purpose | L38–40 | L38–40 | explained at introduction |
| enforcement point | L42 | L42 | explained before the diagram |
| `Derive`, `Authorize`, `mustDerive`, `readTask`, `t0` | L56–58 | L56–58 | explained before the excerpt |
| provenance (data-team section) | L81 | L13 | ok |

Introduction order: scenario → series bridge (provenance) → least privilege → model/tool/host → blast radius, prompt injection, confused deputy → agent, grant → four scopes, tenant → envelope, purpose → enforcement point → diagram → execution path → code → reads as authority → tests and metrics → guidelines → next post.

### Findings (most severe first)

1. [cohesion, fixed] The rewrite dropped the series line and the bridge from the previous post (provenance coverage). Restored at L13; the later "provenance and authorization meet" paragraph now has a referent.
2. [cohesion, fixed] L21: "Changing the account name" pointed at an account the rewrite no longer mentions. Now: "Moving the assistant to its own service account does not resolve that mismatch if the new account is just as broad."
3. [evidence, note] No numbers or citations. Claims trace to the module: four scopes, grants derived from actor authority and policy, model cannot mint or widen, enforcement at host/resource/database/proxy, prompt instructions do not enforce, blast radius, separate read and write grants, the refund example, and the test and metric list. Hook is labeled invented. "Expiry is not content freshness" is a framing of the module's Ch10/Ch11 split, not a new finding.
4. [voice, minor] The example's limits are stated twice (L75 unexported fields, L77 in-memory demo). They cover different limits; leave.

### Neighbor check

- Previous (ch10.05, provenance coverage metrics): one-line bridge at L13, not dependent on it.
- Next (ch11.02, RBAC/ABAC/capabilities): closing paragraph points to comparing authorization mechanisms. Matches.
- Series: L13 and the close link the series.

### Code check

The 10-line excerpt matches `TestReadGrantDoesNotAllowApproval` in `book/examples/ch11.01-least-privilege/envelope_test.go` exactly. The prose about `Authorize` (expiry, budget, tenant, resource, action; budget consumed only on success; denials audited) matches `envelope.go`. `gofmt -l .` is clean; `go vet .` and `go test .` pass; `go.mod` present.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled): ok. Length ~1,450 words: ok. Stands alone: ok.
- Diagram: absolute raw GitHub image link with caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` committed and unchanged by Astra.
- Code excerpt ≤15 lines, links to the example folder: ok.
- `## Guidelines`: 6 imperative rules: ok.
- Links all absolute: ok. No new numbers or citations.
- Miriah's notes: all three sections empty (rewrite run without notes).
- Astra changed only `post.md`; `astra-summary.md` is empty (Astra wrote no summary).
- Thumbnail title matches `post.md` title; no re-render needed.
- `scripts/substack_draft.py --dry-run`: ok, non-empty body.
