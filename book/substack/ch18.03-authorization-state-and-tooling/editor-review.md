## Editor Review — ch18.03-authorization-state-and-tooling/draft.md (Post mode)

### Verdict

**ship** to the Astra rewrite; reader reviews are handled (see below). Single-reader pass plus `term_trace.py` (output in `term-trace.txt`). No separate cold read was run. The findings marked fixed are already in the draft.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| support assistant, shift lead | L9 | L9 (by the story) | fine |
| agent, harness, grant | L23 | L23 | explained at introduction |
| transcript / chat | L3, L31 | L31 | plain words; used as synonyms on purpose |
| workflow record | L33 | L33 | explained at introduction |
| idempotency key | L37 | L37 | explained at introduction |
| worker, lease number | L38 | L38 | explained at introduction |
| `db`, `run`, `lease`, `g`, `l` | before the code | same | glossed before the code |
| `markSent`, `reconcile` | in the code | right after it | used in the code, explained directly after it; acceptable |

Introduction order: the story → grant vs. message → model proposes, harness acts → workflow record → same chat, five restarts → the checks in code.

### Findings (most severe first)

1. [cohesion, note] L17: bridges to ch18.02 by topic (its draft title is "Half the Search Was Down. The List Looked Fine."). L102 points to ch18.04 by topic. Recheck the bridge if ch18.02 changes.
2. [cohesion, note] Overlaps ch13.03 ("Restarting Is Not Recovering") on crash recovery. This post stays on authority going stale during a wait; "already sent" gets one row and one paragraph. Keep the rewrite from growing that part.
3. [evidence, fixed] L44 says the data, proposals and provider are made up and that the example tests the harness, not a model. No outside numbers or studies are used.
4. [argument, fixed] L27: "credentials stay in the harness" was narrower than the module (a broker or proxy). Now says they stay out of the model's reach.
5. [argument, note] L54: $0 for "old worker wakes up" could read as a lost refund. L58 explains that the new owner finishes it. Keep that sentence.
6. [altitude, note] L83: the gap between check and call is stated openly. The example does not close it.

### Visual

Form: **scene**. The failure is something a person would see: a chat where every message is true and the refund is still wrong. ch18.02 is a comparison and ch18.04 an annotated artifact, so neither neighbor matches.

### What's working

- The first table row admits the shortcut works when nothing changes.
- The five restarts share one chat, so the table carries the argument.

### After reader reviews

Line numbers above refer to the draft before this revision.

Changed:
- **Saved state (all three readers).** The old excerpt set "sent" in memory and checked the lease separately. The example now has `markSent`, one conditional save that matches the run, the lease and the "not sent" status. Tests cover two workers holding the same row, a lease lost after loading, and a crash after the save. The post describes the matching SQL `UPDATE` and says it must commit before the provider call.
- **No model on resume (AI).** The record version carries out the stored refund and never asks the model. "Model says $400" now refunds the approved $40 instead of blocking it.
- **Picture label (full-stack, data).** "what the record says" is now "what a fresh check says."
- **Policy choice (full-stack, data).** The post says that requiring the grant to hold at execution is a choice, and why it suits refunds.
- **Audit fields (data).** The approval stores its time and the grant relied on.
- **Names (full-stack).** Code statuses match the prose: not sent, sent, confirmed.
- **Leases (AI).** The limits section covers a worker that stalls after the save.
- **Durable execution (AI).** One sentence, which the module supports.

Rejected:
- A separate SQL block. One sentence describes the update, and the post already has its excerpt.
- A longer comparison of workflow engines. The module doesn't support it.

### Next step

Astra rewrite. No Top 3 edits are open.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,373 words, 6 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch18.03-authorization-state-and-tooling/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
