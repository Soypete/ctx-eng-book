# Full-stack engineer review — Memory Is Not an Authorization Model

**Would I finish it?** yes — the opening bug is one I could ship next sprint, and the envelope JSON is something I can paste into a PR description.
**Would I share it?** yes — with the team that owns our support chat and whoever reviews our tool-calling middleware.

## What lands
- The opening. "A sentence in a prompt cannot un-run a query" is the line I'll quote in code review.
- The envelope JSON plus "If the model's proposed call includes `"user_id": "user:207"`, the host drops it." That is a concrete Monday change: strip identity fields from tool args, rebuild from `req.session`.
- "Decide anywhere, enforce at every door" matches how our data actually sprawls (Postgres, Redis, a search index, two internal APIs).
- Guidelines are written as tests. Guideline 2 ("same user ID in two tenants") is a test I don't have.

## Where I got lost or rolled my eyes
- "I sort those into three layers I use across the whole series. **Lexicon**... **Semantics**... **Pragmatics**..." This is the part I skimmed. The layers never come back by name, so they read as theory that doesn't land in code.
- "The store's retrieval adapter checks each candidate fact against it." So I fetch candidates and then filter in app code? In prod that means pulling other tenants' rows into my process. With vector search it's worse: you take the top-k and then filter, and the user gets an empty answer. I want the tenant and subject in the `WHERE` clause or the index filter, with the in-app check as a second line of defense. The post doesn't say which.
- "The **principal** is the authenticated person." In our support tool a human agent is logged in, acting for a customer. Who is the principal there, and where does the customer ID come from if not from the model or the agent's typing? This is the most common real setup, and the post skips it.
- "You will see **ABAC**... recommended a lot here." The paragraph is balanced but ends in "pick what fits", so I don't come away with anything to do.

## Missing for me
- The ten lines that build the envelope from a session: middleware or a handler, in any language. That's the actual change in my service, and it's described but not shown.
- What the model gets back on a denial. An error string? An empty result? Does it tell the user "I can't see that"?
- Caching: the post says retest from cached results but doesn't say to key the cache on the envelope (tenant + principal + purpose).
- How `purpose` gets picked in code. Per route? Per tool? A one-line example would do.

## Top 3 edits (ranked)
1. Say plainly that tenant and subject belong in the query or index filter, not only in a post-fetch check, and name the top-k-then-filter failure.
2. Add a short envelope-builder snippet (session in, envelope out, model args stripped), and show where `purpose` comes from.
3. Cut or shrink the lexicon/semantics/pragmatics paragraph, and use the space for the staff-agent-acting-for-customer case.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
