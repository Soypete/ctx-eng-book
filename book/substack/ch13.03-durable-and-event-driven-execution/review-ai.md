# AI engineer review — Restarting Is Not Recovering

**Would I finish it?** yes. The ambiguous-outcome state and "count effects, not error messages" are worth the read, even though most of it is distributed-systems material I already know.
**Would I share it?** yes. I'd send it to the teammates building our agent runtime who think a LangGraph checkpointer covers this.

## What lands
- "durability is not saving the conversation. It is turning a crash into a known state with a safe next action." That's the right thesis, and it goes after the transcript-as-state habit in agent frameworks.
- Naming the ambiguous outcome as its own state ("Treating it as failure... two emails. Treating it as success... zero") is the most useful idea in the post.
- Crash tests at three points with an effect count is a pattern I'd steal for our eval harness.
- "`Replay`... doesn't take a mailer at all": making it structurally impossible is better than adding a flag.

## Where I got lost or rolled my eyes
- "the commit only succeeds if that version hasn't moved... The model can't reliably infer it from whatever messages happen to be in its prompt." Nobody asks the model to pick a partition key, so this is a strawman. Cut it, or show a real case where an agent ends up deciding ordering.
- `w.Mailer.Send(cp.IdempotencyKey, "Re: "+e.Body)`: the body is deterministic, which hides the one failure mode that's actually agent-specific. In a real recovery the worker could call the model again and get a *different* draft under the same key. That leaves either a provider that rejects it as a conflict or an approval that no longer matches what was sent.
- "This is also why I don't trust the phrase 'exactly-once.'" That's correct, but it's a well-known point. Either credit the prior art (Temporal, Restate, DBOS, the outbox pattern) or tell me what is different about agent runs. Without that, it reads as a relabeled old idea.
- "the fake provider's `Accepted` lookup is exactly the capability you need to confirm your real provider offers." Most email APIs don't offer a lookup by idempotency key. Readers need to hear that the operator path is the *common* case, not the fallback.

## Missing for me
- The model output as a checkpointed artifact: persist the generated draft (plus model, prompt and version) *before* dispatch, and have recovery resend that stored draft, never a regenerated one.
- Multi-tool-call turns: what does the checkpoint look like when the model proposed three tool calls and the crash came after the second?
- One sentence connecting replay mode 2 to evals. Re-running workflow logic against captured tool observations is how we build regression suites.

## Top 3 edits (ranked)
1. Make the code and the checkpoint list show a persisted model draft, and add one sentence saying recovery must never regenerate it. That's what makes this an agent post rather than a queue post.
2. Add a short paragraph on prior art (Temporal/Restate/LangGraph checkpointers) that says what they solve and what they leave to you.
3. Cut the partition-key line about the model, and say plainly that most providers can't answer `Accepted`, so the operator queue is the normal path.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
