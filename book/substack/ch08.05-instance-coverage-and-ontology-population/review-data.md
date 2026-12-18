# Data engineer review — Count the Paths, Not the Nodes

**Would I finish it?** yes — the opening classroom failure is a pipeline bug I have shipped myself, and "Population is an ingestion contract" is written in my language.
**Would I share it?** yes — with the analytics engineers and platform team who keep getting asked to "load the knowledge graph," as a checklist for what the graph team owes us.

## What lands
- "Coverage needs a denominator" and the 25,000 percent example. That's the same argument as row-count tests that never check against the source, and it's made well.
- Scoping the denominator by "rule version, tenant, cutoff, and eligibility" and falling back to counts when the source can't give an expected total. That's honest metric design.
- The contract list (ID mapping, refresh cadence, expected lag, deletion behavior, owner, rebuild) reads like a real data contract.
- "A graph that can't be rebuilt from its sources has quietly become an ungoverned source of truth." I would quote this in a design review.
- Treating copy versus live lookup as a choice made per relationship, not a blanket policy.

## Where I got lost or rolled my eyes
- "That relationship had to be derived from enrollment data, and the pipeline that loaded the graph never derived it." Why didn't it? Missing transform, a join nobody owned, a late-arriving dimension? The cause decides which control would have caught it, and the post never names it.
- "If the record is deleted under policy, the edge and anything indexed from it must go too." How? CDC tombstones, a full rebuild, soft-delete flags? This is the hardest part of the job, and it gets one sentence.
- "Does the enrollment point at the offering that is active right now, not last spring's?" This is a temporal-validity problem (effective dates, SCD Type 2), but the path shown has no validity interval on the edge. I can't tell whether "active" lives on the edge, on the offering, or in the query.
- "whether a full rebuild produces the same graph" — same by what comparison? Node and edge set equality, IDs that stay stable across rebuilds, a hash of the graph? Without stable IDs the test fails by construction.

## Missing for me
- What one derived-edge provenance record actually contains: source keys, rule version, load batch ID, valid_from/valid_to. The fields would make Guideline 5 something I can build.
- Where these checks run: a dbt-style test before load, a post-load reconciliation job, or a monitor? And what fails the pipeline versus what only warns.
- Some idea of cost: per-student path checks at a million students, run on every refresh, compared with sampling.

## Top 3 edits (ranked)
1. Add a short deletion and correction example: an enrollment is corrected in the source, and show how the derived edge is found by its provenance pointer and retracted or replaced. Right now the contract section asserts this and never shows it.
2. Put time on the path: show the enrollment edge with a validity interval (or say explicitly where "active" is evaluated), so "not last spring's" is a modeled property rather than an informal check.
3. Name the root cause of the missing classroom derivation in one sentence, and say which guideline would have caught it before a user asked the homework question.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
