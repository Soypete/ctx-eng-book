# Full-stack engineer review — Your Agent Loop Needs an Exit Policy

**Would I finish it?** yes. The refund story is a bug I could actually ship, and the outcome-classification list maps straight onto the error handling I already write.
**Would I share it?** yes. I'd send it to the teammate who owns our support-bot endpoint, the one with `maxSteps: 25` and nothing else.

## What lands
- The opening. "Fifty times, until `max_iterations` finally ran out" and "That difference matters at 2 a.m." are the pitch. I know that alert.
- The model-can / software-must table. I'd paste it into a design doc.
- The retry taxonomy. Transient, invalid, denied, ambiguous, and permanent is the same split I already use for HTTP clients, so the post meets me where I work.
- The Go `switch`. It's short, real, and it shows `Denied` and `Ambiguous` ending the run without another model call.

## Where I got lost or rolled my eyes
- "The `record` function only counts newly filled required outcomes as progress, and only it can set `completed`." That's the core idea of the post, and it's the one piece of code I don't get to see. The switch shows classification, which I already know how to do. Progress tracking is the new part, and it's hidden behind a function name.
- "Write those down as **required outcomes**." Write them down where? Is that a struct, a JSON schema, a checklist in the prompt? I can't tell what this looks like in my service.
- "Context needs a loop policy too..." This paragraph lands in the middle of the stopping rules and then leaves. It's a separate topic, and "test that the summary didn't drop something" gives me nothing I can run.
- "Global concurrency limits, backpressure..., and a retry budget shared across workers matter alongside the per-loop policy." Four concepts in one sentence with no example. Either show one or cut it to a pointer.
- `r.State = "needs_reconciliation"`. Then what happens? Does it go to a queue, page someone, show the user something? The post stops right where my on-call work starts.

## Missing for me
- A 10-line `RequiredOutcomes` type and the `record` / no-progress check, sitting next to the switch.
- How a terminal state reaches the front end: which HTTP status or response shape goes with `no_progress`, `denied`, and `needs_reconciliation`, and what the user sees for each.
- Where this lives in a Node/TS service. A sentence saying "this is middleware around your tool-call loop" would do.
- One logged terminal-state record (JSON) so I can see what the "different alerts" are built from.

## Top 3 edits (ranked)
1. Show `record` and the required-outcomes struct. Swap in the progress check, or put it next to the switch, so the post's main claim is visible in code.
2. Add a short "what the caller sees" paragraph that maps each terminal state to an API response and to the next owner (retry queue, human, user message), starting with `needs_reconciliation`.
3. Cut or move the context-summary paragraph and compress the circuit-breaker/backpressure paragraph to one sentence with a link, to keep the middle of the post on the loop.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
