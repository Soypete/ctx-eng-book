# AI engineer review — Concatenation Is Not a Pipeline

**Would I finish it?** yes. The opening hooks me, and typed outcomes plus role budgets are things I'd actually steal.
**Would I share it?** yes, with the teammate whose RAG builder is `"\n\n".join(chunks)[:N]`. Not with my evals lead, because the post has nothing for them.

## What lands
- "a failed lookup looks exactly like a lookup that found nothing." This is the real bug, and most frameworks still ship it. `empty` vs `timeout` is the most useful line in the post.
- "It is arrival order with a nicer name". Fair hit on per-source top-k.
- "If the model can read a record's access list, the record has already been disclosed." Correct, and people get it wrong.
- Testing the assembler with fixtures and no model is the right seam.

## Where I got lost or rolled my eyes
- "Every stage writes to the manifest." That's tracing. LangSmith, Langfuse, and the OpenTelemetry GenAI conventions already record retrieval spans. Say what the manifest adds (exclusions with reasons, policy version, context hash) that a trace doesn't, or I'll file it under re-labeled.
- "For a refund request, the policy and the order's eligibility are *required*". Then the manifest example lists only `refund_policy` and `support_history`. Where did eligibility go? "Abbreviated" doesn't cover dropping a required source from the example meant to prove the record tells the truth.
- "Keep raw relevance scores out of the prompt, because a ranking score is not a probability". Plausible, but there's no evidence. Does showing scores hurt answers, or is that just your instinct?
- "Wrap each item in a delimiter and label its source". Delimiters are a weak injection defense, and you half-admit it. Say plainly that the boundary is tool permissions, not formatting.

## Missing for me
- **Agents.** The post assumes one plan, then one prompt. My systems retrieve mid-loop through tool calls. Is the plan made once per tool call or once per task? Who owns the budget across turns?
- **Evals of the policy itself.** Fixtures prove the pipeline follows the plan. They don't prove the reservations are good. What if the right answer was in an optional ticket that got capped? One sentence on measuring answer quality against budget settings would help.
- **Ordering inside the window.** Placement matters (lost-in-the-middle). Does the required policy go first, last, or next to the question?
- **The user-facing stop.** "No prompt at all" is right, but what does the customer see?

## Top 3 edits (ranked)
1. Add the eligibility source to the manifest example, or rewrite the plan text so the two match. Right now the post's own receipt contradicts it.
2. Add two sentences saying how the manifest differs from an ordinary trace or span, and name the existing tools so readers know you've seen them.
3. Add a short paragraph on agentic retrieval: does the plan-and-budget model hold when the model chooses tools mid-loop?

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
