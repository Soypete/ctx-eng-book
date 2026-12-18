## Editor Review — ch16.03-state-cost-latency-observability/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-30. No open cohesion findings. One mechanical fix applied (front matter quoting). The Phase 1 review of `draft.md` (2026-11-29) is superseded by this one.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `post.md`.

| term | first use | explained at | status |
|---|---|---|---|
| cost per run (hook) | L11 | L11, by mechanism (fast failure = cheap failure) | explained in context |
| trace | L17 | L17 ("the timed record of one run") | explained at introduction |
| lineage | L17 | L17 (connects a run to versioned sources, transformations, model input, policy decisions) | explained at introduction |
| metrics / labels | L19 | L19 | explained at introduction |
| cohort | L19 | L19 ("a set of runs with shared characteristics") | explained at introduction |
| model-input version | L19 | L19 | explained at introduction |
| representation | L21 | L21 | explained at introduction |
| workflow state / transition / span | L27 | L27 (span glossed inline) | explained at introduction |
| reranking | L31 | L31 | glossed inline |
| terminal outcome | L31 | L31 | glossed inline |
| cost per success | L33 | L33 | explained at introduction |
| p50 / p95 / p99 | L39 | L39 | explained at introduction |
| critical path | L41 | L41 | explained at introduction |
| cardinality | L47 | L47 | explained at introduction |
| exemplar | L49 | L49 | explained at introduction |
| companion program, `Cohort` | L51 | L51 | explained at introduction |
| telemetry / collector | L72 | L72 | explained at introduction (Astra moved telemetry's definition here; no earlier use depends on it) |
| assignment / exposure / guardrail metrics | L80 | L80 | explained at introduction |
| telemetry contract | L82 | L82 | glossed inline |

Introduction order: cost per run (hook) → trace → lineage → metrics/labels → cohort → model-input version → representation → state/span → cost per success → percentiles → critical path → cardinality → exemplar → code → telemetry/collector → diagram → controlled test, assignment/exposure, guardrails → telemetry contract → guidelines.

### Findings (most severe first)

1. [mechanical, fixed] Front matter: `title` and `subtitle` were wrapped in double quotes. `scripts/substack_draft.py` does not strip YAML quotes, so the Substack title would have shown literal quotation marks. Unquoted both, matching every other `post.md`.
2. [evidence, note] Astra removed the invented numbers (30 → 18 cents, p95 1.3 s → 6 s) from the prose; the post now tells readers to run the example and compare. No numbers or citations remain that are not in the module.
3. [argument, note] Astra added the exemplar blind spot (slowest-unsuccessful selection misses the fast failures from the hook). This is accurate for `main.go` and sharpens Guideline 5; kept.

### Evidence and neighbor check

- Module support: state-transition events and derived metrics; no IDs/prompts/URLs in labels, exemplars to traces; cost attributed to task class, version cohort, terminal outcome, with cost per success; p50/p95/p99 by task class, critical path, cache age and stale-source outcomes; collector failure and dropped telemetry; correlation is not causality, controlled change with assignment, exposure, outcome, guardrails; trace is not the source of truth; retention, privacy deletion, versioned telemetry contracts, minimum durable lineage. All present in the module.
- Stands alone: no "as we saw in Chapter N"; the opening defines trace and lineage rather than relying on ch16.02. Closes toward ch17.01 (claiming an improvement), matching its outline.
- Code: the 8-line `CostPerSuccess` excerpt matches `book/examples/ch16.03-state-cost-latency-observability/main.go` exactly. `gofmt -l .` clean, `go vet .`, `go test .`, and `go run .` pass; the output supports the post's claims (refund v2 cost/run 18¢ vs 30¢, cost/success 36¢ vs 33.3¢, refund p95 6000 ms vs 1300 ms while overall mean latency improves).
- Diagram: `diagram-1.mmd`/`diagram-1.png` unchanged by Astra and committed; embedded by absolute raw GitHub URL with a caption that matches the diagram.
- Thumbnail: `thumbnail.html` title matches `post.md`; no re-render needed.
- Miriah's notes: all three review notes sections are empty (rewrite proceeded without notes).

### What's working

- One argument throughout: metrics locate a cohort, traces and lineage test an explanation, a controlled change earns a conclusion.
- The success-definition paragraph names the trace-is-not-the-source-of-truth limit concretely.
- Seven imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`.
