# Full-stack engineer review — Every Call Succeeded. The Context Didn't.

**Would I finish it?** yes. The 100%-green-dashboard opener is a bug I've shipped, and the slot list is short enough to try in my own code.
**Would I share it?** yes, with the teammate who owns our support-bot backend and our on-call channel, because the "alert on consequences" part is for them.

## What lands
- "Not 67% of a basis. Zero." That line kills the blended-ratio idea for me.
- The slot table in plain text. I can already see it as a TS type or a config object next to my route handler.
- The typed outcome list. I'd been treating `denied`, `timeout`, and "200 with an empty body" as the same error.
- `decide()` is ten lines, and I could paste it into a service today.
- "A single request that proceeds with an unsatisfied required slot is an incident." That's an alert rule I can write.

## Where I got lost or rolled my eyes
- "A slot is **hydrated** ... only when a result meets its contract: the right customer, the expected schema, fresh enough, with a known source." This is the hard part, and the code skips it. `s.hydrated` is just a bool that already has a value. I want to see the function that sets it.
- "Coverage should come from the **assembly manifest**". I can't picture this. Is it a JSON blob I log for each request? A span attribute? Where does it live?
- The **host** gets defined in the second-to-last section, but it's the thing making decisions the whole way through. Define it earlier or just say "your app."
- "Version the plan with the metric." I see why, but I don't know what a plan version looks like in a repo. Is it a constant? A file? A migration?
- Latency never comes up. If the policy slot will force a `stop`, can I fail fast instead of waiting on the other three calls? That's my first question on Monday.

## Missing for me
- A `hydrate(slot, response) -> outcome` example with real checks: customer ID match, schema validation, a `max_age` comparison.
- One sample assembly manifest for the opening request, about 15 lines of JSON, showing 4/4 calls and 2/3 required.
- Where this goes in a request lifecycle. Middleware? A step before the model call? A short sequence of handler, fetch, hydrate, gate, model would answer it.
- A note that this works the same way in TypeScript or Go. The Python-only example makes it look language-bound.

## Top 3 edits (ranked)
1. Show the contract check that turns a response into `satisfied` or `invalid`. The post rests on "a 200 isn't hydrated," so the code needs to prove it, not assume it.
2. Add a sample assembly manifest for the refund request so "compute it from what reached the model" is concrete.
3. Add two sentences on latency and fail-fast: when a required slot fails, does the gate stop right away or wait for every source?

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
