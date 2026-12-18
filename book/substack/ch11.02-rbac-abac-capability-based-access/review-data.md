# Data engineer review — OAuth Is Not Least Privilege

**Would I finish it?** yes. The Globex opening is a cross-tenant read I have actually had to explain in an incident review, so it kept me reading.
**Would I share it?** yes, with our data governance lead and the platform team that owns warehouse grants. I'd add a note that the post stops just before the data platform comes in.

## What lands
- "Every protocol step was correct. The authority was still wrong." That is the same lesson as "the role has SELECT on the schema" being a different thing from "this consumer should see this tenant's rows."
- The enforcement point is "the service that owns the protected data." That is the right owner, and it is my team.
- "Log the decision, not the credential." Audit tables full of bearer tokens are a real problem, and this rule fixes it.

## Where I got lost or rolled my eyes
- "A scope like `reports.read` does not say which tenant, which rows, which fields." Agreed, but the fix in the post is a grant for "one report and one action." For me tenant is a column, not a path segment like `globex/q3`. The post never says how a per-object grant becomes row or column filtering in a warehouse, which is where most of this data lives.
- "ABAC adds tenant and classification conditions." Where do those attributes come from? Classification tags and tenant mappings are data I maintain. They go stale, they change when schemas change, and they have their own lineage. If a tag is stale, the policy decision is wrong even though every check passed. That is the same failure as the opening, one layer down.
- "Relationship-based policy follows governed relationships" is defined once and never used again. Either show it or cut it.
- Guideline 7 tells me to record "issuer, subject, audience, scope, policy version, decision ID". The code logs policy version, subject, resource, and outcome. Make the guideline and the code agree.

## Missing for me
- One paragraph or a small diagram showing that the warehouse is also an enforcement point: row access policies or catalog grants applied to the broker's grant, not to a shared service account.
- What happens to derived data. If the assistant's summary of the Globex numbers gets cached, embedded, or written to a table, a correct deny on the next read does not get that data back.
- A two-minute reference token next to a long-running query or paginated export. Does the grant last as long as the job, or as long as each call?

## Top 3 edits (ranked)
1. Add a short section on attribute provenance and freshness: ABAC is only as correct as the tenant and classification data behind it, and the data platform owns that data.
2. Show how the grant maps onto row- or column-level enforcement in a warehouse, not just one report object.
3. Make guideline 7 match the audit fields the code actually records, and cut or illustrate relationship-based policy.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
