# Full-stack engineer review — Handles, Not Secrets

**Would I finish it?** yes. The `env` story in the opening is something I have seen happen, and the Go snippet showed up before I got bored.
**Would I share it?** yes, with the teammate wiring our support agent to Jira and Stripe, who currently does it with `process.env`.

## What lands
- The opening. "Deleting a folder did not take back any authority" is the line I'll repeat in standup.
- "There is no `/secrets`. Everything in this tree should be safe for the model to read, because sooner or later it will." That is a clear rule I can enforce in code review.
- The `Invoke` snippet. The order of the checks (unknown, revoked, wrong task, then attach) is short enough to copy into my own service.
- The diagram caption, "the secret store connects only to the broker," says what the picture is for in one sentence.
- The Guidelines each come with a test. I can turn them into tickets.

## Where I got lost or rolled my eyes
- "Prefer a trusted proxy, a sidecar, a broker handle, or your platform's built-in workload identity". That is four options with no help picking one. My agent is a Node service on ECS that calls one SaaS API. Which one do I build on Monday?
- "a credential **lease**, a grant to use one secret for one task until it is revoked". Leases normally expire. Does this one have a TTL, or does it last until cleanup? If cleanup crashes, is the handle valid forever?
- The paragraph that starts "Then make recovery observable" lists about 25 things to record, test, and measure in three sentences. My eyes glazed over. It reads like the book's checklist pasted in.
- "One honest limit: UNIX read, write, and execute bits..." This comes out of nowhere at the end of the lifecycle section. It reads like it belongs to the previous post.

## Missing for me
- What a handle looks like in the tool description the model sees, i.e. the actual JSON or text in `tools/`. I would like to see that the model gets `h_5e11cc` and nothing else.
- Where the broker runs in a typical web stack: as an HTTP proxy the executor calls, as middleware, or as a sidecar container. One sentence or a small box in the diagram would do it.
- A plain example of a handle that is not bound to one task, so I can see what the `l.task != task` check prevents in a multi-tenant app (user A's run reusing user B's handle).
- What happens to a handle when the run times out but cleanup never runs: a lease TTL as the backstop.

## Top 3 edits (ranked)
1. Make "Prefer a trusted proxy..." concrete: name the default (for example, an egress proxy or broker that injects the auth header) and show where it sits next to the executor, then give one line on when workload identity is the better choice.
2. Say whether leases expire on their own. Add a TTL so a crashed cleanup does not leave a live handle, and mention it in Guideline 3.
3. Cut the "make recovery observable" paragraph down to the three tests a reader should write first, and move or drop the UNIX permission-bits paragraph.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
