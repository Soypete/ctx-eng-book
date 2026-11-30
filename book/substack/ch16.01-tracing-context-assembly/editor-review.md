## Editor Review — ch16.01-tracing-context-assembly/post.md (Post mode, Phase 3)

### Verdict

**ship** (2026-11-30). Astra's rewrite of `post.md` holds the single argument and defines every term at first use. One cohesion finding (missing bridge from the previous post) was fixed in place. No open cohesion, argument, or evidence findings.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md`. Line numbers refer to `post.md` after the fix.

| term | first use | explained at | status |
|---|---|---|---|
| token budget | L11 | L11 ("the cap on how much text it sends the model") | explained at introduction |
| context / context assembly | L13 | L13 | explained at introduction |
| run / trace / spans | L21 | L21 | explained at introduction |
| authoritative source | L23 | L23 ("the source that governs this task") | explained at introduction |
| candidates / admitted context | L25 | L25 | explained at introduction |
| ranking vs budget selection | L31 | L31 | explained at introduction |
| provenance | L35 | L35 ("where the evidence came from") | explained at introduction |
| OpenTelemetry | L41 | L41 (link + "tracing APIs and data models") | explained in context |
| W3C Trace Context / span links | L43 | L43 | explained at introduction |
| companion example, document reference, `Body` hash | L47–49 | L47–49 | explained at introduction |
| span/attribute names | L53–60 | table, mapped to the example | explained at introduction |
| `Diagnose` | L62 | L62 | explained at introduction |
| controlled replay / evaluation fixture | L77 | L77 | explained at introduction |
| sampling, head/tail | L83 | L83 | explained at introduction |
| `Sampled` | L85 | L85 | explained at introduction |

Introduction order: refund hook → token budget → context, context assembly → bridge from previous post → thesis → run/trace/span → three boundary questions → candidates vs admitted → diagram → ranking vs budget → per-boundary instrumentation → OpenTelemetry, W3C Trace Context, span links → companion example and attribute table → `checks` excerpt → controlled replay → governance and sampling → guidelines → close/next.

### Findings (most severe first)

1. [cohesion, fixed] Astra dropped the draft's bridge from the previous post (ch15.04, "Your Diagnosis Should Outlive the Model"). Added one paragraph after the context definitions (L15) linking the series and restating the prior argument: make the task observable before fine-tuning or swapping a model.
2. [evidence, note] The attribute table (L53–60) was checked against `refundRun` in `main.go`: span names, attribute keys, and values match, including FAQ-then-policy order at retrieval and `:budget` on the excluded policy.
3. [evidence, note] "Its tests also check that retrieving an older version produces a retrieval failure" matches `TestStaleVersionIsARetrievalFailure`. The `unknown` report for unsampled runs matches `TestUnsampledRunIsUnknownNotAbsent`.

### Evidence and neighbor check

- Module support: trace cannot expose a faithful internal cause; candidates vs admitted; ranking and budget selection (module checklist item 4); authority, provenance, freshness, jurisdiction, sensitivity; transformation versions; model requested and served; versioned semantic conventions with varying stability; systems of record linked from telemetry; W3C Trace Context; span links; head vs tail sampling, metrics vs retained traces; "no trace found" is not "event did not occur." All present in the module. No numbers or new citations were added.
- The refund scenario is explicitly invented.
- Bridges: from ch15.04 (now added) and to ch16.02 ("lineage records that connect sources, transformations, and effects"), which matches the ch16.02 post's topic.
- Code: the 7-line excerpt matches `checks` in `book/examples/ch16.01-tracing-context-assembly/main.go` verbatim. gofmt clean; `go vet .`, `go test .`, and `go run .` pass; `go run .` prints `run-42 -> assembly: retrieved but not admitted to the model input`.
- Length: about 1,450 words (target 900–1,600).
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.

### What's working

- The rewrite sharpens the method's limits: ranking is not invented as a cause, a passing reference check is not proof the model used the evidence, and transformation tracking is called out as beyond the example.
- The attribute table makes the example's trace legible without pasting the program.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`.
