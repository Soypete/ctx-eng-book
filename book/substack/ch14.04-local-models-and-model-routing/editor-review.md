## Editor Review — ch14.04-local-models-and-model-routing/post.md (Post mode, Phase 3)

### Verdict

**ship.** Phase 3 pass, 2026-11-30, on the Astra rewrite. One cohesion fix was applied in `post.md` (below). Nothing else is open.

### Concept trace (post.md)

Run: `.claude/skills/editor/scripts/term_trace.py post.md`, plus a manual read from top to bottom. Line numbers count from the top of `post.md`, front matter included, after the fix.

| term | first use | explained at | status |
|---|---|---|---|
| inference / lifecycle cost | L19 | L19 | explained at introduction |
| total cost per successful outcome | L21 | L21 | explained at introduction |
| router / cascade / acceptance test / host | L23 | L23 | explained at introduction |
| calibrated | L27 | L27 | explained at introduction |
| eligibility / endpoint / data residency | L31 | L31 | explained at introduction |
| context | L33 | L33 | explained at introduction (the bridge at L15 uses "context engineering series" only as the series name) |
| escalate | L35 | L35 | explained at introduction |
| `Route`, `t`, `chain`, `rec`, `Eligible`, `Protected`, `AllowsProtected` | L45 | L45 | explained before the excerpt |
| `Accept`, `accepted`, `failed` | L66–68 | L66–68 | explained at introduction |
| slice | L72 | L72 | explained at introduction |
| quantization | L76 | L76 | explained at introduction |
| cold-start latency / tail latency | L80 | L80 | explained at introduction |
| `Record`, `Attempt` fields | L84 | L84 | explained at introduction |

Astra removed "frontier model", "checkpoint", and "routing regret" from the body, so they need no definition. There are no doubled names for one concept: "acceptance test", "check", and `Accept` are used consistently, and the text says that `Accept` is only a narrow instance of the check.

### Findings

1. [cohesion, fixed] Astra dropped the bridge from the previous post (ch14.03, "The Next Call Has to Earn Its Cost"). A two-sentence bridge was restored at L15. It links the series and carries over that post's rule (an extra call has to earn its cost) to the question of which model gets the call. Word count is now 1,423.
2. [evidence, note] Every substantive claim traces to the module: lifecycle cost items, the API tradeoffs, cost per success, the slices (rare-language, malformed, abstention), quantization at deployed precision, eligibility before routing, fail-closed behaviour, the cascade with its acceptance test, calibration, escalation with the original evidence, cold-start and tail latency, a single-model baseline, metrics by route, and the conditional close. The cost numbers come from the example's fake fixtures and are labeled as invented. The hook is labeled as invented, and "Friday afternoon" is a voice line, not a claim.
3. [argument, note] The rewrite is stronger on the limits of the format check (`accepted` means the check passed, not that the extraction is correct). This answers the persona reviews' main concern.

### Neighbor check

- From the previous post (ch14.03): bridged at L15 (fixed).
- To the next post (ch14.05): the close points to why cost, latency, quality, and risk can't be collapsed into one efficiency score.
- Standalone: there are no "as we saw" references, and all links are absolute.

### Code check

The excerpt (14 lines) matches `Route` in `book/examples/ch14.04-local-models-and-model-routing/main.go` except for the early return for `ineligible`, which the post says it leaves out. Results: `gofmt -l .` is clean, and `go vet .`, `go test -count=1 .`, and `go run .` all pass. The output matches the post: on the mostly-English batch the cascade costs 1.30 per success against 3.00 for the API alone; on the rare-language batch it costs 3.40 against 3.00; the protected task ends as `failed`.

---

## Phase 1 review (draft.md), kept for history

### Editor Review — draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. The cohesion findings below were fixed in `draft.md`; nothing is left open beyond the notes. No cold-read subagent was available in this run, so the trace comes from the term-trace helper plus a manual top-to-bottom read.

### Concept trace

I ran `.claude/skills/editor/scripts/term_trace.py draft.md`; the raw candidates are in `term-trace.txt`. Line numbers refer to `draft.md` after the fixes.

