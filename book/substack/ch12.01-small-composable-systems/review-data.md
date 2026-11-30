# Data engineer review — A Diagram Is Not a Contract

**Would I finish it?** yes — the opening is a data-contract failure in disguise (null vs. "no rows" vs. error), and I have lived that bug in a warehouse.
**Would I share it?** yes — with the platform team that owns our data contracts and the app team that keeps asking us for "an index for the bot."

## What lands
- "An empty list means something else downstream: 'I searched and found nothing.'" This is the NULL-vs-empty-vs-failed-load problem every data engineer knows. Good choice of failure.
- The contract list (score scale, ordering, scope, deadline, empty meaning, errors, provenance) reads like a dbt model contract plus an SLA. That is the right mental model.
- The contract-test output block is concrete and the four violations are each specific. I would run this in CI.
- "Do not split for symmetry" — same lesson as not making one Airflow DAG per table.

## Where I got lost or rolled my eyes
- "Track contract violations per component" — tracked where, keyed by what? Without contract version and index version on each record, I can't join violations to the deploy that caused them. Provenance is defined but never used for this.
- "version skew (components quietly running incompatible versions of a shared format)" is defined word for word twice. The second time reads as a paste error.
- "normalizes scores" to [0,1] — squashing cosine scores into the old range doesn't make them *mean* the same thing as the old keyword scores. A threshold tuned on one distribution still breaks. Range is not calibration.
- "payroll-q3: source 'hr' outside request scope" — this is an access-policy leak, not just a contract nit. The diagram starts at "authorized sources," so how did HR data reach the index the retriever reads? I want to know which layer owns that filter.

## Missing for me
- **Freshness.** It's absent from the contract list, then shows up in the teaser for next post. A retriever over an index that lags the source by a day breaks the contract too. Add "how stale can results be, and how do I know."
- **Contract evolution.** What happens when the contract itself changes — versioning, who signs off, a backward-compatibility rule? That's the part that hurts in data platforms.
- **Ownership.** Who owns the contract: the retriever team, the index/data team, or the consumer?
- One sentence on what shadow mode costs (double the retrieval, double the logging).

## Top 3 edits (ranked)
1. Add freshness (max staleness plus index build timestamp in provenance) to the contract list and the Guidelines; right now it's only promised for later.
2. Say how violations are recorded: emit contract version, index version, and source on each result so violations can be traced to a change. Cut the duplicate version-skew definition while you're there.
3. Clarify that normalizing scores fixes range, not meaning, and say who enforces scope (policy layer vs. adapter) so the HR leak doesn't read as just a cleanup.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
