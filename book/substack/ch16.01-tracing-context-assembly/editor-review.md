## Editor Review — ch16.01-tracing-context-assembly/draft.md (Post mode)

### Verdict

**ship** (after in-place fixes, 2026-11-29). Six cohesion findings were fixed in `draft.md` (below); no open cohesion, argument, or evidence findings. Ready for persona reviews.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after fixes. No cold-read subagent was available in this run; the manual read was done as a cold reader would, ignoring the module.

| term | first use | explained at | status |
|---|---|---|---|
| token budget | L10 | L10 ("the cap it sets on how much text one request may send the model") | fixed (was never explained) |
| context | L12 | L12 | explained at introduction |
| run | L10 | L18 ("one request, handled end to end") | fixed (was never explained; L10 use is clear from the hook) |
| trace / span | L18 | L18 | explained at introduction |
| parent/child spans | L18 | L18 | explained at introduction |
| authoritative source | L24 | L24 in context (the current, governing version); L53 reference format makes version concrete | acceptable |
| context assembly | L28 | L28 | explained at introduction |
| candidates / admitted | L28 | L28 | explained at introduction |
| proposal / effect | L45 | L45, now "the model's proposed answer, and the action that actually executed" | fixed (was book jargon) |
| entity resolution | L40 | removed | fixed (unexplained jargon; cut) |
| span link | L47 | L47 | explained at introduction |
| W3C Trace Context | L47 | L47 (link + "documented format") | explained in context |
| OpenTelemetry / semantic conventions | L49 | L49 | explained at introduction |
| companion example, `refund-policy@v7#303874d7`, `Diagnose` | L53 | L53 | explained at introduction |
| `Sampled` / sampling | L53 (code L58) | L53 now introduces the flag and forward-points; L84 defines head/tail sampling | fixed (was used in code before any explanation) |
| `checks`, `has` | L62–64 | L62 code comment; `has` is self-describing | acceptable |
| controlled replay | L76 | L76 | explained at introduction |
| evaluation fixture | L68 / L76 | L76 ("a stored test case with a known right answer") | fixed (was never explained) |
| head / tail sampling | L84 | L84 | explained at introduction |

Introduction order: refund-policy failure (hook) → token budget → context → series bridge → run/trace/span → what a trace can't do (model internals) → three boundary questions → context assembly, candidates vs admitted → diagram → per-boundary instrumentation → span links/propagation → OpenTelemetry as plumbing → companion example and `Sampled` → `Diagnose` excerpt → ordered hypotheses → controlled replay → content in traces → sampling → guidelines → close/next.

### Findings (most severe first)

1. [cohesion, fixed] L10: "token budget" carried the whole hook but was never defined. Added a clause defining it.
2. [cohesion, fixed] L53/L58: the code excerpt branched on `t.Sampled` before sampling appears anywhere (L84). L53 now introduces the flag and points ahead.
3. [cohesion, fixed] L45: "source, interpretation, proposal, and effect" is the module's vocabulary; "proposal" and "effect" were never introduced. Reworded in plain terms.
4. [cohesion, fixed] L18: "run" was used from L10 on without definition. Added a parenthetical at the trace definition.
5. [cohesion, fixed] L76: "evaluation fixture" undefined. Added a one-clause definition.
6. [cohesion, fixed] L40: "entity-resolution" was unexplained jargon not needed for the argument; replaced with "normalization."
7. [cohesion, fixed] L10: the hook said the policy "survived every check," which contradicted the later claim that validation never checked against it. Now says it passed the permission check and was retrieved, matching the trace in the example.
8. [evidence, note] Guideline 3 ("assert both attributes exist on every model span") and guideline 4's test go beyond the module's prose but follow directly from the module's "records both the model requested and the model served" and "prefer identifiers, versions, hashes" points. No numbers or new citations were added; both links (W3C Trace Context, OpenTelemetry spec) come from the module.
9. [argument, note] The module's Lexicon / Semantics / Pragmatics framing is deliberately not named; the three boundary questions at L24–26 carry it in plain words so the post stands alone. Keep it that way in the rewrite unless the series has introduced those terms in a standalone way.

### Evidence and neighbor check

- Module support: trace cannot expose a faithful internal cause; trace the pipeline from authorization through outcome; separate retrieval candidates from admitted evidence; record model requested and served; parent-child spans and span links; W3C Trace Context; OpenTelemetry as plumbing, not the category, with versioned semantic conventions; keep domain records in systems of record; don't put the database in the trace; head vs tail sampling and record the sampling decision; ordered competing hypotheses; controlled replay. All present in the module.
- The refund scenario is explicitly invented.
- Bridges: the previous post (ch15.04) has no draft yet in this parallel run; the bridge was written from its outline (make the task observable before modifying the model) and does not reuse a hook. The close points to ch16.02 (lineage records for sources, transformations, and effects without copying sensitive content), matching that module's outline.
- Code: the 14-line excerpt matches `Diagnose` in `book/examples/ch16.01-tracing-context-assembly/main.go` verbatim, comments included. gofmt clean; `go vet .`, `go test .`, `go run .` pass. The hash `303874d7` in the prose is the real prefix the example computes.
- Length: about 1,490 words (target 900–1,600).

### What's working

- One argument held from hook to close: a trace narrows the failing boundary; it doesn't explain the model.
- The hook's failure is exactly what the diagram, the code, and the first guideline show, so the post has one running example.
- The "Walk the boundaries in order" section turns the module's six-question checklist into something the reader can run.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews (step 5).
