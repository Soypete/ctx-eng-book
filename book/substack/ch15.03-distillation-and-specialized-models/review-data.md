# Data engineer review: Promote the Cheapest Model That Passes

**Would I finish it?** yes. The slice gate with "an unmeasured slice is an unsupported slice" reads like a dbt test I would write, so I kept going.
**Would I share it?** yes. I'd send it to the ML platform team that keeps asking us for "a training dataset" with no contract attached.

## What lands
- "A missing slice is not a pass; it is a region where you have no evidence." This is the same as a not-null or row-count test that fails on empty partitions. Good instinct.
- "Cost per success... not per call." That is the metric I would actually put in a warehouse table, and it's the one finance will ask about.
- The release record paragraph (teacher version, target generation, training-data fingerprint, serving config, slice results) is lineage, even if the post doesn't use that word. "Why did routing get worse in May?" is exactly the incident question I get asked.

## Where I got lost or rolled my eyes
- "Every candidate runs on the same **held-out** set, examples kept out of any training data." Kept out how? Teacher-generated targets are derived data. If the held-out set and the distillation inputs both come from the same ticket table, I need to know the split key (ticket ID, customer, time window) or this leaks quietly. One sentence on how to enforce the split would help.
- "a fingerprint of the student's training data". A hash of what? A file, a snapshot ID, a query plus a timestamp? Fingerprints of mutable tables are meaningless unless they point at an immutable snapshot.
- "Keep a fallback for when the traffic shifts." How do I know it shifted? The post says the held-out set defines the target distribution, but never says who checks that live slice mix still matches it. That is a freshness/drift monitor, and someone on my team will own it.
- "That scenario is invented, and the numbers come from a toy example." I appreciate the honesty, but stated twice, it slightly undercuts the hook.

## Missing for me
- A tiny schema for the release record (columns or a YAML block). That is the artifact my platform would store and query.
- Where slice labels come from. "Portuguese" and "account takeover" are columns somebody has to populate and keep correct; if the labels are wrong, the gate is wrong.
- Governance: teacher outputs may contain customer data. Does the distillation dataset inherit the source table's retention and access policy?

## Top 3 edits (ranked)
1. Add two sentences on building the held-out set: split by a stable key or time window, freeze it as a versioned snapshot, and never regenerate it from the same pull as the teacher targets.
2. Make the release record concrete with a short field list or code block, and say the data fingerprint points at an immutable snapshot.
3. Name drift monitoring explicitly: compare the live slice mix against the target distribution, and route to the fallback when a slice appears that was never evaluated.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
