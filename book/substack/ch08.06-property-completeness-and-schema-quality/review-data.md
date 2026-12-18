# Data engineer review — Missing Is Not One State

**Would I finish it?** yes — the opening backfill disaster is a postmortem I have lived through, and the seven states map straight onto nullability debates I have in schema reviews.
**Would I share it?** yes — with my data platform team and the governance lead who owns our quality dashboard.

## What lands
- "The metric asked for values, and the team produced values." That is Goodhart's law for data quality, said plainly.
- Reporting `3/4 (schema employee-v3)` instead of `75%`. Putting the schema version in the denominator is how you make a number survive a migration.
- Treating withheld as an access decision, not a defect. Granting the loader read access to compensation is exactly how a pipeline service account picks up privileges nobody revokes.

## Where I got lost or rolled my eyes
- "Store absence as a state, not a blank." But withheld depends on the caller, so it can't be stored on the record. And stale depends on the task's freshness rule, so it changes with time and with the task. Only absent, unknown, not applicable, and invalid can live in the table. The post never says which states are stored and which are computed at read time, and Guideline 4 ("alert if a backfill changes a withheld field to present") assumes withheld is stored.
- "unknown: the source explicitly says the value is not known." Most HR source systems send NULL for both "unknown" and "never sent." How do I tell absent from unknown at ingest? This is where the scheme lives or dies in a real pipeline, and it gets one line.
- "Reject any job or model output that writes a value without a source record behind it." That's a lineage requirement: per-property provenance. It's a big ask of my platform (column-level lineage, source IDs on every value), and the post presents it as a one-line rule.

## Missing for me
- A storage sketch: a status column per property, a sidecar `property_state` table, or a sentinel enum. Show one, with the trade-off.
- The same check written as a SQL or dbt test, not only Go. Completeness checks run in my warehouse, not in a service.
- Cost: tracking completeness "per entity type, source, task, and schema version" multiplies quality metrics. Which combinations are worth computing?
- Effective dating: `end_date` on an employee is a slowly changing dimension. Is "stale" measured against load time or against effective time?

## Top 3 edits (ranked)
1. Split the seven states into stored states (absent, unknown, not applicable, invalid) and states evaluated at read time (withheld, which depends on the caller, and stale, which depends on the task). Then reword Guidelines 3 and 4 to match.
2. Add two or three sentences on telling absent from unknown at ingest, for example by requiring the source contract to carry an explicit "unknown" code instead of NULL.
3. Show the completeness check as a short SQL or dbt test next to the Go switch, so the warehouse owner can see where it runs.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
