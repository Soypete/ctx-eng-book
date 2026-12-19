## Editor Review — ch17.06-openie-evaluation-relvis/draft.md (Post mode)

### Verdict

**ship** to reader reviews. Single-reader pass plus `term_trace.py` (raw output in `term-trace.txt`). No cold read by a separate reader yet.

### Concept trace

| term | first use | explained at | status |
|---|---|---|---|
| score (0.20, 0.80) | L9 | L29, L53 | hook; named as precision and recall later |
| extractor | L15 | L15 | explained at introduction |
| grader | L15 | L9, L15 | "the code that decides whether an answer counts as correct" |
| open information extraction, OpenIE | L21 | L21 | explained at introduction |
| tuple | L21 | L21, L23 | explained, with an example |
| matching rule, reference set | L27 | L27 | explained at introduction |
| precision, recall | L29 | L29 | explained at introduction |
| `keep` | excerpt | L37, L57 | behavior described before and after the excerpt |
| flip | L61 | L61 | explained at introduction |
| RelVis | L75 | L75 | explained at introduction |

Introduction order: score jump → grader → OpenIE and tuples → matching rule → two graders → flips → failure types → saving facts.

### Findings

1. [evidence, fixed] The hook's numbers are identified as an invented example with a planted bug in the third paragraph.
2. [evidence, fixed] The failure types come from the module and are introduced as "you can start with", so they aren't presented as the paper's own categories.
3. [evidence, open] The RelVis paper is still "unreviewed" in the research ledger. The post says only that it compared several systems and analyzed error types.
4. [argument, note] The section on saving facts widens the topic. It stays short because the module treats it as the safety boundary. Cut here first if length is a problem.
5. [cohesion, note] The close points to ch18.01 by topic.

### Visual

**Annotated artifact.** The point is hiding inside the program's own output, where three newly accepted pairs look alike until you read them beside the source.

### What's working

- The fair flip. It keeps the post from arguing for exact matching.
- The opposite-sentences test in the close is something a reader can do today.

### Next step

Run the three reader reviews.

## After reader reviews

The concept trace above cites lines from the first draft. `term-trace.txt` is current.

**Changed**
- Example: added `repaired-v3`, which fixes both bugs and scores 2 of 5 (0.40), and two opposite pairs run against every grader. The old verdict called any pair without a lost "not" or "may" the "same claim", so a swap would have passed. It now asks the repaired grader.
- Example: the program prints separate IDs for the output and the reference set, and a `want` line for each pair.
- Draft: the broken and repaired graders side by side, a three-row score table, a short section on model graders, the blind spot in reading flips, and a shorter section on saving facts.
- Picture: redrawn from the new output. The thumbnail's 0.20 and 0.80 are still right.

**Rejected**
- More on undoing bad writes. It is a different post, and this section was already the widest part of the argument.
- A model grader in the example. It couldn't stay offline and deterministic, so the post says it isn't there.

**Visual:** still an annotated artifact.

## Phase 3: post.md (2026-12-18)

- Astra (gpt-6.3-astra) rewrote the post from the revised draft; author approved no notes. 1,353 words, 5 guidelines.
- Read in full: each term is explained at first use, the opening bridges from the previous scheduled post, and the close points to the next one.
- Go excerpt matches `book/examples/ch17.06-openie-evaluation-relvis/main.go`; gofmt, go vet and go test pass. Numbers match the program's output.
- Picture link, links and title unchanged from the draft; thumbnail title matches.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
