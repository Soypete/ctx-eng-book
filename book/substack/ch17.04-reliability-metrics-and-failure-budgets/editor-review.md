## Editor Review — ch17.04-reliability-metrics-and-failure-budgets/draft.md (Post mode)

### Verdict
ship, as a draft for the reader reviews and the rewrite. Single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`); no separate cold reader was run.

### Visual form
Timeline. The argument depends on when things happen: one unauthorized refund on day 3 with most of the budget left, then fast spending on day 6. Two lanes keep the two limits apart.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| failure budget | title, L17 | L25 | L9 shows it in plain words first; acceptable |
| indicator, objective | L23-24 | L23-24 | explained at introduction |
| spending from the budget | L27 | L27 | explained at introduction |
| v2 | L49 | L49 | explained at introduction |
| consumption rate | L51 | L51 | explained at introduction |
| traces | L53 | L53 | explained at introduction |
| denominator | L55 (heading) | L57 | explained in the next sentence |
| `o`, `d`, `left` | L78 | L78 | glossed before the excerpt |
| never-event | L81 (code comment) | L17, L47 describe it | acceptable; the comment is copied from the code |

Introduction order: green dashboard, bad refund → indicator, objective, budget → two limits over ten days → speed of spending → what counts → decision order.

### Findings (most severe first)
1. [evidence, fixed] L49-53: day 6's 24 were called failures, but 16 were unjudged. L27 now defines spending, and the later lines say "fell short."
2. [evidence, fixed] L33: a made-up 91% model score read like a real result. Removed.
3. [cohesion, fixed] L57: "denominator" was only in the heading. Now explained.
4. [argument, fixed] L51: hitting zero was called breaking the promise; at exactly zero the objective is still met. Reworded.
5. [evidence, note] All remaining numbers are printed by the example and L15 and L29 call it invented. L97 says the days are scripted and that one day can be noise.
6. [altitude, note] L105-107: cost and judge drift are advice from the module. The example does not implement them.

### What's working
- The dashboard counts the bad refund as a success. That makes the case for a separate limit by itself.
- The 97.6% / 99.2% table shows the denominator problem with one day of data.

### Next step
Reader reviews, then the Astra rewrite.

## After reader reviews

### Changed
- **`decide` hid alarms.** An empty budget hid a needed restore. It now returns every alarm that fired; a test fires all three at once. The excerpt and the section around it changed to match.
- **Where the unauthorized count comes from.** It was a flag on the event. The example now compares the payment log with the permission records, and a test confirms the bad refund was labeled a success.
- **Unjudged requests and the day 6 restore.** The output, picture and text show that 16 of 24 were unjudged and 8 confirmed. The text says a slow judging queue could trip the alarm, and why restoring is still reasonable.
- **Late labels.** The example judges the 16 later (10 failed, 6 fine). Day 6 restates to 18, or 1.8 times the pace, so the alarm would not have fired. Tested.
- **Data.** Day 5's 4 unjudged requests are now confirmed failures, so only day 6 has missing labels. Daily totals did not change.
- **Prose.** Added a judging deadline, comparing versions at the same age, judge error, and what `Rate` and `FastRate` mean.

### Rejected
- Counting only confirmed failures in the alarm: it would bring back the dropped-label problem the post warns about.
- A specific judging deadline: the module gives no number. The example doesn't implement a deadline either.

Line numbers in the concept trace and findings above refer to the draft before this revision.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,354 words, 5 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch17.04-reliability-metrics-and-failure-budgets/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
