## Editor Review — ch07.04-hydration-coverage-and-retrieval-success/post.md (Post mode, Phase 3)

### Verdict

**ship** — Phase 3 pass on Astra's `post.md`, 2026-11-29. Four findings, all fixed in `post.md`; no open cohesion, argument, or evidence findings. No Miriah's notes were given in any review (author OK to rewrite without notes); `astra-summary.md` is empty. Cold-read subagent not run (batch run); the manual trace below substitutes for it.

### Concept trace (line numbers refer to `post.md` after fixes)

| term | first use | explained at | status |
|---|---|---|---|
| context | L11 | L11 | explained at introduction |
| retrieval | L9 (plain sense) | L11 | ok |
| series / previous post | L13 | L13 (one-line bridge from "Fast Is Not Fresh") | fixed (bridge in was missing) |
| slot, authority | L21 | L21 | explained at introduction |
| plan version | L30 | L30 | explained at introduction |
| hydrated, contract | L32 | L32 (contract parts glossed in plain language) | explained at introduction |
| hydration coverage | L38 | L38, as a proposed metric | explained at introduction |
| policy gate, degrade | L44 | L44 | explained at introduction (before diagram at L46) |
| typed outcomes | L52–63 | each list item | explained in context |
| context budget | L63 | L63 | explained at introduction |
| assembly manifest | L71 | L71 | explained at introduction |
| `Slot`, `hydrated` (code) | L84 | L84 | explained in context |

Introduction order: context → retrieval → availability vs. readiness → series bridge → slot + authority → plan version → hydrated/contract → hydration coverage → required/optional pairs → policy gate (proceed/degrade/stop) → diagram → typed outcomes → assembly manifest → code → tracing and alerts → what the model is told → limits → guidelines → close.

### Findings (most severe first)

1. [cohesion, fixed] L13: Astra dropped the series mention and the bridge from the previous post. Added one line naming the context engineering series and bridging from ch07.03 ("Fast Is Not Fresh") without depending on it.
2. [flow, fixed] L9 vs. L17: the hook said every call succeeded and the policy was "missing", then L17 repeated "zero basis for authorizing the refund" for a different scenario (two of three sources succeeded). The hook now matches the module and the companion example (all calls returned; the policy payload had no current refund rule), and L17 no longer repeats the hook's sentence.
3. [cohesion, fixed] L125: "the source inventory" was internal framing from the module. The close now says the next post goes outside our own systems, to Wikipedia and the open web, matching ch07.05's title.
4. [voice, fixed] L36: "stale projections" was unexplained jargon; now "stale copies".
5. [evidence, note] Every number and claim traces to the module: the four refund slots, `2/3 required`, `1/1 optional`, the outcome list, tracing fields, alerting on consequences, capability signal to the model, failure-injection tests, and the limits paragraph. No new citations or numbers crept in.

### Phase 3 checklist

- Front matter present (title, subtitle, module, mood, scheduled); ~1,540 words of prose (in range); no "as we saw in Chapter N".
- Diagram: `diagram-1.png` embedded by absolute raw GitHub URL with a caption; no ```mermaid block; `.mmd` and PNG both exist and are tracked; diagram unchanged by Astra.
- Code excerpt is 13 lines and matches `coverage` and `decide` in `book/examples/ch07.04-hydration-coverage-and-retrieval-success/hydration.py` verbatim; the post links to the folder. Python example: `py_compile`, `python3 hydration.py` (`calls returned: 4/4`, `required covered: 2/3`, `decision: stop`), and `python3 -m unittest -v` (7 tests) pass. Not Go, so no `go.mod`.
- `## Guidelines` has six imperative rules, each traceable to a section.
- All links absolute. `scripts/substack_draft.py --dry-run` succeeds with a 41-node body.
- Title matches `thumbnail.html`; thumbnail not re-rendered.
- Astra's changes: only `post.md` (new, untracked) in the module folder; `astra-summary.md` is empty.

### Next step

Mark ready.

---

