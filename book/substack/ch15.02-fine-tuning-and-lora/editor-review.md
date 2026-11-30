## Editor Review — ch15.02-fine-tuning-and-lora/post.md (Post mode, Phase 3)

### Verdict

**ship**. Astra's rewrite (2026-11-30, no notes; author OK) holds up. Two cohesion findings were fixed in `post.md` (below). No cohesion, argument, or evidence findings remain open. About 1,420 words.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`. The raw candidates are in `term-trace.txt`. I reviewed them by hand, and the line numbers refer to `post.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| fine-tuning | L11 | L11 ("changes a model's parameters—the learned numbers inside it") | explained at introduction |
| held-out test set (hook) | L9 | L35 (formal), and the hook itself makes the meaning clear | OK |
| LoRA, adapter, base model | L17 | L17 | explained at introduction |
| quantization | L21 | L21 | explained at introduction |
| provenance | L23 | L23 | explained at introduction |
| versioned route | L25 | L25 | explained at introduction |
| versioned task specification | L31 | L31 | explained at introduction |
| held-out test data, leakage unit | L35 | L35 | explained at introduction |
| release record, training data fingerprint | L41 | L41 | fixed ("The module's release record" pointed at the book) |
| slice | L49 | L49 | explained at introduction |
| release gate | L51 | L51 | explained at introduction |
| shadow traffic, canary, rollback | L57 | L57 | explained at introduction |
| `Decide`, `e`, `InvalidEval`, `RetainBase`, `tolerance`, `minGain`, `Canary` | L63 | L63 | explained before the excerpt |
| context engineering | L92 (close) | L92 | explained in context |

### Findings (most severe first)

1. [cohesion, fixed] L41: "The module's release record…" assumed the reader knows the book module, so the post did not stand alone. It now reads "A **release record** ties together…".
2. [cohesion, fixed] L13: Astra dropped the bridge from the previous post (ch15.01, proving a failure belongs to the model before fine-tuning). Two sentences now restore it and link the series.
3. [evidence, OK] The only citation is Hu et al., 2021. Its scoping ("belong to the evaluated models, optimizers, and tasks") matches the module. The release-record fields, shadow/canary/rollback, quantization, and the line "a training win that disappears… isn't a production win" all come from the module. The support-ticket hook is labeled invented. Astra added no new numbers.
4. [code, OK] The 11-line excerpt matches `book/examples/ch15.02-fine-tuning-and-lora/main.go` L115–125 verbatim. gofmt, go vet, and go test pass.

### Neighbor check

- From ch15.01: the bridge was restored (finding 2), and the ch15.01 hook is not reused.
- To ch15.03: the close previews distillation, with "model size treated as a deployment property," which matches its outline.

### What's working

- The leaked-customer hook pays off three times: in the split section, the release gate, and the row-vs-customer split in the example.
- The section on the example's limits frames the gaps as questions to the reader, which is honest and avoids overclaiming.
- There are six imperative, testable guidelines, and each traces to a section.

### Next step

Mark `ready`.
