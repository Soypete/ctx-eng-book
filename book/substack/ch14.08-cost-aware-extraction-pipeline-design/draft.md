---
title: Cheap Extraction, Expensive Pipeline
module: ch14.08-cost-aware-extraction-pipeline-design
scheduled: 2027-04-02
mood: professor
---

The new extraction configuration made the model bill go down. Documents per dollar went up, and the dashboard looked great. Then the review queue started growing, the knowledge graph filled with duplicate companies, and someone spent a weekend rebuilding indexes from relations no source actually supported.

That story is invented, but the shape is common. The extractor did exactly what it was configured to do. The cost just moved downstream, to stages nobody was measuring.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I argued for routing each kind of extracted fact to the cheapest method that meets its accuracy requirements: a parser, rules, a specialized model, an LLM, or a human reviewer. That is a decision about one stage. This post is about the whole pipeline, and my argument is simple: **the unit you price is the accepted assertion, a fact that survived validation, not the processed document.**

## What an extraction pipeline actually produces

An **extraction pipeline** turns documents into structured facts that an AI system can later retrieve as context. Each fact is an **assertion**: one structured claim, such as "Company A acquired Company B on a given date," along with the span of source text that supports it.

An assertion is not useful just because a model proposed it. Before it can be served to a model as evidence, it has to survive a few more steps:

- **Entity resolution** decides whether "Acme Corp" and "ACME" are the same company, so the graph doesn't hold two of them.
- **Validation** checks the assertion against the schema (which assertion types and fields are allowed), the policy (what may be stored and served), and its **grounding**, meaning the source span actually says what the assertion claims.
- **Promotion** is the moment an assertion is accepted and written into the store that retrieval reads from.

Every one of those steps costs something: compute, a reviewer's time, a rebuild when something turns out to be wrong. A cheap extractor that produces duplicate entities, ungrounded relations, or extra review work hasn't saved money. It has sent the bill to a different team.

## Keep a stage ledger

The fix is boring, which is how you know it works. For every document version, record work and outcomes at every stage, not just the model call. I call this a **stage ledger**:

| Stage | Costs to record | Outcome |
|---|---|---|
| Ingest | parse, normalize, deduplicate | eligible source |
| Extract | rules, model, or LLM calls, batches, retries | proposed assertions |
| Resolve | candidate search, review | identity decision |
| Validate | schema, grounding, policy checks | accepted or rejected, with a reason |
| Store | records, indexes, source links | queryable version |
| Serve | retrieval, ranking, fetching the source | evidence used |
| Maintain | correction, deletion, reprocessing | derived state reconciled |

The ledger is also a lineage record. A reviewer should be able to start from a piece of evidence the system served and walk back to the source version, the extractor version, and the validation decision that produced it.

![Lineage from source version through extraction, validation, and promotion to served evidence, with corrections and schema changes feeding a reprocessing loop.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.08-cost-aware-extraction-pipeline-design/diagram-1.png)

*Notice that corrections, deletions, and schema changes don't patch the index directly. They go back through validation.*

If you can't trace served evidence back to where it came from, you've optimized away the information you need to debug or rebuild the pipeline. That's not a saving. That's a future incident.

## Cache with every version in the key

The ledger also tells you what you're allowed to skip. Give each document version a stable content identifier, and you don't need to reprocess unchanged inputs.

Caching extraction results is where people quietly break things. A cache key needs the source version, the extractor version, the schema version, and the policy version. Leave any of those out and the cache will happily serve output produced under rules you've since changed. It's not wrong in a way that throws an error. It's wrong in a way that looks like data.

Parallelism has a similar trap. More workers increase throughput until they saturate a dependency or a human review queue. After that, you're just producing a backlog faster. Enforce backpressure and per-tenant limits so one large customer's reprocessing job doesn't bury everyone else's reviews.

## Price the accepted assertion

Here's the metric I want on the dashboard instead of documents per second: **lifecycle cost per accepted assertion**. Add up the cost of every ledger stage, including human review, investigating false positives, fixing entity-resolution errors, and rebuilds, then divide by the assertions that actually passed validation and got promoted.

