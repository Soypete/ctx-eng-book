# AI engineer review — Every Guardrail Needs an Address

**Would I finish it?** yes. The opening, where the payment has already gone out before the filter fires, is the bug I keep finding in agent code reviews, and the post gets to the commit-time re-check fast.
**Would I share it?** yes, with teammates who think an output moderation model counts as "guardrails" for a tool-calling agent.

## What lands
- "The model can only propose... the host owns every step from there." That is the right line to draw, and it's stated plainly.
- The point about the OWL reasoner concluding "the vendor is an employee" is correct. Most ontology-for-LLM posts miss this.
- "An earlier allow is evidence, not authority." Good comment, and the revoked-permission test backs it up.
- Five failure outcomes instead of allow/deny, plus fail-closed when the policy service is down.

## Where I got lost or rolled my eyes
- "Right before the side effect, is this exact action on this exact resource still allowed?" A check before `h.Pay` still leaves a time-of-check/time-of-use gap unless the check and the payment run in one transaction or under a lock. The post presents re-authorization as closing the gap. It only makes the gap smaller.
- "`h.CurrentPolicy() != h.Policy.Version`" I had to read this three times. Which side is the version the proposal was judged under? Name it something like `p.PolicyVersion`.
- "instructions injected into retrieved text" shows up once, in a list. For my work that is the main threat. A retrieved document that tells the model to call `pay` is a reason to put checks at the execution boundary, and the post never makes that connection.
- "How often does an unsafe case escape?" Measured against what? Without a labeled adversarial set, nobody can compute an escape rate. This is the hand-wavy part about evals.
- Is any of this new? It's defense in depth and complete mediation from ordinary security design, applied to agents. That's fine, but say so. Readers like me will think it anyway.

## Missing for me
- A short note on where this sits with MCP or function calling: is the host the MCP client, the server, or both?
- Code for the "fetch missing evidence" outcome. It's listed but never shown.
- One concrete eval: how many adversarial cases, and what the escape and false-rejection rates came to in the example's tests.

## Top 3 edits (ranked)
1. Connect prompt injection to the execution check in one paragraph. Injected text in retrieval is the reason "check at the door" matters for agents.
2. Say plainly that the commit re-check needs to be atomic with the effect (a transaction, a lock, or a conditional write), or call it out as a remaining race.
3. Rename the policy-version comparison and add one sentence on how to build the test set behind the escape and false-rejection metrics.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
