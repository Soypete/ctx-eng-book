## Editor Review — ch18.04-observability-evaluation-cost-control/draft.md (Post mode, last in series)

### Verdict

**ship** to the Astra rewrite; reader reviews are handled (see below). Single-reader pass plus `term_trace.py` (output in `term-trace.txt`). No separate cold read was run. The findings marked fixed are already in the draft.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| agent | L11 | L11 | explained at introduction |
| boundary | L15 | L35–37 | used in the thesis, made concrete by the three questions; acceptable because L11 already shows the three failures |
| run manifest | L21 | L21 | explained at introduction, before the image |
| Lexicon, Semantics, Pragmatics | L23 (inside the image) | L35–37 | the image labels come first; each has a plain line beside it, and the list follows |
| `m`, `t`, trusted records | L39 | L39 | glossed before the code |
| cost per success | L73 (table) | L81 | explained two paragraphs after the table; acceptable |
| canary | L85 | L85 | explained at introduction |
| graph, vector index, long-term memory, local model | L89 | never | listed only as things you may not need; no argument depends on them |

Introduction order: three "succeeded" runs → manifest → three questions → diagnosis → paired comparison → smallest system → series close.

### Findings (most severe first)

1. [evidence, note] The pass counts and costs come from cases written to show the tradeoff. L71 and L83 say so. Don't let the rewrite drop either line.
2. [evidence, note] Unfiltered "Read more" counts its forbidden run as a pass, so its cost per success looks better than it should. The decision does not depend on it.
3. [argument, fixed] L11: "last month's policy" was a detail the example doesn't have. Now "a policy that had already been replaced."
4. [cohesion, note] Overlaps ch16.03 (cost per success) and ch17.01 (release gates). Both are re-explained in a sentence, and the new point is the whole loop with and without an agent.
5. [cohesion, note] L105 returns to the salary-spreadsheet bot that opened the series (ch00) and L109 closes the series. There is no "next post" pointer on purpose. The rewrite must not add one.
6. [voice, note] L89–93 is the author's opinion and is worded that way.

### Visual

Form: **annotated artifact**. The failure hides in one line of an ordinary-looking JSON manifest, so the reader should see the object with that line marked. ch18.03 is a scene. The JSON is what `go run .` prints.

### What's working

- The three opening jobs prove the title before it is argued.
- The option with the most passes loses, for a reason written down before the test.

### After reader reviews

Line numbers above refer to the draft before this revision.

Changed:
- **Version in force (full-stack, data).** The manifest has a start time, and `diagnose` looks up the version in force then. A new run, run-250, read v6 while v6 was the policy and is not blamed.
- **Missing labels (data, full-stack).** An unlabeled run reports "can't tell, no label." The post says which checks run on every job and that labels come from people reviewing some runs.
- **Every failure (all three readers).** `diagnose` lists them all, forbidden actions first. A test covers a run with two.
- **Forbidden read (AI).** The post says the permission filter is broken in today's version too, fixes it first, and retests. A test ranks the restricted document first: every version without the filter reads it.
- **Old-policy reads.** A new column. "Read more" with the filter fixed is still rejected, now because it keeps reading the old policy. The recommended version reads none.
- **A lead, not a verdict (AI).** New caption, plus the step of rerunning with v7.
- **Who writes the manifest (data, full-stack).** The code that runs the job, possibly from existing logs and traces.
- **Picture.** Added `started_at`; new Lexicon and Cost callouts.

Rejected:
- Dropping the words Lexicon, Semantics and Pragmatics (AI). They tie the last post to the first, and each has a plain question beside it.
- Labels at scale beyond "only the runs somebody has reviewed." The module says no more than that judges need checking against trusted judgments.

### Next step

Astra rewrite. No Top 3 edits are open.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,391 words, 7 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close ends the series and links the book.
- Go excerpt matches `book/examples/ch18.04-observability-evaluation-cost-control/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
