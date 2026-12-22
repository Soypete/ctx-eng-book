## Editor Review — ch18.01-source-and-ingestion-architecture/draft.md (Post mode)

### Verdict
**ship** to reader reviews. The findings below are fixed in the draft. This was a single-reader pass plus `term_trace.py` (`term-trace.txt`); no separate cold reader was used.

### Visual form
**Timeline.** The bug is the gap between a 9:30 permission change and what search still returns at 10:05, so the reader has to see both jobs against the clock.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| ingestion, sources, derived data | L21 | L21 | explained at introduction |
| ingestion contract | L29 | L29 | explained at introduction |
| digest | L35 | L35 | explained at introduction |
| parser, schema | L36 | L36 | explained at introduction |
| tenant | L37 | L37 | explained at introduction |
| `d`, `rec`, `held` | L56 | L56 | explained before the excerpt |
| `Scope`, `Gone` | in the excerpt | right after it | explained |
| quarantined | in the excerpt | right after it | code comment at first use, full explanation after the excerpt |
| chunks, embeddings | L87 | L87 | explained at introduction |
| `drift` | L95 | L95 | explained at introduction |

Introduction order: the incident → ingestion and sources → the contract → digest → what each job does → deletion → lag → stores.

### Findings (most severe first)
1. [argument, fixed] Deletion of derived copies is already the subject of ch10.03 ("Your Summary Remembers What You Deleted"). The draft leads with a permission change on unchanged text and keeps deletion to one section.
2. [evidence, fixed] L41 said the job "kept" only the digest. It records the other fields and compares only the digest; the wording now says so.
3. [evidence, fixed] The example has no deletion deadline, though the contract lists one. The post says so.
4. [evidence, note] The minutes come from a made-up clock and the post ties them to the example. The contract job still leaves the document exposed for 30 minutes; the post and the visual both show it. L93's advice to push access changes or check permission at search time is the author's recommendation, not a tested result.
5. [cohesion, note] Opens from ch17.06 by topic and closes on what a search should return (ch18.02).

### What's working
- The first three paragraphs show the failure before any term appears.
- The better job has the worse-looking status.

### Next step
Run the three reader reviews.

### After reader reviews
Line numbers above refer to the draft the readers saw.

**Changed**
- All three readers: a document that moved to HR and exported empty in the same run. The old code did apply the new readers, but the excerpt hid that and the outcome reported only `quarantined`. `decide` is now `check`, which returns the text outcome and the reader change separately. New test: `TestBrokenExportCannotHideNewReaders`. The post explains the case under the code.
- The job now compares the schema and embedding-model versions as well as the parser (AI, data). The contract bullet says why a change there forces a rebuild.
- Each document has a chunk row and a summary row. A reader change updates both, and `drift` checks both (AI, data).
- The search-time permission check is the recommendation for sensitive sources, and the example shows it at 9:45 (AI, full-stack).
- The post says the example is told whether a listing finished, and how to find out in practice (data).
- The post says what clears a quarantine, with a test (full-stack).
- The store list is cut to two sentences (full-stack).
- Visual: the Job 2 card now says "readers updated", the wording the example prints.

**Not done**
- Chunking version as its own contract field (AI). The module doesn't name it; the parser version covers how the file is split.
- Rejecting an older source version that arrives late, and deletion deadlines. Both would grow the example, so the post names them as missing.

gofmt, go vet, and go test -count=1 pass.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,378 words, 6 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch18.01-source-and-ingestion-architecture/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
