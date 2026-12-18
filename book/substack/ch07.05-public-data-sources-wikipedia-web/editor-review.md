## Editor Review — ch07.05-public-data-sources-wikipedia-web/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on the Astra rewrite, 2026-11-29. No open cohesion, argument, or evidence findings. The trace is a manual top-to-bottom read plus `term_trace.py` on `post.md` (raw output in `term-trace.txt`, replacing the Phase 1 draft trace). Line numbers refer to `post.md`. No reviewer left Miriah's notes, so there were no notes to apply.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| context | L13 | L13 ("everything the application puts in front of the model for a task") | explained at introduction |
| hydration coverage (bridge) | L13 | L13, as a question in the same sentence | explained at introduction |
| trust boundary | L19 | L19 ("the line between data your organization controls and data it doesn't") | explained at introduction |
| snippet | L11 (ordinary sense) | L21 | acceptable, ordinary meaning carries L11 |
| routing metadata | L21 | L21 | explained at introduction |
| provenance | L25 | L25 | explained at introduction |
| assembly manifest / typed exclusion | L27 | L27 | explained at introduction; diagram follows at L29 |
| companion example, `Gather`, `Supports` | L37 | L37 | explained at introduction |
| primary / secondary source, `SourceClass` | L39 | L39 | explained at introduction |
| revision ID | L65 (table) | L80 | used once in the results table before its gloss; acceptable, the plain meaning carries and L80 defines it |
| `NoEvidence`, `unavailable`, `bad_content_type` | L68–70 | L68–70 | explained in context |
| prompt injection | L88 | L88 | explained at introduction |

Introduction order: hook → context → hydration coverage (bridge) → thesis → trust boundary → snippet/routing metadata → provenance → assembly manifest and typed exclusions → diagram → budgets → code and results → Wikipedia, revision ID, dates, authority → prompt injection → claim-level evaluation → guidelines → bridge to ch07.06.

### Findings (most severe first)

1. [evidence, ok] Every claim traces to the module: the eight-step pattern (bounded query, domain restriction, query/rank/URL/retrieval time, fetch, validate, provenance, compare when disputed, include only needed passages), Wikipedia as a discovery aid for terminology and primary references, revision IDs for audit, the benefits-workflow authority split, prompt-injection controls (strip active content, quoted data, constrained tools, no authorization expansion), and the claim-level evaluation list. The rewrite dropped the Wikidata/HATEOAS material; no new numbers or citations were introduced.
2. [evidence, ok] Post claims about the example match the code and tests: rank 1 excluded as `unsupported`, rank 2 secondary with `rev-884213`, rank 3 primary with a publication date (`go run .` output); tests cover the top-ranked rejection, the planted instruction, provenance, and `unavailable`/`bad_content_type`. The post states the limits (no search, no HTML extraction, phrase-match `Supports`).
3. [altitude, ok] The excerpt is the `Evidence` struct, 14 lines, verbatim from `book/examples/ch07.05-public-data-sources-wikipedia-web/main.go`.
4. [cohesion, note] "Revision ID" appears in the results table (L65) before L80 defines it. Left as is; the table cell is self-explanatory and the definition follows in the next section.

### Neighbor check

- Series: L13 names and links the series.
- From previous (ch07.04, "Every Call Succeeded. The Context Didn't."): L13 restates hydration coverage in one sentence without reusing its hook.
- To next (ch07.06, "An Extracted Fact Is Only a Proposal"): the closing paragraph points to extraction pipelines that keep provenance.
- Standalone: no "as we saw in Chapter N"; curriculum anchors left out.

### Checklist (Phase 3)

- Front matter (title, subtitle, module, mood, scheduled): present.
- Length: about 1,360 words of prose excluding front matter and code, inside 900–1,600.
- Diagram: `diagram-1.png` linked by absolute raw GitHub URL with caption; `diagram-1.mmd` and PNG both exist; no mermaid block in the post; diagram unchanged by the rewrite.
- Code: excerpt ≤15 lines and matches the example; example passes gofmt, `go vet`, `go test`; post links to the folder.
- Guidelines: six imperative rules, each traceable to a section.
- Links: all absolute.
- Thumbnail: `thumbnail.html` title matches `post.md` ("A Search Result Is Not a Source"); no re-render needed.
- `substack_draft.py --dry-run`: succeeds with a non-empty body.
- Astra changes: the module folder is untracked, so `git diff` cannot isolate Astra's edits; `astra-summary.md` is empty.

### Next step

Mark `ready`.
