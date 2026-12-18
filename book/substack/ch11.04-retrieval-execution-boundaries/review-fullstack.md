# Full-stack engineer review — Read Access Is Not Permission to Act

**Would I finish it?** yes — the $45/$450 refund opener is a bug I could ship next sprint, and the `Commit` snippet pays it off.
**Would I share it?** yes — with the teammate wiring tool calls into our support chat, and in the PR that adds a refund tool.

## What lands
- The opener. "the system runs it, because the assistant was allowed to read that record" is the exact shortcut we take when one service token covers both the lookup and the mutation.
- `a.Effect != e` comparing a plain struct is the most useful line in the post. One comparison catches every changed field, and I can copy it into a Go handler today.
- "The model proposes; the host decides what the request actually contains." That's the Monday rule.
- The guidelines are written as tests, not values. I can turn each one into a ticket.

## Where I got lost or rolled my eyes
- "It should exist only after the host has validated ... what the user actually wants, and any required approval." Where does the `Approval` come from in my app? A confirm button in the UI? A row a human agent writes? The code takes it as a parameter, and that's where my implementation would actually get hard.
- "the host fills amount, recipient, and resource from validated state." The amount is something the user asks for, so it isn't stored state. If the host fills it, from what? I need one sentence connecting the user's confirmation to the amount.
- "Authorization has to reduce the search space before relevance ranking begins." Correct, but in my stack this is just `WHERE tenant_id = $1 AND ...` before `ORDER BY embedding <=> $2`, or Postgres row-level security on the vector table. Say that and I'm convinced in five seconds. As written it sounds like a research problem.
- "ambiguous commits" in the metrics paragraph is never defined. That paragraph is also one long list I skimmed.
- The resource `Version` check is optimistic concurrency, and the `TaskID` check is an idempotency key. Those are names I already know. Use them and I'll trust the rest more.

## Missing for me
- Where `Commit` sits in a request flow: tool-call handler, then executor, then payments service. Is it middleware, a separate service, or a function every mutation handler has to call? Does the diagram show this?
- What to return to the model and the user when `ErrNotApproved` fires. Does the chat say "needs approval"? Re-prompt? I need the UX path.
- A note on how to make "every route goes through the check" true in practice: the payments API accepts only the executor's credential, so the agent's service has no direct client to it.

## Top 3 edits (ranked)
1. Add two or three sentences on where the `Approval` comes from (UI confirm or human approver) and how it binds to the amount the user actually asked for.
2. Ground "filter before you rank" in one concrete query: a tenant/ACL `WHERE` clause or RLS applied before vector similarity ordering.
3. Rename the checks with familiar terms (optimistic concurrency, idempotency key), and cut or define "ambiguous commits" in the metrics list.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
