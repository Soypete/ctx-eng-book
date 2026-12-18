# Full-stack engineer review — Your Agent Is a Workflow in a Trench Coat

**Would I finish it?** yes. The opening bug (it publishes a comparison that never ran) is one I could ship next sprint, and the run log shows the fix working.
**Would I share it?** yes, with the teammate who owns our chat feature's tool calling, and in the PR where someone wants to add a framework.

## What lands
- "The software treated a plausible next move as a decision." That is the whole post, and it is the first line I'd quote in a design review.
- The five-step loop reads like request handling: validate, authorize, execute, record. I know where each step goes in my service.
- The run log works because each refusal is one line, and I can read it as a test plan.
- "the model's box has exactly one exit" is the best diagram caption I've read this month.

## Where I got lost or rolled my eyes
- "A naive loop parses free-form text and immediately calls a function." I use OpenAI/Anthropic native tool calling, so I already get JSON with a tool name. The post never says whether native tool calls count as "typed proposals." I think they only cover half of it (no plan version, no step id), but you have to say so, or I decide I'm fine and stop reading.
- The Go snippet starts in the middle of a function: `h.executed`, `key`, `step` come from nowhere. Show the `Proposal` struct and the function signature first. Without them I can't copy anything.
- "Publishing happened once, after a person approved it." How did the approval get in? `h.Approvals[r]` is a map. In my app that is a row, a UI button, and an auth check on who clicked it. One sentence on where approval comes from would do it.
- "authorization before retrieval and again before side effects" is new in the framework list and never explained.

## Missing for me
- The `Proposal` and `Observation` types as a Go struct or TS interface, about ten lines.
- What `h.executed` becomes in prod: a Postgres table with a unique constraint on the idempotency key, written in the same transaction as the side effect (or an outbox). In-memory replay dies with the process, and you told me the process crashes.
- Where the plan row lives, and what happens when two workers race on `plan_version` (optimistic lock?).

## Top 3 edits (ranked)
1. Add the `Proposal`/`Observation` type definitions before the Go snippet, and give the snippet its function signature.
2. Add a paragraph on native tool calling: what it already gives you, and what you still have to add (plan version, step binding, allowlist per task, idempotency key).
3. Add a short "on Monday" mapping: idempotency key as a unique DB constraint, plan as a versioned row, approval as an authenticated API call. Then split the framework checklist into a bulleted list, because right now it's a sentence I skimmed.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
