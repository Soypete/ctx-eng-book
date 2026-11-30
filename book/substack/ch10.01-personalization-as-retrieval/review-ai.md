# AI engineer review — Memory Is Not an Authorization Model

**Would I finish it?** yes. It's short, the opening failure is one I've seen in an actual incident review, and the Go switch is concrete.
**Would I share it?** yes. I'd send it to the platform team building our agent memory layer, but with a note that it skips the part where agents lose the most data.

## What lands
- "A sentence in a prompt cannot un-run a query." This is the best line in the post and it shuts down the "just tell the model" approach.
- "The model may choose the resource type. It does not get to choose the person." Dropping identity fields from the tool call is the right default, and the `user:207` test shows it working.
- "Read permission is not use permission," with the household inference as the example. That inference is new data, and most memory systems I've looked at store it with no purpose label at all.
- The honest scope note: "It does not prove your cache, your search index, or a tool with a broader service credential does the same."

## Where I got lost or rolled my eyes
- "Personalization is a data-access decision before it is a generation problem." Agreed, but this is row-level security plus the confused-deputy problem, and both are decades old. The post never says so, and it never says what is actually new for LLM systems. A skeptical reader will think "relabeled IAM."
- "Lets old context expire." Expire from where? Once a fact enters the context window, it ends up in conversation history, rolling summaries, prompt caches, and agent-written memory. The post's examples are all at retrieval time, and none of them covers that.
- "Label them as inferred and never widen their permitted uses." Who does the labeling? If the model writes the inference to memory, the model is setting the provenance labels, and that contradicts "It must never establish who the user is or grant itself access."
- "The model may choose the resource type." Resource type is still something an attacker can steer. A prompt injected into a support ticket could push the model to ask for `payment_method` instead of `shipping_address`. One sentence on how purpose limits which resource types are allowed would close that gap.

## Missing for me
- A write-path example: the agent saves a memory derived from two facts with different purposes, and the stored memory gets the intersection of their purposes.
- Revocation after retrieval: consent is withdrawn mid-conversation. What happens to the summary that already includes the address?
- One line on how to eval this: a leak test suite run against the full agent loop, not just the adapter unit tests.

## Top 3 edits (ranked)
1. Add a short section on derived context: summaries, agent-written memory, and conversation history have to keep the purpose and tenant labels of their sources. That is the failure mode specific to agents, and it's where "memory" in the title actually bites.
2. Name the prior art in one sentence (row-level security, confused deputy) and then say what LLMs change: the caller is untrusted, and its output becomes new data.
3. Say that purpose should limit which resource types the model can request, so "the model may choose the resource type" can't be exploited through prompt injection.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
