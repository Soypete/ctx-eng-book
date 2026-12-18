# Data engineer review — The Graph Is Not the Point

**Would I finish it?** yes. The opening failure is one I have had to explain in an incident review: a null in a join that got read as a "false."
**Would I share it?** yes. With my data platform and governance leads, as the reason coverage tables belong in the contract for any LLM consumer.

## What lands
- "The store could not say 'I never looked,' so the answer said 'they never signed.'" This is the closed-world vs. open-world problem in plain words. Every analytics team has hit it.
- "Record coverage separately from facts" is the most useful line for my job. It is a data contract I can write and test.
- "Choose the least elaborate representation." Thank you. A check constraint really is often enough.
- Source document and validity dates on every assertion are lineage I can actually enforce at load time.

## Where I got lost or rolled my eyes
- "The store also keeps a coverage record: which vendors' sources were processed for which relationship." Processed *when*, and against which version of the folder? `s.Covered[subject][predicate]` is a boolean. If the folder was processed in March and a new contract landed in June, coverage still says `true`, and absence turns back into a confident "no." Coverage needs a watermark, or it is just a slower way to fail the same way.
- "the dates it applies." That is valid time only. To audit "why did the assistant say no on Tuesday?" I also need recorded-at (transaction) time. Without it I can't reproduce the answer.
- "Resolve identity before you traverse." Agreed, but coverage is keyed by subject too. If "Harbor Logistics LLC" is covered and "Harbor Logistics" is not, which one wins after a merge? The post doesn't say.
- The benchmark section (BM25, dense retrieval, rerankers) reads like it is for a different reader. It never mentions the cost I care about: keeping the graph fresh as sources change.

## Missing for me
- One sentence or table row separating "not attempted," "attempted and failed to parse," and "processed, nothing found." All three are different states in my pipeline.
- What maintains the coverage record: the extraction job, a separate audit, or a manifest diff? Who owns it?
- A nod to schema evolution: what happens to old assertions when a predicate like `has_signed_dpa` gets renamed or split.

## Top 3 edits (ranked)
1. Give coverage a timestamp or source version and say outright that coverage goes stale. Add that to Guideline 2.
2. Add recorded-at time next to the validity dates, so an answer can be replayed for an audit.
3. Name the three non-yes states (not attempted, failed, empty) in one line, or say the example simplifies them to one.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
