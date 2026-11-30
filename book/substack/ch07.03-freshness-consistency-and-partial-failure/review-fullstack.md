# Full-stack engineer review — Fast Is Not Fresh

**Would I finish it?** yes. The Premium-upgrade opening is a bug I have shipped, and the outcome table pulled me past the theory section.
**Would I share it?** yes, with the teammate who owns our support-chat feature and the profile cache behind it.

## What lands
- The opening. "Both lookups finished in milliseconds, so every dashboard said retrieval was healthy" is exactly how this fails in prod: green dashboards, a wrong answer.
- The outcome table. `empty` vs `denied` vs `timeout` vs `invalid` is the kind of thing I can turn into an enum in my service this week.
- "If you paste both into the prompt and let the model pick based on prose, you've made the model the authority for entitlements." That is the line I'd quote in a design review.
- Retry section: one deadline for the whole assembly, don't retry denials. Concrete and correct.
- The diagram caption, "stop is a normal exit", changes how I'd write the handler.

## Where I got lost or rolled my eyes
- The five-times list ("event time, effective time, source version, indexed time, retrieval time"). That's where I slowed down. My Redis profile cache has none of these except a TTL. The post says "a source that can't tell you when its value became true can't satisfy a task that needs to know", and then doesn't tell me what to do about the cache I actually have.
- "For any field that gates an action, read the authority." OK, but that's a synchronous call to billing on every chat turn. What does that do to my latency budget? The post never weighs this, and it's the first thing my lead will ask.
- The Go snippet uses `authority`, `in.MaxAge`, `a.Now()`, and `res` with no type shown. I had to guess what `authority.Effective` is and where it comes from.
- "stop or ask the user". What does the user see? The post treats stop as a pipeline outcome, but in my app it's a UI state, and I don't know what to render.

## Missing for me
- The fix for the opening bug, in app terms: invalidate the profile cache on billing's upgrade webhook, or bypass the cache for entitlement fields. Even one sentence would do.
- A small struct for one planned input (`Name`, `Required`, `MaxAge`, `Sources`) and one manifest entry, so the snippet makes sense on its own.
- One example of a user-facing message for a required-input stop vs a degraded answer.

## Top 3 edits (ranked)
1. Close the loop on the opening: say what the Premium fix looks like in a real service (read billing for entitlement fields, or invalidate on webhook) and what it costs in latency.
2. Show the planned-input and manifest types next to the Go snippet so it works without opening the repo.
3. Cut the five-times list down to effective vs retrieval time in the body, with the rest in one line, and add what to do when a source only gives you a TTL.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
