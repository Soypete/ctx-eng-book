## Editor Review — ch14.05-context-efficiency-metrics/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 step 4, 2026-11-29. I found six cohesion and evidence problems and fixed all of them in `draft.md`. None are still open. Line numbers below refer to the fixed `draft.md`.

### Concept trace

I ran `.claude/skills/editor/scripts/term_trace.py draft.md` and saved the raw candidates in `term-trace.txt`. I then read the draft top to bottom and added terms the script can't see, such as ordinary words used as terms of art. I could not run the cold-read subagent here because this session can't spawn one. Persona reviewers will be the first real cold readers.

| term | first use | explained at | status |
|---|---|---|---|
| context | L12 | L12 ("everything the application puts in front of the model for one request") | explained at introduction |
| context policy | L14 | L18 | used one paragraph early in the thesis line. Acceptable, because the name explains itself and L18 defines it right away |
| context window ("the window") | L18 (before fix) | never | **fixed**: now "the model's input" |
| task class | L20 | L20 | explained at introduction |
| success contract | L22 | L22 | explained at introduction |
| hard constraints | L14 ("a hard rule") / L24 | L24 | explained at introduction |
| resource vector | L26 | L26 | explained at introduction |
| context efficiency | L34 | L34 | explained at introduction |
| versioned evaluation set | L40 | L40 | explained at introduction ("evaluation" at L8 is plain language) |
| infeasible | L44 | L44 | explained at introduction |
| dominated | L45 | L45 | explained at introduction |
| frontier / Pareto frontier | L47 | L47 | explained at introduction |
| companion example, four policy names | L55 | L55 | explained at introduction |
| p95 latency | L55 | L55 | explained at introduction |
| `ms`, `c`, `Infeasible` | L59–64 | L59 | **fixed**: `Infeasible` was used in the excerpt without explanation. L59 now says what it returns |
| success floor | L72 (before fix, "0.90 success floor") | L72 | **fixed**: now defined as "the minimum acceptable success rate" |
| task slices | L74 (before fix) | L88 (before fix) | **fixed** (was used before explained): now defined at L74, and L88 refers back to it |
| "that table" | L78 (before fix) | never | **fixed**: the post had no table. Changed to "that comparison" / "the same measurements" |
| time to first token | L80 | in context | fine for this audience |
| DSPy | L86 | L86 | explained at introduction, with a link |
| held-out evaluation | L86 | L86 | explained at introduction |
| lifecycle cost | L99 | not explained | minor. The rest of the post (review, recovery work, cost per run) makes the meaning clear |

Introduction order: context → context policy → task class → success contract → hard constraints → resource vector → context efficiency → versioned evaluation set → infeasible → dominated → frontier → diagram → companion example → `Infeasible` excerpt → success floor → task slices → instrumentation → optimizers and held-out evaluation → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L74/L88: "task slices" was used at L74 and only explained at L88. It is now defined where it first appears.
2. [cohesion, fixed] L59–64: the code excerpt called `Infeasible` without saying what it returns. One sentence now explains it.
3. [cohesion, fixed] L78/L82: "that table" pointed to a table the post never showed. It now refers to the comparison and the measurements.
4. [cohesion, fixed] L18: "the window" assumed the reader knows what a context window is. Changed to "the model's input".
5. [cohesion, fixed] L72: "success floor" arrived without a definition. It is now defined inline.
6. [evidence, fixed] L10: "Most teams I talk to have one number…" was an unsupported generalization. It now says only that the dashboard is "a familiar one".
7. [evidence, note] L8 and the example: "more than two thirds", "three runs", 0.90/0.93, and the policy measurements are all invented. The post says so twice (L10 and L55), and the numbers match `book/examples/ch14.05-context-efficiency-metrics/frontier.go`: 12,000 → 3,500 tokens is a 71% drop, which the thumbnail card also shows. Keep the "invented" framing if Astra rewrites the hook.
8. [argument, note] L99: the close says "no other feasible option dominates". This matches the module's "nondominated design that satisfies the task's hard constraints". The first draft said "not beaten on every dimension", which is not the dominance definition, and was fixed.

### Evidence and neighbor check

- Module support. Every claim below comes from ch14.05:
  - token count is a resource measure, not an objective
  - success and hard constraints come first, then the resource vector (the vector is copied verbatim)
  - no universal scalar, and ratios can hide a reliability floor
  - infeasible policies are excluded even when their weighted average looks better
  - dominance and the practical Pareto frontier
  - keep raw dimensions and slices so a later decision can be made without a rerun
  - the critical-path instrumentation list
  - the precompute-versus-lazy factors
  - DSPy ([Khattab et al., 2023](https://arxiv.org/abs/2310.03714)) and "the optimizer will exploit a weak metric"
  - versioned sets, confidence intervals or repeated runs, failure injection, slices, and baseline before optimizing
  - the closing line
- New material: the examples of slices ("rare task types") and of injected failures ("a slow or empty source") are mine. They are illustrations, not claims.
- Bridges: L12 bridges from ch14.04 using that module's outline, since the ch14.04 draft did not exist during this parallel run. The bridge restates the routing argument ("routing … only pays off when you can observe whether its output was accepted") and does not reuse its hook, which is local models removing the invoice but not the cost. L99 points to ch14.06 ("the useful unit of cost is an accepted assertion, not an API call"), which matches beat 3 of that module's outline. Recheck L12 once the ch14.04 draft exists.
- Code: the 8-line excerpt at L62–69 matches `frontier.go` verbatim. `gofmt -l .` is clean, and `go vet .`, `go test .` (5 tests) and `go run .` all pass.
- Diagram: `diagram-1.mmd` has role classes appended: one `focus` (the frontier), two `denied` (infeasible, dominated), `ok` (the choice), and `system`, `source` and `neutral` elsewhere. `diagram-1.png` was exported with the brand theme and checked visually.
- Length: about 1,460 body words, inside the 900–1,600 range.

### What's working

- One argument runs from hook to close: hard constraints are a gate, and the remaining choice is a documented tradeoff, not a score.
- The hook, the code, and the thumbnail all show the same failure: the cheapest policy is the one that leaked.
- Raising the success floor from 0.90 to 0.93 shows "keep the raw dimensions" in action instead of only asserting it.
- All six guidelines are imperative and testable, and each one maps to a section of the post.

### Next step

Persona reviews (step 5).
