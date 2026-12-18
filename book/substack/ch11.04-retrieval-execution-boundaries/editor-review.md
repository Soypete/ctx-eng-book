## Editor Review — book/substack/ch11.04-retrieval-execution-boundaries/post.md (Post mode, Phase 3)

### Verdict
ship

### Concept trace
Helper output regenerated against `post.md` in `term-trace.txt`, merged with a top-to-bottom read. No cold-read subagent was available in this run.

| term | first use | explained at | status |
|---|---|---|---|
| support assistant | L9 | L19, tied to "agent" | ok |
| agent / tool / host | L19 | L19 | ok; "host" is the single name for application code throughout |
| previous post's trusted broker | L13 | L13 | ok, one-sentence recap that doesn't depend on reading it |
| read grant / execution grant | L23 | L23 | ok |
| provenance | L25 | L25, same sentence | ok |
| prompt injection | L27 | L27 | ok, inline definition |
| ranking / scoring function | L31 | L31 | ok |
| `search_all_company_data(query)` | L39 | L39 | ok, explained by what it delegates |
| resource version | L53 | L53 | ok |
| idempotency | L53 | L53 | ok |
| `Retrieve` / `Executor` / `Commit` | L63 | L63 | ok |
| `Effect` / `Approval` | L65 | L65, before the excerpt | ok (Astra moved this ahead of the code; previously explained after) |
| optimistic concurrency | L81 | L81, inline | ok |
| time-of-check/time-of-use | L89 | L89, inline | ok |
| least privilege | L102 | L102 | ok, defined in the clause that uses it |

Introduction order: invented refund failure → series + bridge from credential brokers → thesis → agent / tool / host → read vs execution grant → provenance and prompt injection → filter before ranking → scoped tools → approval bound to intent → re-check at commit → diagram → code and its limits → completeness of routes → guidelines → bridge to "allowed vs needed".

### Findings (most severe first)
1. [argument] Draft finding about "recipient" (no such field in the story or code) — resolved by Astra: the post now says "amount, payment, or task", matching `Effect`.
2. [altitude] Draft finding about the elided unknown-payment check — resolved: the post now says "The rest of the method checks that the payment exists before checking its version and refundable balance."
3. [evidence] "optimistic concurrency" (L81) and "Reconcile what was approved with what actually happened" (L91) are not worded that way in the module; they describe the example's version check and the module's "verify postcondition and record outcome" / "postcondition mismatches". No new numbers or external claims → none.
4. [voice] The limits paragraph (L81–83) is a careful caveat stack, but each sentence names a concrete gap in the example and they are not repeated elsewhere → none.

### Cohesion with neighbors
- Names the series with a link at L13 and bridges from the previous post (credentials in a trusted broker) in one sentence.
- Points to the next post (allowed vs necessary access) at L102 without naming a chapter.

### Phase 3 checklist
- Front matter (title, subtitle, module, mood, scheduled) present; ~1,460 words; no "as we saw in Chapter N".
- Diagram: absolute raw GitHub image link with caption; no mermaid block; `diagram-1.mmd` (role classes) and `diagram-1.png` exist and are committed; Astra did not change the diagram.
- Code excerpt is 9 lines and matches `Commit` in `book/examples/ch11.04-retrieval-execution-boundaries/main.go`; example has `go.mod`, passes gofmt, `go vet`, `go test`; the post links to the folder.
- `## Guidelines` has 6 imperative, testable rules.
- All links absolute. No numbers in the post; claims trace to the module.
- Miriah's notes were empty in all three reviews (author OK to rewrite without notes).
- `git status` on the module folder shows only `post.md` new; `astra-summary.md` is empty (Astra wrote no summary).
- `thumbnail.html` title matches `post.md`; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### Next step
Mark `ready`.
