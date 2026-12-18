# Data engineer review — Your Agent Doesn't Need the API Key

**Would I finish it?** yes. The opening 401 story is exactly how secrets end up in my trace tables, and the post is short.
**Would I share it?** yes, with the platform/security folks who own our service accounts. Not yet with analytics engineers, because it never reaches a warehouse.

## What lands
- "the bearer token is in the chat transcript, the trace, and whatever memory store that conversation gets saved to." Those are datasets I own. Transcripts and traces get loaded downstream. Framing the leak as a data-propagation problem is right.
- "A grant the resource server does not check is documentation, not enforcement." I'm stealing that for every RLS discussion I'm in.
- The logging guidance (credential ID or hash, issuer, audience, decision, task, expiry, outcome) is close to an audit schema I could build a table from.

## Where I got lost or rolled my eyes
- `!strings.HasPrefix(resource, g.Resource)`. A grant on `tickets/4` also matches `tickets/42` and `tickets/4000`. In a post about tight scoping, a prefix match on raw strings is the first thing I'd flag in review. Either match on path segments or call out that it's a toy.
- "The **resource server**, the API that actually holds the data." In my world it's often a warehouse or a Postgres replica, and the "resource" is a query, not a ticket ID. What is the grant's `Resource` for `SELECT ... FROM tickets WHERE org_id = ?`? The model only covers REST-shaped calls.
- "Test that prompts, tool results, memory, traces, and error messages never contain a secret." Tests catch new leaks. They don't clean up the tokens that already landed in last quarter's trace partitions. What's the backfill and purge story?

## Missing for me
- One worked example against a database: the broker mints a short-lived DB credential or session-scoped role (row-level policy keyed on actor/task), and the executor runs the query.
- Where the audit log lives, how long it's kept, and how it's joined back to the trace so I get lineage from "who asked" to "which rows came back."
- How the retrieval side fits in. The index or embedding pipeline that feeds context was built with *some* credential. Does the broker scope ingestion too, or only runtime calls?

## Top 3 edits (ranked)
1. Fix or caveat the `HasPrefix` resource check. Right now the code undercuts the "bind tightly" message.
2. Add a short paragraph (or one diagram label) for a database or warehouse resource server: scoped role or short-lived DB credential plus row-level policy.
3. Add one line on remediation: when a secret has already leaked into traces or memory, rotate it, then purge or redact the stored copies. Tests alone don't cover that.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
