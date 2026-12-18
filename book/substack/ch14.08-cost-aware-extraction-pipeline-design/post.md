---
title: Cheap Extraction, Expensive Pipeline
subtitle: Price the assertions that survive validation, including the work it takes to keep them usable.
module: ch14.08-cost-aware-extraction-pipeline-design
mood: professor
scheduled: 2027-04-02
---

The new extraction configuration made the model bill go down. Documents per dollar went up, and the dashboard looked great. Then the review queue started growing, the company records filled with duplicates, and someone spent a weekend rebuilding indexes from relations no source actually supported.

That story is invented. The failure it illustrates is the point: the extractor's savings can become somebody else's cleanup bill.

I want a different unit on the dashboard: **cost per accepted assertion**, meaning a structured claim that survived validation and was approved for use. Processing a document is work performed. Producing evidence you can use is the outcome you're paying for.

## Follow the claim past the model call

An **extraction pipeline** turns documents into structured claims, or assertions, that a system can retrieve as evidence. An assertion needs a supporting span of source text. A model proposing a relation between companies doesn't make that relation true.

Before that assertion becomes usable, **entity resolution** decides whether names such as “Acme Corp” and “ACME” refer to the same company. **Validation** checks the schema—the allowed assertion types and fields—and the policy governing what may be stored and served. It also checks **grounding**: whether the source span supports the claim. **Promotion** is the decision to accept the assertion into the store retrieval reads.

Those steps cost compute and reviewer time. So do investigating false positives, fixing identity mistakes, and rebuilding derived records. Missed assertions have downstream consequences too. A cheaper model call only helps if the whole path gets cheaper while the required outcomes still hold.

## Make the bill traceable

I would start with a **stage ledger**: a record of work and outcomes for each document version, broken down by pipeline stage.

| Stage | Work to charge | Outcome to retain |
|---|---|---|
| Ingest | Parsing, normalization, deduplication | Eligible source |
| Extract | Rules, model calls, batches, retries | Proposed assertions |
| Resolve | Candidate search, review | Identity decision |
| Validate | Schema, grounding, policy checks | Acceptance or rejection reason |
| Store | Records, indexes, source links | Queryable version |
| Serve | Retrieval, result ranking, source fetch | Evidence used |
| Maintain | Correction, deletion, reprocessing | Derived records reconciled |

For an implementation, I'd make document version and stage the organizing fields of a table, with stage version, recorded work or cost, outcome, and reason alongside them. Keep links to the assertions and derived records involved. The point isn't the database choice. It's being able to inspect a validation decision and connect it to both the source and the work charged for it.

That connection is **lineage**: the path from served evidence back through its acceptance decision to the source and processing versions that produced it.

![Source versions flow through extraction, validation and resolution into accepted assertions and served evidence; corrections and deletions return through reconciliation.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.08-cost-aware-extraction-pipeline-design/diagram-1.png)

*Follow the return path: corrections, deletions, and schema or policy changes require reconciliation through validation.*

Lineage also makes maintenance inspectable. When a source is corrected or deleted, you need to find the accepted assertions and index or graph records derived from it. Updating the source alone doesn't account for the evidence already being served. The ledger connects that cleanup work to the pipeline that created it.

The arithmetic is simple: total lifecycle cost divided by accepted assertions. The accounting isn't. Human review and rebuilds belong in that total, but a shared batch or a later correction doesn't arrive conveniently labeled with a cost per assertion. Before comparing configurations, state the accounting window and how shared work and late maintenance are attributed. Otherwise, the comparison can change because the accounting changed.

The example below demonstrates the decision rule with supplied stage costs. It does not solve cost attribution for your production system. I wouldn't call a model-call subtotal “lifecycle cost” just because the missing work is harder to price.

## Keep acceptance meaningful

Cost per accepted assertion is useful only with explicit reliability requirements. If you loosen grounding checks and accept more unsupported claims, the denominator grows. The dashboard can improve while the evidence gets worse.

Start with an **evaluation set**: documents with known correct assertions. A **slice** is a subset, such as relationship assertions or assertions from a particular source. **Recall** is the share of correct assertions the pipeline finds. **Precision** concerns how many of the assertions it produces are correct. Finding more claims and accepting trustworthy claims are different requirements.

I would hold configurations to the same grounding and error requirements before comparing cost. Set those requirements according to downstream consequences; accuracy isn't interchangeable across assertion types. Recall alone doesn't establish that accepted evidence is reliable.

A **release record** preserves the evaluation-set identity, stage versions, failure counts, and the reason a configuration meets the requirements. It gives the cost decision something more durable than a screenshot of a cheaper bill.

## Filter first, then compare cost

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.08-cost-aware-extraction-pipeline-design) demonstrates that ordering with invented configurations and costs. It calls no model and supplies no production benchmark. Each `Run` holds stage costs, an accepted-assertion count, and recall for the required slices. Its constraints are recall floors; it does not implement a precision or grounding evaluation.

When no configuration meets every constraint, the program returns a **frontier**: configurations for which no alternative is at least as good on cost and every required slice's recall, and strictly better on at least one. Those are the comparison axes. A frontier entry is a tradeoff to inspect, not permission to ship a failed configuration.

In this excerpt, `cs` contains the constraints, `ok` collects qualifying runs, and `d` is the release decision record:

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

Constraints filter first. Cost ranks every qualifying configuration. The tests demonstrate that cheaper extraction can lose its advantage after downstream costs count, and that the lowest cost per accepted assertion still loses when it misses a required slice.

If nothing qualifies, the caller gets configuration names on the frontier and rejection reasons, rather than a chosen winner. A human must inspect the failed requirements and decide what to change. A weighted average would hide that judgment.

## Make savings survive changes

Stable content identifiers let you recognize unchanged inputs. But an extraction cache key also needs the source, extractor, schema, and policy versions. Otherwise it can return assertions produced under rules you've changed. It's not wrong in a way that throws an error. It's wrong in a way that looks like data.

Versioning protects the meaning of a saved result. Lineage tells you what needs reconciliation when that meaning changes. Neither replaces validation.

More workers have a similar limit: they improve throughput until a dependency or review queue saturates. Use **backpressure**, slowing incoming work when the next stage cannot keep up, and per-tenant limits so one customer's work cannot consume the whole queue. Producing a backlog faster isn't a saving.

To test a cheaper design, run an **ablation**: change one component and measure the effect. Route an assertion type away from the LLM, change how documents are split, or change the review threshold. Since the ledger includes serving, you can also test removing reranking—the pass that reorders retrieved results. Keep the change only when required slices and downstream outcomes stay within bounds, and retain the evidence in the release record.

## Guidelines

1. **Record work and outcomes by document version and stage.** Include review, failure investigation, and maintenance in the comparison.
2. **State the accounting boundary before comparing costs.** Document the window and treatment of shared work and late corrections.
3. **Keep acceptance requirements fixed when comparing cost per accepted assertion.** Check grounding and consequential errors as well as recall.
4. **Trace served evidence back to its source and processing versions.** Use that path to identify records affected by corrections or deletions.
5. **Include source, extractor, schema, and policy versions in extraction cache keys.** Test that changing any version misses the cache.
6. **Reject failed constraints before ranking cost.** Retain rejection reasons; report a frontier without declaring a winner when nothing qualifies.

I want the cheapest pipeline that produces evidence I can defend, maintain, and replace when evaluation supports a better design. Price that outcome across its lifecycle, and the cheap extractor has to earn its place. Next in the [context engineering series](https://substack.com/@soypetetech): diagnosing whether a failure really is a model problem before reaching for fine-tuning.
