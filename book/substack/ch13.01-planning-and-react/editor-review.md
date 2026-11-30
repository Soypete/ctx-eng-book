## Editor Review — book/substack/ch13.01-planning-and-react/post.md (Post mode, Phase 3 rerun after Astra)

### Verdict
ship. One cohesion finding (missing bridge from the previous post) was fixed in `post.md` during this pass; nothing worse than minor remains.

### Concept trace (post.md)

| term | first use | explained at | status |
|---|---|---|---|
| agent | para 3 | para 3 ("a model that proposes tool calls in a loop") | ok |
| tool | para 3 | para 3 | ok |
| harness | para 3 | para 3 | ok; one name throughout |
| context | para 3 | para 3 ("the task, evidence, and state put in front of the model") | ok |
| ReAct | "Give the loop places to say no" | same sentence, with Yao et al. 2022 citation | ok |
| typed proposal | same section | same sentence | ok |
| observation | same section | same sentence | ok |
| allowlist | same section | same sentence ("the tools permitted for this task") | ok |
| plan / plan version / stale | "Give the plan somewhere to live" | same section | ok |
| companion example | "Follow the request into code" | link + "scripted proposals and fake tools" | ok |
| proposal budget | same section | same paragraph | ok |
| replay lookup / idempotency key | same section | next paragraph | ok (one sentence gap) |
| provenance | same section | "which recorded call supports which completed step" | ok |
| refinement / branching search / evaluator | closing section | same paragraph | ok |

### Findings (most severe first)
1. [cohesion] Astra dropped the draft's bridge from ch12.04 (workspaces and secrets); the post only bridged forward. → Fixed: one sentence after "The trench coat does not get production credentials" linking the series and the previous post's point without depending on it. → done (Claude)
2. [flow] The `Handle` signature is given in prose rather than in the excerpt; the excerpt is the 8-line `Proposal` struct, which matches `book/examples/ch13.01-planning-and-react/main.go` L41–47. Acceptable; addresses the full-stack reviewer's request for the type. → no action
3. [voice] "Keep the proof smaller than the promise" runs four dense paragraphs of limitations. It answers the data reviewer's durability/freshness points and stays honest; leave as is. → no action

### Cohesion with neighbors
- Standalone: no "as we saw" references; all terms defined in the post.
- Bridge from ch12.04 ("Handles, Not Secrets"): added (finding 1).
- Bridge to ch13.02 (harnesses and state machines) in the close.

### Argument and evidence
- Title claim reached: model proposes, harness decides, shown in prose, diagram, and the run log.
- Only external citation: ReAct (Yao et al., 2022), present in the module. Reasoning-is-not-proof, typed proposal/allowlist/idempotency, plan versioning, refinement vs search with a credible evaluator, and authorization before retrieval and before side effects all trace to module L24–85.
- Numbers are only the example's own output, which matches `go run .` exactly.

### Next step
Mark ready.
