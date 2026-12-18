# Full-stack engineer review — Correct, Late, and Still Wrong

**Would I finish it?** yes. The spinner opening is a bug I've shipped, and the Required/Optional/Deferrable split is something I can put in a service this week.
**Would I share it?** yes. I'd send it to my team's backend channel, and to whoever owns our chat feature's timeout settings.

## What lands
- The opening, "The answer was correct. It was also useless, because nobody was there to read it." I've seen that log line and that support ticket at the same time.
- "Budget the critical path, not the sum." Anyone who has read a waterfall in the browser devtools gets this right away.
- The 97×400 ms / 3×4 s numbers. Mean 508 ms against a p99 of 4 s is the slide I'd put in front of a manager.
- The `Assemble` switch. It's short, readable, and it shows how fail closed differs from omit-with-reason. That's the Monday change.
- Putting tenant and policy version in `CacheKey`, with a test. That's the cache bug that would actually page me.

## Where I got lost or rolled my eyes
- "each under its own deadline nested inside the request's deadline." That's the core mechanism, and I never see it. The snippet starts after the timeouts have already happened. I'd want the `context.WithTimeout(ctx, ...)` line, and to know what a front end sends so the server knows the client's deadline.
- "Retrieval cost starts before the query." This section is a list of nouns (parsing, chunking, embedding, dedup, refresh, deletion propagation...). No number, no code, and no change I can make. It's where I started skimming.
- "Extra candidates are waste only when they fail to improve a required outcome." I read it twice. What's a "required outcome" here? It sounds like the Required policy, but I don't think that's what's meant.
- "ten reads with a small retry rate cost 10.5 invented units ... costs 25." Without the inputs I can't check the formula against those numbers. Give me the refund's values.
- "the chat client gives up before the model writes a word." The client-side half of this never comes back: streaming a partial answer, showing "still checking shipping," and timing out the client longer than the server's deadline.

## Missing for me
- A trace or waterfall picture showing the critical path, with the stage names from the tracing paragraph. The diagram shows policy, not time.
- The deadline-propagation code: request ctx, then a per-source ctx, then the `errgroup` or channel fan-out.
- One line about what the user actually sees when an optional source is omitted. Does the answer say "I didn't check the help center"? Show the sentence.

## Top 3 edits (ranked)
1. Show the nested deadline in code (`context.WithTimeout` for the request and each source, then the concurrent fan-out) ahead of the `Assemble` switch, plus a sentence on making the client timeout longer than the server deadline.
2. Cut "Retrieval cost starts before the query" down to two sentences, or tie it to a single concrete number or decision. Right now it's theory that never reaches code.
3. Show the refund-call inputs plugged into `expected_tool_cost`, so the 25 vs 10.5 comparison can be checked.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