| term | first use | explained at | status |
|---|---|---|---|
| context | L12 | L12 ("everything the model sees when it runs") | explained at introduction |
| route / routing / endpoint | L14 | L14 in plain use, L30 (router) | ordinary words, made formal at L30 |
| inference | L18 | L18 | explained at introduction |
| lifecycle cost | L18 (fixed), used again L80 | L18 | fixed (was used at L80 but never named) |
| total cost per successful outcome | L20 | L20 | explained at introduction |
| slice | L10 | L10 ("one slice of the documents…"), L24 examples | explained in context |
| frontier model | L24 | L24 (fixed: parenthetical) | fixed (was never explained) |
| quantization / precision | L26 | L26 | explained at introduction |
| checkpoint | L26 | none | fixed (replaced with "lower-memory version of the model") |
| router | L30 | L30 | explained at introduction |
| host | L32 | L32 | explained at introduction |
| eligibility / data residency / protected context | L32 | L32 | explained at introduction |
| cascade | L34 | L34 | explained at introduction |
| acceptance test | L34 | L34 | explained at introduction |
| calibrated confidence | L34 | L34 (fixed) | fixed (was never explained) |
| escalate | L34 | L34 | explained at introduction |
| companion example, `Accept`, `Route` | L42 | L42 | explained at introduction |
| `t`, `chain`, `rec`, `Eligible` | L45–46 excerpt | L42 (fixed), inline comment | fixed (excerpt identifiers were unexplained) |
| cold-start latency | L67 | L67 (fixed) | fixed |
| routing regret | L69 | L69 | explained at introduction |
| abstention vs "I can't tell" | L24 / Guideline 2 | L24 | fixed (two names for one thing; the guideline now uses the body's wording) |

Introduction order: context, then the cost problem (inference and lifecycle cost), then cost per success, slices, quantization, router, host, eligibility, cascade, acceptance test, escalation, diagram, code, routing failure modes and regret, and finally the guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L80: the close used "lifecycle cost" without ever naming it. L18 now names the itemized costs "lifecycle cost".
2. [cohesion, fixed] L42–58: the excerpt used `t`, `chain`, and `rec` with no setup. L42 now defines them.
3. [cohesion, fixed] L24, L26, L34, L67: "frontier model", "checkpoint", "calibrated", and "cold-start latency" were AI or infra jargon with no definition. Each now has a short definition, or was replaced with plain words.
4. [cohesion, fixed] Guideline 2 said "abstention cases" while the body said "I can't tell". The guideline now uses the body's wording.
5. [cohesion, fixed] diagram-1: the top node said "governed context", but the post says "protected context" and "context". It was renamed to "Task and its context" and the PNG was re-exported.
6. [voice, fixed] L10: "the invented version I keep seeing in real shapes" read awkwardly. It now says "an invented version of a story I keep seeing in different forms".
7. [evidence, note] The post adds no outside numbers. "97% confidence" and the cost-per-success comparison come from the fake fixtures in the companion example and are labeled as fake. The hook is explicitly invented. Every substantive claim (lifecycle cost items, cost per success, slice-level capability, quantization caveats, eligibility before routing, cascade with acceptance test, calibration, escalation with original evidence, router failure modes, metrics including routing regret, the conditional "cheapest reliable" close) appears in the module.
8. [argument, note] The module's "Fail closed or request approved route" path appears in the diagram and in prose at L32. In the example, a protected task whose only eligible route fails ends as `failed`, not `ineligible`. That is correct, but a reader running `go run .` may want the README to say so. The README covers it under "Eligibility before routing".

### Neighbor check

- From the previous post (ch14.03, one-shot vs loops vs delegation): its draft did not exist during this parallel run, so the bridge at L12 was written from that module's outline ("additional calls earn their cost only through measured failure reduction"). The bridge does not reuse its hook. Re-check the wording once the ch14.03 draft lands.
- To the next post (ch14.05, context efficiency beyond token cost): L80 points to why efficiency can't collapse into one score, which matches that outline's Pareto/multi-objective argument without previewing its content.
- Standalone: there are no "as we saw" references, and the series is named at L12.

### What's working

- The hook (invoice down, queue up) pays off in the cost test and again at L69.
- The cost test shows that the same cascade wins on one workload mix and loses after the mix shifts. That makes "capability is a property of a slice" concrete instead of asserted.
- Every guideline traces to a section and is testable in the companion code.

### Code check

The `book/examples/ch14.04-local-models-and-model-routing/` excerpt (14 lines) matches `Route` in `main.go` line for line, except that it leaves out the zero-eligible-routes early return. Results: `gofmt -l .` is clean, and `go vet .`, `go test .` (5 tests), and `go run .` all pass.

### Next step

Persona reviews (step 5) on `draft.md`.
