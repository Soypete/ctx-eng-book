# AI engineer review — Your Agent Is a Workflow in a Trench Coat

**Would I finish it?** yes. The opening bug is one I have shipped, and the run log reads fast.
**Would I share it?** yes. I'd send it to the platform team building our tool-calling harness, not to the research folks.

## What lands
- "The software treated a plausible next move as a decision." That is the right diagnosis, and it is stated better than most framework docs manage.
- The run log is the best part. Each refusal maps to one check, and the replay line shows idempotency working.
- "A proposal written against plan version 2 is stale once version 3 exists." Stale proposals are a real failure that few posts mention.

## Where I got lost or rolled my eyes
- "A naive loop parses free-form text and immediately calls a function." Nobody does that in 2026. Native tool calling and structured outputs already give me typed proposals. My real bug is a well-typed call with wrong-but-valid arguments, and the post spends little time on that.
- "Agents are workflows wearing a trench coat." This is the familiar workflows-versus-agents split and durable-execution thinking (Temporal-style) under a new name. Say so, and say what this post adds.
- "`key` is the idempotency key built from the plan version, step, tool, and exact arguments." So a replan bumps the version, the key changes, and a retry runs the side effect again. A timeout *during* the side effect leaves nothing in `h.executed`, so the retry runs it twice anyway. These are the failure modes I came for, and the post skips them.
- "extra search multiplies cost while picking the same mistake more confidently." The claim is plausible but has no evidence behind it. Cite Tree of Thoughts or LATS, or a measurement.

## Missing for me
- What the model sees after a refusal. Is the refusal an observation? How do you stop it from re-proposing until the budget runs out, and how do you keep tool output from carrying prompt injection into the next context?
- What approval binds to. `h.Approvals["human-approval"]` is a boolean on the step, so the model could publish different content from what the person approved. The approval should hash the artifact.
- Evals. The scripted model proves the checks work. It does not tell me how often a real model recovers after a refusal. Add one sentence on how to measure that.

## Top 3 edits (ranked)
1. Fix or caveat the idempotency key. Keep the version out of the key for side effects, and cover the case where the call was sent but never recorded.
2. Swap the free-form-text strawman for the real case, a typed call with wrong arguments, and show which check catches it.
3. Bind approval to the content being published, and say what the model sees when it is refused.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
