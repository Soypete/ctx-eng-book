# Full-stack engineer review — Grant the Task, Not the Assistant

**Would I finish it?** yes. The refund-on-order-1042 opening is the kind of bug I can picture in my own support tool, and the Go `switch` shows me the check is something I can actually build.
**Would I share it?** yes, with my team lead and whoever owns our auth middleware, as a "before we ship the assistant's write tools" read.

## What lands
- "It will not make the model smarter. It makes its mistakes smaller." That is the pitch I would give my PM.
- Model / tool / host split up front. I can map "host" straight onto my API server.
- The `Authorize` snippet. Five cases, one audit append, and I could port it to TypeScript in an afternoon.
- "Unexported fields, so nothing outside `Derive` can construct or widen one" is a concrete, typed answer to "the model can't mint a grant."
- The diagram caption ("the model's arrow points at the enforcement point, never at the envelope") makes the picture worth stopping on.

## Where I got lost or rolled my eyes
- "the service account behind the assistant could also approve refunds, because the person it was working for could approve refunds." Is the problem a shared service account or user-level delegation? Those are different fixes in my stack, and the post never says which one I have.
- "Policy says what a purpose may do." Where does *purpose* come from at request time? My route handler knows the user and the endpoint. Is purpose the endpoint, a field the frontend sends, or something the model picks? If the model picks it, the whole envelope is back under the model's control. This is the gap I would hit on Monday.
- "## Least privilege is not one mechanism" reads like a list of acronyms, and then the last line tells me RBAC/ABAC are next week anyway. It slows the post right before the practical part.
- "Measure ... how long revocation takes to land": the example says it doesn't handle revocation, so I have nothing to measure against.

## Missing for me
- A short "where this lives in a normal web app" picture: request -> auth middleware (actor) -> route sets purpose -> `Derive` -> tool executor calls `Authorize` -> DB with row-level security. One paragraph or one diagram.
- What the model sees when a call is denied. Does it get an error string back? Retry? Does the user see "I can't do that"? That is the UX question my designer will ask.
- Rough cost: is `Authorize` per tool call in-process (microseconds) or a network hop to a policy service?

## Top 3 edits (ranked)
1. Say explicitly where *purpose* comes from: set by the host from the route or feature the user invoked, never by the model. One or two sentences right after "Policy says what a purpose may do." Without this, a reader can build the envelope and still let the model choose its own scope.
2. Add a short "on Monday" mapping of the envelope onto an ordinary request path (middleware, route, tool executor, DB role/RLS), and say what the denied call returns to the model and the user.
3. Cut or shrink "Least privilege is not one mechanism" to two sentences, keeping only the bearer-token test, since the next post covers the mechanisms.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
