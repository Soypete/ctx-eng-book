## Editor Review — book/substack/ch11.05-authorization-coverage-and-necessary-access/post.md (Post mode, Phase 3 rerun after Astra)

### Verdict
ship (one cohesion finding fixed in place; no open findings)

### Concept trace
Top-to-bottom read of `post.md`. Line numbers are approximate (front matter counted).

| term | first use | explained at | status |
|---|---|---|---|
| permission check | L9 | L9, concrete hook (1,000 records allowed, 3 needed) | ok |
| context | L11 | L11 | ok |
| previous post (read vs. act) | — | L11 bridge sentence | fixed (Astra dropped it) |
| agent | L13 | L13 | ok |
| host | L13 | L13 | ok |
| authorization | L17 | L17 | ok |
| least privilege | L17 | L17 | ok |
| data minimization / necessary access | L19 | L19 | ok |
| task plan, required slots, field projection | L27 | L27 | ok |
| provenance, freshness | L37 | via "eligible sources and time windows" in the same sentence | ok (minor) |
| necessary-access precision | L43 | L43–49, flagged as proposed terminology | ok |
| item | L45 | L45, defined before the formula | ok |
| unauthorized inclusion | L49 | L49–51 | ok |
| policy gate | L53 | L53 | ok |
| required-slot coverage | L55 | L55 | ok |
| companion Go example, `Item`, `candidates` | L69 | L69, named before the snippet | ok |
| `Gate`, `Project`, `Evaluate` | L87 | L87, one clause each | ok |
| progressive retrieval / escalation | L109 | L109 | ok |
| retrieval recall, safe abstention | L115 | L115, inline definitions | ok |
| reviewed task fixtures | L117 | L117 | ok |
| UNIX-inspired isolation (next post) | close | pointer only | ok |

### Findings (most severe first)
1. [cohesion] L11: Astra removed the bridge from the previous post ("Read Access Is Not Permission to Act"). → Restored one sentence: the last post separated read from act; this one stays on the read side. → **fixed in post.md**.
2. [evidence] Draft-era invented numbers (50 orders, 197 fields) are gone; the hook now uses the module's own "a thousand records while the task requires three". → resolved by Astra.
3. [argument] The example's in-memory projection caveat survived ("Filtering an already-fetched list demonstrates context minimization, not a narrower database read"). → ok.

### What's working
- Allowed vs. needed is stated once and held throughout; unauthorized inclusion stays a separate number in prose, diagram, table, and test.
- The table makes broad / bounded / starved comparable without inventing figures.
- Item identity (a field of a particular row) is defined before the formula and matches the Go `Item`.
- Close bridges to the next post (UNIX-inspired isolation and workspaces), matching the module's own forward pointer.

### Next step
Mark ready.
