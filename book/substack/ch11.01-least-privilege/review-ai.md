# AI engineer review — Grant the Task, Not the Assistant

**Would I finish it?** yes — it is short, it admits up front that this is "ordinary least privilege," and the refund injection is the right opening.
**Would I share it?** yes — with teammates wiring MCP servers who still put "only read the document" in the system prompt and call it a control.

## What lands
- "It will not make the model smarter. It makes its mistakes smaller." Honest framing. No claim that permissions fix retrieval or tool choice.
- "Notice that the model's arrow points at the enforcement point, never at the envelope." That one line is the whole post.
- Unexported envelope fields plus `Authorize` on every call is the right shape, and the tests cover the cases I would ask about (cross-tenant, expired, over-budget, summarize-plus-approve).

## Where I got lost or rolled my eyes
- "Policy says what a purpose may do; summarizing a policy document needs read and search." Who decides the purpose is "summarize"? In most agents I build, a model routes the request or plans the steps. If the purpose comes from model output, the model is shaping its own envelope, which breaks the post's central claim. This is the failure mode I have not seen addressed, and the post skips it.
- "Read access can ... carry malicious instructions into context." True, but the post only blocks the *action*. An injected instruction can still tell the model to put sensitive fields from an allowed read into its answer, or into an allowed search query. Least privilege on writes does not stop exfiltration through reads plus output. Say what the envelope does not cover.
- "Measure what you deny and what you wrongly deny." No numbers, no eval setup. How do I build a false-denial eval set? This is where I expect hand-waving, and it shows up here.

## Missing for me
- One paragraph on multi-step agents: is the envelope minted per turn, per plan step, or per session, and what happens when a step legitimately needs to act?
- A direct mapping to MCP: where the enforcement point sits relative to an MCP server, and why the server's own tool list is not the grant.
- The Go snippet does not show `e.calls` being incremented. Show it, or readers will copy a budget that never runs out.

## Top 3 edits (ranked)
1. Add a short section on where "purpose" comes from, and state plainly that it must come from the authenticated request or the app's code path, never from a model's plan or routing output.
2. Add one honest limit: the envelope contains effects, not disclosure through the model's output. Point to output filtering or field-level resource scope as the partial answer.
3. Make the measurement guideline concrete: a small labeled set of legitimate and injected requests, run in CI, reporting deny rate and false-deny rate.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
