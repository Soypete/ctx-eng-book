# AI engineer review — The Model Proposes. The Harness Commits.

**Would I finish it?** yes. It's short, the opening failure is one I've shipped, and the `transition()` snippet is concrete enough to argue with.
**Would I share it?** yes. I'd send it to the teammate who keeps adding "ONLY mark complete if verified" to the system prompt.

## What lands
- "A prompt is a request, not an invariant." That's the whole post in one line, and it's correct.
- The test "what must remain true when the model is wrong?" is a good sorting rule for what goes in code and what goes in the prompt.
- Testing that a proposal can't smuggle in `evidence_verified: true` is the failure I actually see: models echo field names from the schema they were shown.

## Where I got lost or rolled my eyes
- "The harness is the control plane." Agreed, but this is Temporal, Step Functions and LangGraph's interrupt/checkpoint model under a new name. Without one sentence placing it next to those, it reads as a re-labeled old idea. Say what's different when the caller is a model.
- "`evidence_verified` (set by the validator)." The validator does all the real work here and gets no description. If it's an LLM judge, the problem has just moved down a layer. What does it check: URL fetched, quote matches the source text, claim entailed?
- "does that approval survive a revision?" You ask it, but the code answers it wrong: `replace()` carries `approved=True` forward through every transition. Approval should be tied to a version or an evidence hash, or it goes stale without anyone noticing.
- "two workers can't both commit incompatible updates." Only if the compare and the write are atomic. An in-memory version check is a race. You admit nothing is persisted, but the concurrency claim comes first and the caveat two paragraphs later.

## Missing for me
- How a model output becomes `target: Phase`: a tool call with an enum schema, a structured-output field, parsing free text? That mapping is where unknown names like `published` come from.
- What happens after repeated rejections. Does the run go EXECUTING → VALIDATING → reject over and over until the budget runs out? Show the iteration cap in the transition table or in the loop.
- Any numbers. The failure is invented and the metrics list has no baseline, so I can't tell whether invalid-transition rates are 0.1% or 30% in practice.

## Top 3 edits (ranked)
1. Tie `approved` to the run version or an evidence hash, and have `transition()` reject a stale approval. Right now the code contradicts the post's own failure-path question.
2. Spend one paragraph on what the validator checks and whether it's deterministic. Otherwise "trusted code" covers an untrusted judge.
3. Add one sentence on prior art (workflow engines, LangGraph checkpoints) and what the model-as-caller case adds. Then move "the compare-and-write must be atomic" up next to the optimistic-concurrency claim.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
