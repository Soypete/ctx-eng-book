# Data engineer review — Handles, Not Secrets

**Would I finish it?** yes. The `env` opening is the exact incident my team ran a postmortem on last year, and the post moves along fast after it.
**Would I share it?** yes. I'd send it to our platform/security channel and to the analytics engineer who keeps putting a warehouse service-account key in an agent's `.env`.

## What lands
- "Deleting a folder did not take back any authority." This is the same lesson as "dropping a table does not revoke its grants." It's a clean line and I'll quote it.
- The `evidence/` folder is described as "authorized context, with where it came from." It's good to see provenance named as a first-class part of the layout.
- Recording a **policy version** and a **mount manifest** for each run gives me something I can join against later in an audit. That's basically lineage for a single run.
- The ordering in `Invoke` (unknown, then revoked, then wrong task, then attach) is easy to read, and the comments explain why each check is there.

## Where I got lost or rolled my eyes
- "the list of data sources attached to the workspace as read-only or scoped views." Scoped how? Is this a row-level-filtered warehouse view, a snapshot as of a certain time, or a file export? That choice decides freshness, cost, and whether I'm copying PII onto local disk. The post doesn't say.
- "you should be able to rebuild it from durable workflow state if the run crashes." If `evidence/` gets rebuilt from live sources, the rerun sees different data than the first run did. So that isn't a rebuild, it's a second run. Pin the mount versions or snapshot IDs, or say outright that you don't.
- "Database, API, and graph restrictions still live at those systems' own boundaries." I agree, but this is my whole job and it's stuck in the last paragraph as an "honest limit." It needs more than one sentence.

## Missing for me
- A warehouse example. The ticket API is fine, but show the same broker handing out a short-lived Snowflake/BigQuery token scoped to one role. Then the "handle" idea lands for people who use credentials to run queries, not to call SaaS APIs.
- What the audit event looks like: a 5-field JSON record (execution ID, policy version, mount version, handle ID, decision). I'd want to land that in a table.
- Where promoted outputs go, and with what metadata, so that downstream consumers can trace them back to the run.

## Top 3 edits (ranked)
1. Define "scoped views" concretely and say whether mounts are pinned to a version or snapshot. Tie that to the rebuild-after-crash claim so the two sentences don't contradict each other.
2. Add a one-line warehouse example of a handle-backed, short-lived, role-scoped query credential next to the ticket API.
3. Show one sample audit record so "make recovery observable" becomes a schema instead of a list of nouns.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