## Editor Review — ch07.04-hydration-coverage-and-retrieval-success/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Seven cohesion findings were fixed in the draft (below); no open cohesion, argument, or evidence findings. Cold-read subagent not run (no subagent tool in this batch run); the manual trace below substitutes for it.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| context | L16 | L16 ("everything the application puts in front of it for one request") | explained at introduction |
| retrieval | L5 (hook, plain sense) | L16 | ok; the hook uses it in its ordinary sense |
| dependency availability | L18 | L18 (calls responding) | explained at introduction |
| slot | L26 | L26 | explained at introduction |
| authority | L26 | L26, now "(the system of record)" | fixed (was an undefined term of art) |
| plan version | L35 | L35 | explained at introduction |
| hydrated / contract | L37 | L37 (the contract's parts are listed in the same sentence) | explained at introduction |
| hydration coverage | L39 | L39, with "proposed metric, not an industry standard" | explained at introduction |
| policy gate / degrade | L50 | L50 | fixed (gate and "degrade" were first used in the diagram caption and the code section) |
| typed outcomes (`satisfied` … `excluded`) | L60–67 | each list item | explained in context |
| context budget | L67 | L67, now "(the cap on how much you send the model)" | fixed (was never explained) |
| assembly manifest | L73 | L73 | explained at introduction |
| companion example, `Slot`, `hydrated` | L75–92 | L75 and the prose around the excerpt; `hydrated` defined at L37 | explained in context |
| host | L101 | L101 | explained at introduction |
| capability note | L101 | example quoted inline | explained in context |

Introduction order: context → retrieval → availability vs. readiness → slot + authority → plan version → hydrated (contract) → hydration coverage (proposed metric) → required/optional pairs → policy gate (proceed / degrade / stop) → diagram → typed outcomes → assembly manifest → code → tracing and alerts → host + what the model is told → limitations → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L50/L52: the diagram caption and the code section relied on "the gate" and "degrade" before either was introduced. Added a short paragraph after the coverage pairs that names the policy gate and defines proceed / degrade / stop.
2. [cohesion, fixed] L26: "authority" was used as a term of art without explanation. Now glossed as the system of record.
3. [cohesion, fixed] L67: "context budget" never explained. Now glossed inline.
4. [cohesion, fixed] L39: "the book" assumed the reader knew there was a book. Now "my book on context engineering".
5. [cohesion, fixed] L107: "the pipeline" was an unintroduced internal term; replaced with "retrieval", which the post defines.
6. [cohesion, fixed] L109: "split the series" collided with the Substack series. Now "split the chart at the version boundary".
7. [cohesion, fixed] L115: guideline 1 said "task version" while the body says "plan version". Unified on "plan version".
8. [evidence, note] L22: "Two of three sources, 67%" is arithmetic on the module's own refund example, and L44–48's `2/3`, `1/1`, `2/2 required, 0/3 optional`, and `40%` are the module's examples. "Ten irrelevant documents" (L20) is illustrative. No external numbers or citations.
9. [evidence, note] The post keeps the module's required qualification that hydration coverage is a proposed metric (L39), and the limitations section (L105–111) matches the module's: no within-slot relevance, recall, correct model use, or action safety; plan-version-dependent denominators. The curriculum anchors (RAGAS / DeepEval READMEs) were intentionally left out as internal references; the retrieval-vs-generation split they support is kept in plain words at L107.

### Neighbor check

- Series: names the context engineering series at L12 with a link.
- Bridge in: the ch07.03 draft did not exist at drafting time (parallel batch), so the bridge was written from its outline ("whether stale, conflicting, or unavailable state should stop a request"). It does not depend on that post. The hook (all calls succeed, invalid policy payload, 100% dashboard) differs from ch07.01's (timeout turned into an empty list) and from ch07.03's outlined freshness/partial-failure framing.
- Bridge out: L123 points to ch07.05 (Wikipedia and the open web, where rank says little about trust), matching its outline.

### Code

- 13-line excerpt at L78–90 matches `book/examples/ch07.04-hydration-coverage-and-retrieval-success/hydration.py` (`coverage` and `decide`) verbatim.
- `python3 -m py_compile hydration.py test_hydration.py`, `python3 hydration.py`, and `python3 -m unittest -v` pass (7 tests). The run prints `calls returned: 4/4`, `required covered: 2/3`, `decision: stop`, which is the claim the post makes at L93.

### What's working

- One argument held from hook to close: call success measures dependencies, coverage of declared slots measures readiness.
- The `2/3 required` example lands the "not 67% of a basis, zero" point concretely, and the code proves it.
- Seven imperative, testable guidelines, each traceable to a section.
- Honest limits section that keeps the proposed-metric framing.

### Next step

Run the three persona reviews (step 5) on `draft.md`.
