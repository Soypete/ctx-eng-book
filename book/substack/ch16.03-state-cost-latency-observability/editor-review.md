## Editor Review — ch16.03-state-cost-latency-observability/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion and flow findings were fixed in the draft in place (below). No open cohesion findings. No cold-read subagent was run in this pass; the persona reviews will serve as the cold read.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| cost per run (hook's "average cost per run") | L10 | L10, by the mechanism (fast failure = cheap failure) | explained in context |
| lineage | L12 | L12 ("the record of which versioned sources, transformations, and policy decisions became which model input and which effect") | explained at introduction |
| telemetry / observability | L12 | L12 ("the telemetry a system emits about itself (traces, metrics, and logs)") | fixed (was first used at L60 with no explanation) |
| trace | L12 (bridge) | L16 | used one paragraph early, in a sentence that doesn't depend on it; acceptable |
| metrics / labels | L18 | L18 | explained at introduction |
| cohort | L18 | L18 ("a group of runs that should behave alike") | explained at introduction |
| model-input version | L18 | L18 (prompt template, retrieval configuration, model) | explained at introduction |
| workflow state / transitions | L22 | L22 | explained at introduction; "stale-write conflicts" replaced with plain wording |
| reranking | L24 | L24 ("re-scoring retrieved candidates") | fixed (AI jargon, was unexplained) |
| cost per success | L24 | L24 | explained at introduction |
| p50/p95/p99 | L26 | L26 | explained at introduction |
| slice | L26 heading | — | fixed (heading now says "task class"; "slice" later reads as plain English) |
| critical path | L26 | L26 | explained at introduction |
| cardinality | L32 | L32 | explained at introduction |
| exemplar | L34 | L34 | explained at introduction |
| companion example, `Key`, `Cohort` | L36 | L36 | explained at introduction |
| budget | L58 | L58 ("a limit on what one run or task class may spend") | fixed (was never explained) |
| instrumentation | L60 | L60 ("the code that records it") | fixed |
| collector | L60 | L60 ("the service that receives and forwards telemetry") | fixed (was never explained) |
| tail sampling | L60 | L60 | explained at introduction |
| controlled replay / rollout | L72 | L72 | explained at introduction |
| guardrail metrics | L72 | L72 | explained at introduction |

Introduction order: cost per run (hook) → lineage (bridge) → telemetry → trace → metrics/labels → cohort → model-input version → state / cost per success / percentiles / critical path → cardinality → exemplar → code → budget → instrumentation / collector / tail sampling → controlled test → guardrail metrics → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L58: "budget" was used as if the reader knew what one is. Added a one-sentence definition before the section relies on it.
2. [cohesion, fixed] L60/L62: "telemetry" first appeared in the budget section and then headed the final section without a definition. It is now defined in the bridge (L12) as the traces, metrics, and logs a system emits.
3. [cohesion, fixed] L60: "collector" was unexplained infrastructure jargon. Glossed inline.
4. [cohesion, fixed] L24: "reranking" glossed for readers outside retrieval work.
5. [cohesion, fixed] L26: the heading "by slice" introduced a new name for the cohort/task class. Renamed to "by task class" so one thing has one name.
6. [flow, fixed] L60: "The same goes for the telemetry itself" linked back to budgets loosely. Now opens "Telemetry has a cost too," which follows from the cost argument.
7. [argument, fixed] L78: Guideline 1 said "only" task class and model-input version, which the post doesn't argue (it argues bounded labels). Reworded to "bounded values like task class and model-input version."
8. [evidence, note] L8–10, L54: the hook is labeled invented; every number in the post (30 → 18 cents, ~33 → 36 cents, 1.3 s → 6 s p95, 200 runs → 4 series) comes from the invented data in the companion example's `go run .` output, and L54 says so. No external numbers or citations were added.

### Evidence and neighbor check

- Module support (`ch16.03-state-cost-latency-observability.md`): state-transition events and derived metrics; no run/user IDs or prompts in labels, exemplars to traces; cost attributed to task class, version cohort, and terminal outcome, with cost per success; budget decisions (admitted, degraded, deferred, rejected, exhausted) and alerting on violations/distribution shifts; p50/p95/p99 by task class and the critical path; async export, bounded queues, collector failure, dropped telemetry, tail-sampling costs; correlation is not causality, controlled replay/rollout with assignment, exposure, outcome, guardrail metrics; trace is not the source of truth or the model's mind; telemetry retention and versioned contracts. All present in the module.
- Bridges: opens from ch16.02 (lineage for one run; no ch16.02 draft existed at drafting time, so the bridge is written from its outline and avoids a single-incident replay hook). Closes toward ch17.01 (evals: what it takes to claim an improvement, benchmarks' limits), matching its outline.
- Code: the 13-line excerpt matches `book/examples/ch16.03-state-cost-latency-observability/main.go` (the `Key` struct and `CostPerSuccess`; comments shortened for the post). `gofmt -l .` clean, `go vet .`, `go test .` (4 tests), and `go run .` pass.
- Diagram: `diagram-1.mmd` with brand role classes, exported to `diagram-1.png`; caption states what to notice and matches the diagram (no metric-to-decision edge).

### What's working

- One argument from hook to close: aggregate numbers locate a regression; traces explain a case; only a controlled test earns a conclusion.
- The hook's failure (cheaper per run, worse per outcome) is reproduced by the companion example's output, so the code proves the opening claim.
- Seven imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews (step 5) on `draft.md`.
