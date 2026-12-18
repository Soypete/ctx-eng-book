# Data engineer review — Every Guardrail Needs an Address

**Would I finish it?** yes. The opening story is the kind of incident I've seen in a postmortem, and the five-boundary list maps onto how I already think about pipeline stages.
**Would I share it?** yes. With the platform and governance folks who keep getting asked to "add guardrails" to the RAG service.

## What lands
- "Ontologies describe; schemas and policy decide." The OWL point, that the reasoner infers the vendor is an employee instead of rejecting the record, is the clearest version of this I've read. SHACL vs. JSON Schema vs. DB constraints vs. a policy engine is a useful picker.
- "A graph query can confirm that a known relationship exists... it can't prove the data is complete." Good. That's an open-world vs. closed-world point, and most people miss it.
- Idempotency key plus the postcondition check against the ledger. That's real data engineering.
- The audit log field list (policy and schema versions, evidence IDs, result code) reads like a lineage record. I'd build it.

## Where I got lost or rolled my eyes
- "Check that before the record is fetched into the model's context, not after." How? This is the boundary that lands on my platform, and it gets one sentence. Is it row-level security in the warehouse, a filter pushed into the vector index, or a check in the host after a broad query? Those have very different leak and cost profiles.
- "policy version is current" / `h.CurrentPolicy() != h.Policy.Version`. Current according to what? Permissions and policies are data with their own freshness. If the grants table syncs from the IdP every 15 minutes, "re-authorize at commit" still reads a stale grant. The post should say so.
- "the committed state must match what was approved" is checked against an in-memory map. In production the ledger read may hit a replica or a downstream table that lags. If the postcondition read isn't read-after-write consistent, you get false "review" outcomes, or false passes.
- "decision inputs (redacted where they need to be)." Redacted by whom, kept for how long? An audit log of every proposal becomes a new sensitive dataset with its own retention and access policy.

## Missing for me
- A short paragraph or diagram for the retrieval boundary: the principal's ID flowing into the query as a predicate, and a test that an unauthorized row never comes back.
- One line on schema evolution: what happens to the category vocabulary and the policy version when a new category ships mid-flight?
- Cost or latency of re-checking at commit (an extra policy call per side effect).

## Top 3 edits (ranked)
1. Make the retrieval boundary concrete. Show authorization pushed into the query (RLS or a filtered index lookup), and name where the permission data comes from and how fresh it is.
2. Say plainly that "re-authorize at commit" is only as good as the freshness of the grants and policy store it reads. Add a staleness bound to the Guidelines.
3. Treat the audit log as governed data: retention, redaction owner, and who can read it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
