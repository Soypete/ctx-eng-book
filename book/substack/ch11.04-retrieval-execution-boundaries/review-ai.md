# AI engineer review — Read Access Is Not Permission to Act

**Would I finish it?** yes. The $45/$450 opener is the injection case I actually worry about, and the `Commit` snippet lands fast.
**Would I share it?** yes, with the teammate who wired our MCP tools straight to a service account.

## What lands
- "Retrieved text is evidence. It is not authority." It's the cleanest framing of indirect injection I've seen that leads to a control and not just a warning.
- `a.Effect != e` as struct equality is a nice concrete trick. Binding approval to every protected field is the right idea.
- "It shows this executor enforces the check. It does not show that no other route reaches the refund API." Few posts admit this limit.

## Where I got lost or rolled my eyes
- "An unauthorized record that was scored still shaped the result. It pushed an allowed record out of the top few." With a pointwise scorer and enough overfetch, post-filtering doesn't push anything out. The influence argument holds for listwise or LLM rerankers, score normalization, and leaks through counts or timing. Say which case you mean. As written, it reads as a stretch.
- "Authorization has to reduce the search space before relevance ranking begins." Search engines have called this security trimming for twenty years. Fine, but the AI-specific catch is missing: pre-filtered ANN (HNSW with a selective filter) loses recall badly. Teams post-filter *because* of that. If you don't mention it, they'll ignore the advice.
- `if x.Payments[e.PaymentID].Version != e.Version` followed by "then one refund call." Checking the version and then writing is exactly the time-of-check/time-of-use gap you list two sections later. Unless the refund API takes the version as a compare-and-swap, this check narrows the race but doesn't close it.
- `x.committed[e.TaskID]` is an in-memory map. Idempotency has to live in a durable store, or in an idempotency key the payment API enforces. Otherwise a restart or a second replica replays the task.
- "confirmation or approval evidence": where does the $45 approval come from? If the approval UI shows the model's proposed amount, the human signs off on $450 and the check passes. That's the failure mode I haven't seen addressed.

## Missing for me
- One sentence on approval provenance: who creates the `Approval`, from what source, and why the model can't influence it.
- MCP named as a route. Our tool servers often hold broader credentials than the executor does.
- An eval framing for the metrics. "Unauthorized execution attempts" needs a seeded injection test set, or the number means nothing.

## Top 3 edits (ranked)
1. Say where the `Approval` comes from and make the commit atomic: the version and idempotency key go to the payment API (CAS or idempotency key), not just a check before the call. Right now the snippet has the TOCTOU bug the post warns about.
2. Tighten "filter before you rank": name the cases where post-filtering really leaks (listwise or LLM rerankers, counts), and admit the filtered-ANN recall cost.
3. Name MCP servers and service-account tools in the route inventory. That's where this audience's bypass lives.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