Cost alone still isn't enough. Accuracy isn't interchangeable across kinds of assertions. A wrong publication date in a search snippet and a wrong ownership relation in a compliance check have different consequences, so they get different requirements.

To measure that, you need an **evaluation set**: a fixed set of documents with known correct assertions. A **slice** is a subset of it, such as every relationship assertion or every document from one source. **Recall** on a slice is the share of its correct assertions the pipeline actually finds. I treat the requirements as **constraints**: minimum recall on the slices that matter, like "recall on relationship assertions must stay at or above this bar."

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.08-cost-aware-extraction-pipeline-design) scores four invented pipeline configurations against one evaluation set. Each `Run` records cost for every ledger stage, its accepted-assertion count, and recall per slice. In the decision step below, `cs` holds the constraints, `ok` collects the runs that meet them, and `d` is the decision record being built:

```go
for _, r := range runs {
	if v := Violations(r, cs); len(v) > 0 {
		d.Rejected[r.Name] = v // keep the reason in the release record
		continue
	}
	ok = append(ok, r)
}
if len(ok) > 0 {
	sort.SliceStable(ok, func(i, j int) bool { return ok[i].CostPerAccepted() < ok[j].CostPerAccepted() })
	d.Chosen = ok[0].Name
	return d
}
d.Frontier = frontier(runs, cs) // conflicting constraints: show the tradeoff, don't blend it
```

Constraints filter first. Cost then ranks only the configurations that are allowed to ship. The tests check three things. The configuration with the cheapest extract stage has the *highest* cost per accepted assertion once resolution, review, and rebuilds count. The configuration with the lowest cost per accepted assertion still loses because it misses a required slice, and its rejection carries a reason. And when no configuration satisfies every constraint, the code reports the **frontier**: the set of configurations where you can't improve cost without giving up recall somewhere.

That last part matters. When constraints conflict, a blended score hides a judgment call inside a weighted average. Report the frontier and let a human make the call on purpose.

## Earn every cheaper configuration

To find a cheaper configuration, run **ablations**: change one thing and measure what breaks. Remove the reranking pass that reorders retrieved results. Change how documents are split into chunks. Route one assertion type away from the LLM. Raise the review threshold. A cheaper version is acceptable only if the required slices and downstream outcomes stay within bounds.

Keep a release record for every configuration you ship: which evaluation set you used, the version of each stage, the failure counts, and the reason a cheaper configuration still meets the constraints. When something drifts six months later, that record is the difference between debugging and guessing.

I'd start small: a source-backed pipeline and an evaluation set. Let review decisions improve the extraction guidelines and reveal stable patterns. When a pattern has the volume and stability to justify the engineering, promote it to rules or a specialized model. Keep the LLM for the leftover cases where it still earns its cost. Re-evaluate when the schema, the source mix, the model, the price, or the downstream consequence changes.

## Guidelines

1. **Record cost at every stage, not just the extractor.** If review time and rebuilds aren't in the ledger, your cost number is wrong.
2. **Report cost per accepted assertion.** Divide lifecycle cost by promoted assertions, never by documents processed.
3. **Put source, extractor, schema, and policy versions in every cache key.** Test that changing any one of them misses the cache.
4. **Trace served evidence back to its source.** Pick a served assertion and confirm you can name the source version, extractor version, and validation decision.
5. **Filter by constraints before comparing cost.** A configuration that misses a required slice is rejected, with the reason recorded, however cheap it is.
6. **Report the frontier when constraints conflict.** Don't collapse recall and cost into one blended score.

The cheapest reliable pipeline isn't a particular model or architecture. It's a versioned policy that meets explicit outcome constraints, counts failure and maintenance, and gets replaced when the evidence points to something better. Next in the [series](https://substack.com/@soypetetech), I'll start on what to do when context engineering stops working: how to diagnose whether a failure really is a model problem before you reach for fine-tuning.
