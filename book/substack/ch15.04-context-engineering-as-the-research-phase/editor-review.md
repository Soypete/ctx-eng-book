## Editor Review — ch15.04-context-engineering-as-the-research-phase/post.md (Post mode, Phase 3)

### Verdict

**ship**. This is the Phase 3 pass on Astra's `post.md`, run 2026-11-30. One cohesion finding (the missing bridge from the previous post) and two small term-order findings are fixed in `post.md`. No cohesion, argument, or evidence findings are open.

(The Phase 1 review of `draft.md` was on 2026-11-29: it fixed seven cohesion findings and one flow finding. That history is replaced by this pass.)

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`. The raw candidates are in `term-trace.txt`. Line numbers refer to `post.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| fine-tune | L9 | L9 ("trains it further on its own examples") | explained at first use |
| context engineering | L13 | L13 | explained at first use |
| distilled / specialized models | L15 | L15 ("smaller models trained to imitate a larger one") | fixed (the bridge was restored) |
| evaluator | L21 | L21 | explained at first use |
| boundaries | L25 | L25 ("places where application code controls what the model receives or may do") | explained at first use |
| provenance | L27 | L27 ("where it came from") | explained at first use |
| ablation / held-out cases / evidence packet | L36 | L36 | explained at first use |
| typed tool | L46 | L46 | explained at first use |
| run manifest | L50 | L50 | explained at first use |
| `Boundary` / `Lexicon`… | L62 | L62 (mapped to sources, meaning, permissions, workflow) | fixed (the linked code uses names the post never mentioned) |
| slice | L71 (code comment) | L62 | fixed (the definition came after the code block that uses it) |
| `tol` | L79 | L79 | explained at first use |
| regression suite | L85 | L85 | explained at first use |
| weights / governed state | L89 | L89 | explained at first use |

### Findings (most severe first)

1. [cohesion, fixed] The rewrite dropped the bridge from ch15.03 ("Promote the Cheapest Model That Passes"). I added a two-sentence bridge after the thesis (L15), based on that post's argument. It does not reuse that post's hook.
2. [cohesion, fixed] L62/L71: "slice" appeared in the code comment before its definition at the old L75. I moved the definition ahead of the code block.
3. [cohesion, fixed] L62: the post renamed the boundaries for readability (sources, meaning, permissions, workflow), but the linked code calls them `Lexicon`, `Semantics`, `Pragmatics`, and `Orchestration`. I added the mapping in one parenthetical.
4. [evidence, note] The hook and the table are labeled invented or illustrative, and the post adds no numbers. Every claim appears in the module: the decision gate is not a build order; a narrow classifier or model switch may be the smaller intervention; experiments are ordered by reversibility, information gained, consequence, and cost; training does not grant authority; weights should not store prices, permissions, records, or policy versions; and models are released with held-out slices, injected failures, versioning, rollback, and monitoring.

### Neighbor check

- Bridge from ch15.03: restored at L15.
- Bridge to ch16.01 ("Trace the Pipeline, Not the Model's Mind"): the close points to tracing context assembly from source to outcome, which matches that post.
- The post stands alone and never says "as we saw in Chapter N".

### Code check

The 10-line excerpt matches `book/examples/ch15.04-context-engineering-as-the-research-phase/main.go` (the `Experiment` type, lines 24–33). The description of the gate matches `Decide`. `gofmt -l .` is clean, and `go vet .` and `go test .` pass. `go.mod` is present.

### Phase 3 checklist

- Front matter is present (title, subtitle, module, mood, scheduled). The body is about 1,500 words. The title matches `thumbnail.html`.
- The diagram is an absolute raw GitHub image with a caption, and there is no mermaid block. `diagram-1.mmd` and `diagram-1.png` are both committed and unchanged.
- The `## Guidelines` section has 6 imperative rules.
- All links are absolute. No Miriah's notes existed (the author approved a rewrite without them).
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
