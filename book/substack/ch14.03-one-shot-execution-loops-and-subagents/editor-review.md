## Editor Review — book/substack/ch14.03-one-shot-execution-loops-and-subagents/post.md (Post mode, Phase 3)

### Verdict
ship (after one in-place fix below)

Line numbers refer to the fixed `post.md`. Raw helper output: `term-trace.txt` (rerun on
`post.md`). No cold-read subagent in this run; single read.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| agent | L11 | L11 (model proposes action, sees result, decides next) | ok |
| context | L11 | L11 ("everything the model gets to read") | ok |
| one-shot execution | L13 | L13 ("a single model call per task") | ok |
| series / previous post | L15 | L15 | fixed — Astra dropped the backward bridge |
| step / expected step executions | L21 | L21 | ok |
| traces | L21 | L21 ("the logged steps of actual runs") | ok |
| recovery cost / human review cost | L21 | L21 | ok |
| cost per success | L31 | L31 (total cost of evaluated runs / successes) | ok |
| progress rule | L43 | L43 | ok |
| delegation / parent / workers (subagents) | L45 | L45 | ok |
| merge rule | L45 | L45 | ok |
| validation | L45 | L45 ("checks the result against the task's success condition") | ok |
| `RunBounded`, `attempt`, `Observation`, `prev`, `seen` | L51 | L51 | ok |
| output contract / provenance | L78 | L78 | ok |
| `Finding` fields, `Merge` | L80–90 | table + L90 | ok |
| tree | L96 | L96 ("workers can delegate again forms a tree") | ok |
| external effects | L96 | L96 (writes or messages) | ok |
| tail latency | L98 | L98 | ok |
| API | L109 | — | ok for the audience |

No two-names-for-one-thing issues ("worker" throughout after "often called subagents").
No internal references leak (no "chapter," "module," "ledger"). Astra removed
"attenuation" and "quantization" in favor of plain wording, so neither needs a gloss now.

Introduction order: agent → context → one-shot → (bridge) → run cost (steps, traces,
recovery, review) → cost per success → loop + progress rule → delegation/merge rule →
validation (diagram) → code → output contract/provenance → Finding/Merge → tree budget →
concurrency and load testing.

### Findings (most severe first)
1. [cohesion] L15: the rewrite dropped the one-line bridge from the previous post
   (ch14.02, "Correct, Late, and Still Wrong") and named the series only at the end →
   restored a two-sentence bridge with the series link after the one-shot paragraph. **Fixed.**
2. [evidence] Checked every claim against the module: cache behavior, the iteration
   distribution, task slice/evidence scope/output contract, uncertainty, the "another
   vote" point, tree budget, attenuated permissions, capacity failures (queue, cache
   eviction, worker termination), load testing with throughput, tail latency, memory
   high-water marks and failed allocations, and durable workflow state vs serving memory
   all appear in the module. No numbers or citations were added. The "freshness"
   caveat on `Evidence` is a limitation of the example, not a factual claim. ok.
3. [flow] L98: the capacity paragraph compresses the module's memory section to one
   paragraph tied to "more workers"; it now reads as a consequence of delegation rather
   than a detour. ok.
4. [altitude] L51–68: 14-line excerpt matches `RunBounded` in
   `book/examples/.../workflow.go` (one indentation level removed); `prev`/`seen` are
   explained before the code. ok.

### Cohesion with neighbors
- Bridge from previous (ch14.02, retrieval/tool latency) at L15, standalone.
- Series named and linked at L15 and L109; next post (ch14.04, local models and routing)
  pointed to at L109.

### What's working
- The hook pays off in the progress rule and the code's `no_progress` exit.
- The cost-per-success accounting is now explicit about the boundary (recovery included
  → outcome assessed after recovery) and the zero-success case.
- The post is honest about what the example proves (control flow, not model reliability).
- Six imperative guidelines, each traceable to a section.

### Next step
Mark `ready`.
