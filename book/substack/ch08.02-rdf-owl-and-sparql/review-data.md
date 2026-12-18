# Data engineer review — An Ontology Is Not a Validator

**Would I finish it?** yes. The typo hook is a failure I have shipped, just in dbt tests and foreign keys instead of RDFS, and "validate before you infer" maps onto my own pipeline.
**Would I share it?** yes. I'd send it to the platform team lead who keeps pitching a knowledge graph as our "semantic layer," and to whoever owns our data contracts.

## What lands
- The `prodcut-17` opener. The range rule turning a typo into a Product is the same thing as a lenient loader quietly coercing a bad key. I got it right away.
- The "Same data, same shape, opposite answers" Go snippet. Order of operations decides what "valid" means, and pinning both outcomes in tests is how I'd want it done.
- "Missing values are violations here, not unknowns" works well as a boundary contract. It's the closed-world vs. open-world split stated in words I'd use with a contract owner.
- The "smallest stack" list. "A foreign key and a parameterized join answer it? Use them." makes me trust the author isn't selling a graph.

## Where I got lost or rolled my eyes
- "Provenance, effective time, and source authority still need their own representation." That's the part I'm accountable for, and it stops there. Named graphs? Reification? A sidecar lineage table? One sentence on *how* would make this land.
- "can reject or quarantine the proposal based on that report." What is "the proposal"? Where does the quarantined record go, who gets alerted, can it be replayed? The diagram shows a rejection path but not where it ends up.
- "pin the dataset version." In a triplestore that takes continuous inserts, what is a version? A snapshot, a named-graph revision, a commit ID? This shows up in the guidelines but the body never explains it.
- The Allemang & Sequeda paragraph feels like it belongs to a different post. It's fine, but it breaks the ingestion thread.

## Missing for me
- What happens when the schema changes. If I add an `rdfs:range` or tighten a shape next quarter, do I re-validate data already in the store? Does stored entailment get recomputed? That's my Monday problem.
- Whether inferred triples are materialized at load time or computed at query time. That choice drives storage cost, freshness, and what the LLM sees.
- A sample SHACL validation report (a few lines of output) so I can picture wiring it into an Airflow task or a dead-letter table.

## Top 3 edits (ranked)
1. Add a short paragraph on the rejection path: what the report looks like, where quarantined records go, and how they get replayed after a fix. That's the gap between a toy and a pipeline.
2. Turn "pin the dataset version" and "provenance ... need their own representation" into one concrete mechanism each (e.g., named graph per load batch carrying source and load time).
3. Add one or two sentences on schema evolution: when shapes or entailment rules change, existing data gets re-validated and materialized inferences get rebuilt.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
