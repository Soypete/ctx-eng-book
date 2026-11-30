# Data engineer review — Your Graph Edge Forgot the Contract

**Would I finish it?** yes — the Acme opening is a bug I have personally shipped, and the agreement-as-a-node fix is the right call.
**Would I share it?** yes — with the analytics engineers who keep asking why we can't "just put the warehouse in a graph for the agent."

## What lands
- "Those facts describe the *supply assertion*, not either endpoint" is the clearest case for reifying a relationship I've read. It is a fact table versus a bridge table, and I'll use that framing.
- "If `supplies` means 'has an active contract to supply' in procurement and 'appeared in a historical shipment' in analytics" is exactly the problem a semantic layer or a metrics definition exists to solve. Good to see it called a contract mismatch.
- The competency question works like defining the metric before you build the model. Good discipline.
- Keeping open-world inference separate from closed-world validation is the right move. Most "knowledge graph for AI" posts mix them up.

## Where I got lost or rolled my eyes
- "The only contract with that vendor covered the east region, and it ended in July." So how did the edge outlive the contract? Somebody's pipeline flattened `supply-agreement:981` into `acme supplies bolt-17` and never expired it. The post fixes the shape and never says who produces it or how often it refreshes. That is the actual failure.
- `continue // invalid records never become evidence`. Dropping records silently is how I find out three weeks later that half the contracts failed ingest. Count them, quarantine them, alert on them.
- `effectiveFrom` / `effectiveTo` handle valid time only. When the contract was terminated early, *when did we learn that*? With no transaction time, you can't answer "what did the assistant know when it said yes," and that's the audit question.
- "Version the semantic model" is one line. Schema evolution is where I spend most of my week, and the guideline doesn't say what a breaking change is.

## Missing for me
- A short sentence on lineage: contract system → extract → agreement records → graph, with a freshness SLA. `source contract:44` gives provenance for the assertion, not for the pipeline.
- One sentence mapping this onto things I already run: effective-dated rows (SCD Type 2), MDM for the two Acmes, dbt tests or data contracts as the closed-world boundary.
- Some honest words on cost. Who owns the namespace registry, and who on-calls the identity mappings?

## Top 3 edits (ranked)
1. Add a short paragraph on how agreements get into the graph and stay fresh (source system, refresh cadence, how terminations and expirations reach the graph). Without it, the opening failure comes back with a nicer shape.
2. Have the `CanSupply` example (or the text right after it) report rejected records instead of dropping them, and say why.
3. Name the bitemporal gap (valid time vs. recorded time) in a sentence, and tie Guideline 7 to data contracts and breaking-change rules.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
