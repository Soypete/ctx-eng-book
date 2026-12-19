## Editor Review — ch18.02-semantic-and-retrieval-infrastructure/draft.md (Post mode)

### Verdict
**ship** to reader reviews. The findings below are fixed in the draft. This was a single-reader pass plus `term_trace.py` (`term-trace.txt`); no separate cold reader was used.

### Visual form
**Comparison.** The argument is that a result list is not an evidence manifest, and the same two situations in both formats show it: identical on the left, different on the right.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| retrieval | L23 | L23 | explained at introduction |
| plan, slot | L38 | L38 | explained at introduction |
| search by words / by meaning | L43 | L46 | table first, explained in the next paragraph |
| route | L46 | L46 | explained at introduction |
| manifest | L17 (alt text and image) | L54 | shown in the visual before it is named in the text; the caption works without the word |
| the seven outcomes | L17 (image) | L56–62 | explained as a list |
| `s`, `results`, `context.DeadlineExceeded` | L66 | L66 | explained before the excerpt |
| degrade, defer | L17 (image) | L83 | explained at introduction in the text |

Introduction order: the incident → retrieval → what a list can't say → plan and slot → route → manifest → outcomes → decisions → scores.

### Findings (most severe first)
1. [argument, fixed] Earlier posts already cover empty results (ch07.01), slots and hydration (ch07.04), and eligibility before ranking (ch09.04). This post argues something narrower: a partial outage can produce a full, normal-looking list, so the return type has to carry what wasn't checked.
2. [argument, fixed] Guideline 6 had no support in the body. L95 now argues for tracking filled slots.
3. [evidence, note] The module defines `unauthorized` as "candidates existed but policy excluded them" and also says to authorize before candidates are built. The post resolves this by defining it at the source level: the person can't read the source the slot needs. Miriah should confirm that wording.
4. [evidence, note] The example does not implement `conflict`, and its timeout is injected. L87 says both.
5. [altitude, note] Pairwise comparison, Bradley–Terry, Thompson sampling, and tree search are in the module and cut here because they don't serve this argument.
6. [cohesion, note] Opens from ch18.01 (the index agrees with its sources) and closes on who approves an action and where that is kept (ch18.03).

### What's working
- The two lists really are identical in the example, and a test checks it.
- Guideline 3 is something a reader can try this week.

### Next step
Run the three reader reviews.

### After reader reviews
Line numbers above refer to the draft the readers saw.

**Changed**
- All three readers: a timed-out route disappeared when another route filled the slot. Every entry now lists how each planned route ended. `found` with an unfinished route becomes degrade, or defer when the plan needs every route (the safety slot). New tests: `TestFoundSlotKeepsDeadRouteVisible`, `TestSafetySlotNeedsEveryRoute`. The excerpt is now `decide`.
- The post and the code (`fits`) say what fills a slot: kind, source, product, and a minimum score per route (AI, full-stack).
- `not_found` is qualified as "in the index as of the time shown", and entries carry `index_as_of` (AI, data).
- The post shows one full entry as JSON, copied from the program's output (data, full-stack).
- The post gives the message the customer sees on defer (full-stack), and says the approach suits tasks with a known checklist (AI).
- When two routes fail differently, the outcome is the one a retry won't fix, and both stay listed.
- Guideline 3 is reworded, and guideline 2 now covers what fills a slot.
- Visual: a routes column was added, the outage policy row shows 1/2 routes and degrade, and "No notice exists" became "No notice on file".

**Not done**
- Acting on the age of the index. The example reports it only, and the post says so.
- `conflict` is still not implemented, and the post says so.

gofmt, go vet, and go test -count=1 pass.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,405 words, 6 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch18.02-semantic-and-retrieval-infrastructure/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
