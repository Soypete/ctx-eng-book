## Editor Review — book/substack/ch12.02-pipes-files-explicit-interfaces/post.md (Post mode, Phase 3 re-run after Astra)

### Verdict
ship (after the two in-place fixes below; no open cohesion findings)

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| context | L13 | L13 ("everything we put in front of a model so it can do one job") | ok |
| retrieval step / support assistant | L9 | L9 (scene vocabulary) | ok |
| pipeline | L17 | L17 (hook says "the system", so the first use is the definition) | ok |
| stage, boundary | L17 | L17 | ok |
| UNIX pipes / byte streams | L19 | L19 | ok for audience |
| provenance, type and schema, authorization, freshness and status | L21–24 | L21–24 (each defined in its bullet) | ok |
| envelope, payload | L28 | L28 | ok |
| `policy-service`, `policy-lookup` | L28 | L28 | **fixed**: was "The module's policy envelope" (internal reference leaking); now "In the Go example, the refund policy's envelope" |
| typed error | L36 | L36 | ok |
| deadlines / cancellation | L36 | L36 inline | ok |
| the Go program / example | L9 ("the Go example below") | L42 (linked) | ok: forward reference to a linked example, explained before the excerpt |
| `context-item/v2`, `ErrNotOK`, `ErrExpired`, `partial` | L45–60 | snippet comments + L60 | ok |
| multi-source field combination | L72 | L72 | **fixed**: was "The module doesn't prescribe…" (internal reference); now "This post doesn't prescribe…" |
| final assembly | L74 | L74 | ok |
| "everything is a file", `open(query)` | L80 | L80 | ok |
| `lookup`/`search`/`traverse`/`subscribe` | L82 | L80–82 | ok |
| logical namespace vs infrastructure isolation | L95 | L95 (posed as the next post's question) | ok |

Introduction order this piece needs: context → the failure (expiry dropped at a handoff) → pipeline/stage/boundary → the four kinds of boundary metadata → envelope → validation at the handoff + typed errors (diagram) → code proof and its limits → model-written stages and final assembly → file analogy and explicit operations → testing the chain → guidelines → bridge to namespaces vs isolation.

Cold read: no subagent run for this pass; trace from my own read plus `term-trace.txt` (regenerated against `post.md`).

### Findings (most severe first)
1. [cohesion] L28: "The module's policy envelope" leaked the book's working context to readers → name the Go example instead → **applied**.
2. [cohesion] L72: "The module doesn't prescribe" — same leak → "This post doesn't prescribe" → **applied**.
3. [altitude] L62–68: Astra added a long limits passage (three paragraphs of what the example does not prove). It keeps the claim honest and matches the module, but it is the densest stretch of the post. → if trimming is needed, merge L64 and L68 → author (optional).

### Flow and neighbors
- Series context and bridge from the previous post ("A Diagram Is Not a Contract": split at boundaries with testable contracts) at L13; standalone without it.
- Pointer to the next post ("A Path Is Not a Boundary": logical namespace vs infrastructure isolation) at L95.
- Argument: the title claim is established by the hook, the four-metadata list, the diagram, and the tested `Validate` excerpt; each of the six guidelines traces to a section.

### Evidence
- No numbers or citations in the post. `policy-service`, `policy-lookup`, the four metadata kinds, `lookup/search/traverse/subscribe`, and the test list (malformed envelopes, schema versions, partial output, timeouts, duplicate delivery, cancellation, provenance loss) all appear in the module. The refund/expiry scenario is labeled as invented.

### What's working
- Hook is one concrete silent failure; the joke ("didn't make the editorial cut") is light and on voice.
- The excerpt (13 lines) matches `Validate` in `book/examples/ch12.02-pipes-files-explicit-interfaces/main.go` line for line, with why-comments added; tests (`go test`, `go vet`, gofmt) pass and prove both the stale-answer and the early-rejection claims, plus the `partial` → `ErrNotOK` case.
- Limits are stated plainly instead of overclaiming.

### Next step
Mark ready.
