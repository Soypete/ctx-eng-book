# Data engineer review — Allowed Is Not the Same as Needed

**Would I finish it?** yes. The `SELECT *` opener is a fight I have every week with BI users, and the precision/coverage pairing gives me something I could actually turn into a test.
**Would I share it?** yes, with my governance lead and the platform team that owns our row and column policies.

## What lands
- "Authorization asks... Data minimization asks..." This is the clearest split I have read between role-level grants and request-level need. I will reuse it.
- "Report unauthorized inclusion separately." That is correct. A blended metric would get a leak past a quarterly review.
- A task plan that is "reviewed, versioned" and declares projection, row limit, and time window is a data contract by another name. I trust it for that reason.
- The pagination and "optional prefetch that runs on every request" fixtures are real failure modes. I have seen both burn warehouse credits.

## Where I got lost or rolled my eyes
- "You can get the first one perfect and still ship 197 fields of exposure per request." The 197 is used before the 50 x 4 = 200 table appears. Here it reads like a number pulled from nowhere.
- "It simulates projection on an in-memory list rather than in a real query." For me this is the whole question. If projection happens after the fetch, the 200 items have already left the warehouse, crossed the network, and possibly landed in a cache or log. Minimizing the prompt is not the same as minimizing the read.
- "An item is whatever unit you choose to count: a field, a row..." The example counts cells (row x field) but calls them "fields." Say "cells" or define it, because row-level and column-level precision behave differently.

## Missing for me
- A mapping to controls I already run: column masking, row access policies, authorized or secure views, and catalog tags. Is the task plan a new layer, or can it compile down to a view per task type?
- Schema evolution. When someone adds `loyalty_tier` to `orders`, `SELECT *` silently widens every prompt. An explicit projection protects against that, and it is the strongest argument for the plan you have.
- The log itself. "Log included fields and records, necessary items, unauthorized items" means the log now holds the sensitive values. Say whether to log column names and record IDs only, and what the retention is.
- Freshness and provenance of the plan's slots. Where do the three totals come from, and how stale can they be?

## Top 3 edits (ranked)
1. Say that projection and row limits should be pushed down into the query or a per-task view, not filtered after retrieval. Name the in-memory simulation as a gap for that reason.
2. Add one paragraph on schema evolution: an explicit projection in a versioned plan stops new columns from silently entering context.
3. Fix the units. Introduce the 50 x 4 = 200 cell count before you use "197," and state that the logged audit records should hold identifiers, not values.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
