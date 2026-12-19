## Editor Review — ch17.05-qa-driven-srl-benchmarks/draft.md (Post mode)

### Verdict

**ship** to reader reviews. Single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`). No cold read by a separate reader yet.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| extractor | L15 | L15 | explained at introduction |
| semantic role labeling | L21 | L21 | explained at introduction |
| QA-SRL | L23 | L23 | expanded and explained at introduction |
| conversion, record | L39 | L39 | explained at introduction; "record" shown as a table row in L11 |
| `QA`, `qualified` | L51 | L51 | glossed before the excerpt |
| `Modal`, `When` | excerpt | L64 | glossed directly after the excerpt; acceptable |
| reference answer | L78 | L78 in use, L86 | clear from context |
| offsets | L82 | L82 | explained at introduction |
| benchmark, QAMR, LSOIE | L86 | L86 | explained at introduction |

Introduction order: false refund → extractor → sentence as questions → three jobs → conversion loss → near misses and offsets → benchmark limits.

### Findings

1. [altitude, fixed] "Predicate-argument structure", "span" and "tuple" are dropped from the prose. The post says verb, answer, and record.
2. [evidence, fixed] The example's counts appear in a table, and the text says the sentences are made up and no model runs.
3. [argument, fixed] The example sentences had verbs the reference set ignored, which made the question score dishonest. The fixtures now cover every verb with a who and a what.
4. [evidence, open] The QA-SRL, QAMR and LSOIE sources are still "unreviewed" in the research ledger. The post says no more about them than the module does.
5. [cohesion, note] The bridge to ch17.04 is by topic. Add its title if wanted.

### Visual

**Comparison.** The argument is "a right answer is not a right record", so the two sit side by side, and the words that vanish are marked on both.

### What's working

- The "may" is in the questions and not in the answers. Keep that beat.
- "I would be very annoyed to switch models over a missing column."

### Next step

Run the three reader reviews.

## After reader reviews

The concept trace above cites lines from the first draft. `term-trace.txt` is current.

**Changed**
- Example: added the read-side filter and a four-way refund count, invented questions, and a list of every question and answer problem per sentence. The record check now catches a dropped row and swapped columns, which it used to miss. Tests cover each.
- Draft: new section "The fix has two halves", how questions are matched, advice for straight-to-JSON extractors, units in the table, document version beside offsets, and re-extracting old rows.
- The heading "The bug is three lines long" was wrong and is gone.
- Picture: the header label "flat" is now "3 columns", to match the post. It shows the three-column record, and its one false row is still what the example prints.

**Rejected**
- A comparison with structured outputs. The module doesn't cover it. The draft says to check each "may" against a field in the output.
- Matching free-form questions in code. That would need a model or a parser, so the post names it as a limit.

**Visual:** still a comparison.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,355 words, 6 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch17.05-qa-driven-srl-benchmarks/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
