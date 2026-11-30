# Full-stack engineer review — Don't Search for What You Can Look Up

**Would I finish it?** yes. The Acme opening is a bug I have shipped, and the `ERR-4012` example is concrete enough that I wanted to see how it ends.
**Would I share it?** yes. I'd send it to the team that owns our support chat and the "ask your docs" search box.

## What lands
- The opening. "The search worked. ... The failure happened one step earlier" puts the bug in the routing step, not in the ranking, and that changed how I think about our RAG endpoint.
- The `ERR-4012` analyzer result. A chat log that says "err 4012 again" outranks the runbook. I can picture that in our Postgres full-text search too.
- The SQL block with tenant, account, and as-of date in the `WHERE` clause. I can copy that.
- "'Not found' matters here. It is an answer." We fall back to search on empty results right now.

## Where I got lost or rolled my eyes
- "Classify what a question needs before you pick how to retrieve it." Who does the classifying, and where in my request path? A model call? Regexes? Tool selection? The post repeats the rule but never shows the mechanism, and that is the part I would actually build.
- "Parameterized inputs, row-level policy, transaction isolation, and authorization all decide whether you can use the result." That's four big topics in one sentence. Transaction isolation in particular comes with no reason I should care about it for a read.
- The five questions (Authority, Semantics, Scope, Freshness, Evaluation) read like a checklist from a different post. "Semantics" in particular I couldn't turn into anything concrete. The rest of the draft doesn't come back to them.
- "Combine only when the task needs it" never mentions cost. Three retrievers per message is a latency budget problem, and I'd like one line on that.

## Missing for me
- Code for the route itself. For example, two tool definitions, `get_account_plan()` with no tenant or account argument because middleware fills them from the session, and `search_notes(query)`, plus how the model chooses between them. That would make guideline 3 something I can see.
- What the assistant tells the user when the lookup returns "not found." Is it a message to the user, an escalation, or an error?
- One sentence naming a common fusion method (for example, reciprocal rank fusion) so I know what to search for.

## Top 3 edits (ranked)
1. Add a short code block that shows routing as tool definitions, with tenant and account injected from the authenticated session rather than passed by the model. This is the "what do I change Monday" moment.
2. Cut or shrink the five-questions list, or tie each question to a place later in the post. Right now it's a speed bump between the hook and the good material.
3. Unpack or trim the "parameterized inputs, row-level policy, transaction isolation" sentence, and add one line on the latency cost of running several retrievers on one message.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
