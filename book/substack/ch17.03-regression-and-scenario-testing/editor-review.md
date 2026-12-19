## Editor Review — ch17.03-regression-and-scenario-testing/draft.md (Post mode)

### Verdict
ship, as a draft for the reader reviews and the rewrite. Single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`); no separate cold reader was run.

### Visual form
Annotated artifact. The post argues that a test must say what has to hold and what may vary, and that decision is visible in the fields of one scenario file. It follows a flowchart and precedes a timeline.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| saved-reply text test | L9 | L15 | shown first, then described |
| regression, promise | L17 | L17, L21 | explained |
| invariant | L25 | L25 | explained at introduction |
| scenario | L33 | L33 | explained at introduction |
| `timeout_after_commit` | L39 | L39 | explained at introduction |
| trace | L41 | L41 | explained at introduction |
| idempotency key | L47 | L47 | explained at introduction |
| v1, v2, v3 | L47 | L49-51 | explained as a list |
| mutation | L55 | L55 | explained at introduction |
| `s`, `r` | L71 | L71 | glossed before the excerpt |
| core / refreshed set | L98 | L98 | explained at introduction |

Introduction order: text test fails both ways → must hold / may vary → scenario → incident fix → mutations → the check → keeping the suite current.

### Findings (most severe first)
1. [argument, fixed] L55: mutations were worded as the author's existing habit. Now an instruction to the reader.
2. [evidence, fixed] L105: the rule asked for "at least two mutations," a number the module doesn't support. Now "change one nearby condition at a time."
3. [cohesion, fixed] L25, L55: "allowed to ask for a refund" blurred asking and issuing. Now "issue."
4. [evidence, note] L57-63, L90: every count is printed by the example. L90 says the model is scripted and the counts are not failure rates. Keep that caution.
5. [altitude, note] L92, L106: live integration checks, meaning judgments, and comparison by type of request are advice from the module. The example does not implement them.

### What's working
- The hook shows the same test getting both answers wrong.
- v2 passes the incident and fails the mutation, so "fix generalized" is demonstrated, not asserted.

### Next step
Reader reviews, then the Astra rewrite.

## After reader reviews

### Changed
- **v3's key.** It was one key per customer message, so a second message paid twice. It is now `refund-1042`, which names the refund. New scenario `refund-asked-again`; a test shows the old key fails it. v2 fails it too, so the table has two more rows.
- **What is checked.** `broken` now compares the order and amount of every refund, not just the count. A test covers a wrong order and a wrong amount. The excerpt, picture and caption text match.
- **Claims.** v3 "passes these scenarios" instead of "works." Partial refunds are named as the next scenario.
- **Wording between runs.** v1 and v2 always say the saved sentence; v3 alternates between two. The text now says so.
- **Prose.** Added the result of the two mutations missing from the table, the key strings, that traces expire, and that a few clean runs don't prove an invariant.

### Rejected
- Which policy version to replay a case against after the policy changes: the module doesn't answer it, and it is a second topic.
- Printing the key-building code: the key strings in the list show the difference in less space.

Line numbers in the concept trace and findings above refer to the draft before this revision.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,375 words, 6 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch17.03-regression-and-scenario-testing/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
