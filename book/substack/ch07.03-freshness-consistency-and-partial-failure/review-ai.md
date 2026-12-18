# AI engineer review — Fast Is Not Fresh

**Would I finish it?** yes — the Premium/Basic opening is a bug I have shipped, and the outcome table is the most useful thing in the post.
**Would I share it?** yes — with the RAG/agent folks on my team who still treat "retrieval succeeded" as one boolean.

## What lands
- "you've made the model the authority for entitlements." This is the clearest statement I've seen of why "label sources and let the model pick" is a non-answer.
- The outcome table. Separating `empty` from `timeout` from `denied` matters in practice: most RAG stacks collapse all three into "no chunks," and the model then confidently answers from absence.
- "you've written a latency policy, not a correctness policy" about hedged requests to replicas. Short and right.
- Conflicts with no authority stay `conflict` rather than being promoted to fact. That's a good, honest edge case.

## Where I got lost or rolled my eyes
- "Judge freshness on effective time, not retrieval time... a value fetched now but effective two days ago is `stale`." This reads as wrong. If I read billing (the authority) right now and the upgrade became effective two days ago, that is the current truth. Its age doesn't make it stale. Staleness is how far a *copy* lags its authority (index built at 10:00, upgrade at 10:03). As written, Guideline 1 would reject every long-lived, correct entitlement. Either the policy means "time since the source last confirmed this value," or the example needs a different field, such as a price quote that expires.
- "Strong versus eventual consistency is not a setting you pick by waiting longer." Agreed, but this section is distributed-systems 101 renamed. Say what is specific to LLM context. My guess is that the model can't detect inconsistency, so the error passes through silently.
- "quarantine it and surface an integration failure." What does the model see in that case? The post never says how a manifest outcome gets *serialized* (or withheld) when the pipeline degrades.
- "One metric matters more than the rest: incorrect proceed decisions." Where does the ground truth come from in production? Planted faults only measure the faults you thought to plant. Be upfront that this is a test-time metric.

## Missing for me
- Agents. In a tool-calling loop, context is read at step 2 and acted on at step 7. The approval-to-commit version token is mentioned in one sentence, but that gap is where I get burned. A short example would help.
- Vector indexes: deletions and re-embeds lagging the source, and tombstones. That's the stale case most of my readers actually have.
- A snippet showing what the prompt looks like when an optional input degrades.

## Top 3 edits (ranked)
1. Fix the effective-time freshness claim, along with Guideline 1 and the test description. Define staleness as lag behind the authority, or pick a field whose age really does invalidate it.
2. Add one paragraph on agent loops: re-validate gating fields with a version token right before the tool call that commits.
3. State how outcomes reach the prompt (or don't), and call "incorrect proceed decisions" an eval/test metric with planted faults, not a production dashboard number.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
