## Editor Review — ch15.02-fine-tuning-and-lora/draft.md (Post mode)

### Verdict

**ship** (for persona review) — six cohesion findings were fixed in the draft in place (below). No open cohesion, argument, or evidence findings. ~1,440 words.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after fixes. No cold-read subagent was available in this run; the trace was done by hand.

| term | first use | explained at | status |
|---|---|---|---|
| fine-tuned / fine-tuning | L8 (hook) | L14 (plain: "changing a model's weights by training it on your own examples"), formally L18 | fixed (was used L8–L14 before L18 definition) |
| held-out | L8 (in quotes, with "test set") | L34 ("examples the model never trains on"), also L14 | fixed (no explicit definition before) |
| context engineering | L12 | L12 | explained at introduction |
| LoRA | L14 (was) / L20 | L20 | fixed (removed from argument sentence before definition) |
| parameters / weights | L14 / L18 | L18 ("the learned numbers inside the model") | explained in context |
| adapter, base model | L20 | L20 | explained at introduction (removed "adapter" from hook) |
| quantization | L22 | L22 ("storing weights at lower precision…") | fixed (was never explained) |
| route | L26 | L26 | explained at introduction |
| versioned task specification | L32 | L32 | explained at introduction |
| provenance | L32 | L32 | explained at introduction |
| leak / leakage unit | L28 (heading) / L34 | L34 | explained in the first paragraph under the heading |
| slice | L40 | L40 | explained at introduction |
| release gate / "the gate" | L48 heading (was) | L40 ("a check the adapted system must pass…") | fixed (heading referred to a gate never named) |
| shadow traffic, canary, rollback | L42 | L42 | explained at introduction |
| companion example, `e`, `tolerance`, `minGain`, `InvalidEval`, `RetainBase`, `Canary` | L50–63 | L50 | fixed (`minGain` was never explained) |
| data fingerprint | L68 | L68 ("a hash of the exact training set") | fixed (was never explained) |
| retrieval, authorization | L26 | — | common vocabulary for the audience; no fix needed |

Introduction order: context engineering → (previous post: diagnosis) → fine-tuning → LoRA/adapter/base model → route → task specification → leakage unit / held-out split → slice → release gate → shadow/canary/rollback → companion example → release record → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L8/L14: hook and argument used "adapter", "fine-tuning", and "LoRA" before L18–L20 defined them. Hook now says "fine-tuned model"; argument says "changing a model's weights by training it on your own examples".
2. [cohesion, fixed] L48: section heading "Make the gate executable" referred to a gate the post never named. L40 now introduces the **release gate**.
3. [cohesion, fixed] L50: code excerpt used `minGain` without saying what it is. L50 now defines it with `tolerance`.
4. [cohesion, fixed] L22: "quantization" unexplained for a full-stack reader. Added a one-clause gloss.
5. [cohesion, fixed] L34: "held-out" was only implied. Added "(examples the model never trains on)".
6. [cohesion, fixed] L68: "training data fingerprint" unexplained. Added "(a hash of the exact training set)".
7. [altitude, fixed during drafting] code excerpt was 18 lines; trimmed to the 11-line slice-gate loop, with a sentence saying the leak and authorization checks run first. Excerpt matches `book/examples/ch15.02-fine-tuning-and-lora/main.go` verbatim.
8. [evidence, note] Only citation is Hu et al., 2021 (LoRA), the same one the module uses, scoped to "the paper's evaluated settings" as the module does. "18 of 20 customers" is the companion example's fixture output, labeled as invented tickets; no other numbers.

### Neighbor check

- Series: L12 names the context engineering series and links it.
- Bridge from ch15.01 (Diagnosing Model Problems): one line at L12, standalone ("whether a failure really belonged to the model or to the system around it"). The ch15.01 draft did not exist at drafting time; the bridge was written from its outline. Its module hook ("the model had the right document") is not reused here.
- Bridge to ch15.03 (Distillation and Specialized Models): closing line matches its outline ("size as one deployment property among many").

### What's working

- One argument from hook to close: an adapter is a versioned release gated by leakage-resistant splits and slice-level system evaluation, and the context-engineering spec is the training and eval contract (the module's takeaway, kept in the close).
- The leaked-customer hook is paid off in the split section and again in the code (row split vs customer split).
- The diagram caption points to the non-obvious property: "no training" goes through the same evaluation.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Persona reviews (step 5).
