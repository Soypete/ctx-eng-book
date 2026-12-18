## Editor Review — ch16.02-prompt-retrieval-tool-lineage/draft.md (Post mode)

### Verdict

**ship** (for persona review) — Phase 1 pass, 2026-11-29. Six cohesion/voice findings were fixed in place in `draft.md` (listed below as resolved); no open cohesion findings. Cold-read subagent not run in this batch; the trace below is a manual top-to-bottom read plus `term_trace.py` output (`term-trace.txt`).

### Concept trace

Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| tool | L10 | L10 ("an application operation the model can ask to run") | fixed (was used in L10 as "tool layer", first explained implicitly at L46) |
| `issue_refund` | L8 | L10 (the refund tool) | ok, explained in context |
| trace | L8 | L12 | used two sentences before its definition; the hook reads naturally and L12 defines it before any argument depends on it |
| span | L12 | L12 | explained at introduction |
| lineage | L14 | L14 | explained at introduction |
| not found / unauthorized / stale / below cutoff / removed by budget | L22–26 | L22–26 | explained at introduction |
| context budget | L26 | L26 | explained at introduction |
| candidate generation / admission | L30 | L30 | explained at introduction |
| compaction | L34 | L34 | fixed (was never explained) |
| manifest | L36 | L36 | explained at introduction |
| digest | L42 | L42 | explained at introduction |
| proposal / receipt | L48 (diagram alt), L52 | L52 | explained right after the diagram; caption is readable without it |
| schema | L52 | L52 | fixed (added "its declared argument types and rules") |
| ambiguous / compensated | L54 | L54 | explained at introduction |
| idempotency key | L56 | L56 | explained at introduction |
| rolling deployment / worker | L56 | L56 | fixed (added a one-clause definition) |
| companion example, `Admit`, `Classify`, `a` | L60–62 | L60–62 | explained at introduction |
| counterfactual replay | L79 | L79 | explained at introduction |
| incident drill | L81 | L81 | explained in context |

Introduction order this piece needs: tool → trace/span → lineage → five retrieval outcomes (context budget) → candidate vs admission → manifest (compaction) → digest → proposal/receipt → effect classes → idempotency key (rolling deployment) → companion code → replay → drill → guidelines.

### Findings (most severe first)

1. [cohesion] L10: "tool layer" used before "tool" was defined; the reader needs it to parse the hook's twist. → Defined tool in one sentence at L10. → **resolved** in draft.
2. [cohesion] L34/L36: "compaction" never explained. → Added a parenthetical. → **resolved**.
3. [cohesion] L40: "governed source records" was internal book vocabulary. → Rephrased to "source records… in the systems whose access and retention rules already apply." → **resolved**.
4. [cohesion] L52: "the tool's schema" assumed. → Added a short gloss. → **resolved**.
5. [cohesion] L56: "rolling deployment" assumed. → Added a one-clause definition. → **resolved**.
6. [evidence/voice] L14: "lineage is the one people skip" was an unsupported generalization not in the module. → Removed. → **resolved**.
7. [argument] Guideline 6 lacked a testable check. → Added "Give the replay environment no credentials for real tools." → **resolved**.
8. [evidence, minor, open] L8/L18: "a couple hundred milliseconds," "eight results," "40 ms" are invented scenario details. L10 labels the incident as invented, which covers them; keep them only while that label stays. → author / Astra.

### Cohesion with neighbors

- Series and bridge: L12 names the series, describes the previous post (tracing) in one standalone sentence, and does not reuse its hook (ch16.01's worked example is an omitted policy; this post opens on a tool effect).
- Next: L93 points to aggregate state, cost, and tail-latency signals (ch16.03).

### Argument and evidence

Every beat in the module outline is covered: manifests and transformations (L34–42), candidate vs admission (L20–30), proposal→receipt as the effect boundary (L46–54), operation identity across rolling workers (L56), replay and incident drills (L79–81). Digest limits and "don't put content in the trace" are carried over from the module without new numbers.

### What's working

- The hook's twist (the trace was accurate, but answered a different question) sets up the thesis in two sentences.
- The five-outcome list with five different fixes makes candidate/admission separation concrete.
- The code excerpt is 9 lines and its test claims match `book/examples/ch16.02-prompt-retrieval-tool-lineage/` (gofmt, vet, tests pass).

### Next step

Persona reviews (step 5).

---

## Phase 3 Editor Review — post.md (Astra rewrite), 2026-11-30

### Verdict

**ship** — one cohesion finding fixed in place; no open findings.

### Concept trace (post.md)

| term | explained at | status |
|---|---|---|
| tool | hook, para 2 ("an application operation the model can ask to run") | ok |
| trace / span | para 3, before any argument depends on them | ok |
| lineage | para 3 | ok |
| retrieval; five absence outcomes; context budget | "The same gap exists on the input side" | ok |
| candidate generation / admission | same section | ok |
| compaction, manifest | "Record what the model was actually sent" | ok |
| transformation, digest | same section | ok |
| proposal, schema, provider receipt | "Follow the operation to the receipt" | ok (receipt now distinguishes acceptance vs completion) |
| idempotency key, worker, rolling deployment | same section | ok |
| effect classes, ambiguous, compensated | same section | ok |
| companion example, `Admit`, `Explain`, `Classify`, `ByKey` | "Make the record testable" | ok |
| counterfactual evaluation, incident drill | same section | ok |
| tail latency | closing line | ok |

### Findings

1. [cohesion] Astra dropped the bridge from the previous post (ch16.01, tracing the pipeline). → Added one standalone sentence before the trace/span definitions. → **resolved**.
2. [evidence] Phase 1 finding 8 (invented timings) is moot: the rewrite has no numbers; the incident is labeled invented. → closed.

### Phase 3 checklist

- Front matter (title, subtitle, module, mood, scheduled) present; ~1,560 words; standalone, no chapter references.
- Diagram: absolute raw GitHub URL with caption; no mermaid block; `diagram-1.mmd` and `diagram-1.png` present and tracked; Astra did not change the diagram.
- Code excerpt: 12 lines, matches `ByKey` in `book/examples/ch16.02-prompt-retrieval-tool-lineage/lineage.go`; gofmt clean, `go vet` and `go test` pass; post links to the folder.
- `## Guidelines`: 6 imperative rules.
- All links absolute; no numbers or citations; claims (receipt as effect boundary, rolling deployment, digest limits, exact replay, incident drills, counterfactual replay) trace to the module.
- Miriah's notes: none in any review (author OK to proceed).
- Thumbnail title matches post title; no re-render needed.
- `substack_draft.py --dry-run` succeeds with a non-empty body.
- Git: only `post.md` (new) and `astra-summary.md` changed in the module folder.
