# Full-stack engineer review — Every Guardrail Needs an Address

**Would I finish it?** yes. The $900 opening is a bug I could ship next sprint, and the five-boundary list reads like a code review checklist.
**Would I share it?** yes, with the teammate who just added a "moderation step" to our chat feature's response handler.

## What lands
- "It was simply standing at the wrong door." My team's guardrail is a regex on the final reply. This sentence is the whole argument.
- The five boundaries (input, retrieval, output, execution, postcondition) map onto layers I already have: middleware, query layer, handler, transaction, audit.
- "The model can only propose" and the host owning every step after that. That's the mental model I needed.
- Idempotency key plus re-checking at commit. This is normal payments hygiene, and seeing it applied to tool calls makes it land.
- "No decision means no action" is easy to remember for the policy-service timeout case.

## Where I got lost or rolled my eyes
- "`h.CurrentPolicy() != h.Policy.Version`" Both sides come from the host, so it looks like the host is comparing itself to itself. I expected the version the proposal was approved under, something like `p.PolicyVersion`. I also don't know where `key` comes from. I copy snippets, so this is the line I'd get wrong.
- "Ontology languages like RDFS and OWL were built for inference... the reasoner may conclude the vendor is an employee." I don't run a reasoner, and this is where I started skimming. Then "A graph query can confirm..." comes in with no setup.
- "Give each check an explicit list: reject, ask the user to clarify, fetch missing evidence..." Six outcomes, but the post never says what the frontend gets back. Is "clarify" a 4xx, a chat turn, or a status field?
- "How long does a policy decision take?" You ask, but you don't give me a budget. Re-authorizing at commit adds a round trip to every tool call.

## Missing for me
- A short mapping from boundaries to a normal web stack: auth middleware at input, Postgres row-level security or a scoped query at retrieval, schema parsing (zod or Go structs) at output, a DB transaction at execution.
- One line on returning non-allow outcomes to the UI.
- A rough latency number, or a caching rule, for the commit-time policy check.

## Top 3 edits (ranked)
1. Fix the commit snippet so it compares the proposal's approved policy version to the current one, and show where `key` is derived (e.g. from report ID plus amount).
2. Cut the RDFS/OWL paragraph down to one sentence ("ontologies describe; they don't reject") and put the space toward the web-stack mapping above.
3. Add two sentences on how reject/clarify/review reach the user: response shape, not just audit log.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
