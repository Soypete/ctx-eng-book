---
title: An Extracted Fact Is Only a Proposal
subtitle: Keep the source, uncertainty, and identity attached until validation decides what belongs in durable knowledge.
module: ch07.06-information-extraction-pipelines
mood: confused
scheduled: 2026-12-23
---

A board memo says: “Dana said Acme may acquire Beta after regulatory approval.” The ingestion job's **extractor**, the code that pulls structured records out of text, turns that sentence into a tidy row: `Acme — acquires → Beta`. A reported possibility has become a completed acquisition.

This is an invented failure, but every step looks reasonable on its own. The extractor found names in a document. The database stored what it was given. The row lost the uncertainty that made the sentence mean what it meant. Very tidy. Very wrong.

The previous post in my [context engineering series](https://substack.com/@soypetetech) kept public web pages as attributed evidence instead of treating search rank as authority. Here I want the same discipline inside the ingestion pipeline: the processing steps that turn source documents into records the model can retrieve. **An extracted record is a proposal with a source, not a fact, until validation decides it may become durable, queryable knowledge.**

## Structure is useful. Authority is earned.

Documents are already usable context. You can retrieve a passage and give it to the model. **Information extraction** earns its cost when you need to filter, join, aggregate, or enforce policy over information expressed in prose.

Extraction proposes **entities**, such as people and companies; **relations**, the connections between them; and **events**, occurrences with participants, time, and outcome. These records are **derived state**: data computed from a source. They need a schema defining their fields, source links, versions, validation, and a lifecycle.

If a ticket says “The customer claims the package never arrived,” extracting a delivery claim does not establish that the package was not delivered. The authority remains the customer's statement. The evidence remains the ticket passage.

Identity is another decision extraction cannot skip. **Mention detection** finds a name in text. **Entity resolution** links it to a known identity, or deliberately leaves it unresolved. Finding “Jordan” does not establish which customer, employee, or country the passage means. An incorrect account identity can leak data; a complete-looking row is no compensation.

Resolve identities within the tenant and domain they belong to. And keep authorization separate: discovering that a person is associated with an account does not grant a caller access to it.

## Keep what the sentence actually says

A **triple** stores a subject, predicate, and object: `Acme — acquires → Beta`. That shape drops the distinctions that matter in the memo:

- **Modality:** “may” makes the acquisition possible, not completed.
- **Condition:** regulatory approval must come first.
- **Attribution:** Dana said it; the memo records a claim, not a decision.
- **Identity:** detecting “Beta” does not resolve it to a known company.

A useful record preserves those distinctions alongside **provenance**, the record of where its values came from. That includes the source document and a **source span**, the offsets locating the supporting passage within it.

In the Go example below, `SourceDoc` identifies the retained document, `Evidence` holds the exact supporting quote, and `Span` holds its byte offsets. `Modality`, `Condition`, and `AttributedTo` preserve the meaning; each entity has its text and an `EntityID`, empty when unresolved. `Extractor` identifies the extractor version.

The example's `locate` helper computes offsets from the quote in code. It does not ask a model to invent offsets. The production requirement is stronger than a document name: retain an immutable source locator and preserve offsets through normalization. A span into a changed document is no longer the same evidence. The toy uses fixed strings and does not implement document versioning.

An exact span match proves that the quote exists. It does **not** prove the quote supports the proposed relation. That requires **source entailment** validation: checking whether the passage actually supports what the record says. A real quote can still have an unsupported conclusion attached.

## Separate proposing from promoting

**Promotion** is the decision to admit an accepted record into the durable, queryable representation. Before that decision, it remains proposed. **Quarantine** holds records back from promotion; uncertain or high-consequence proposals can go to human review.

![Retained sources feed proposed records through validation; accepted records are promoted and indexed, while failures go to quarantine or review.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.06-information-extraction-pipelines/diagram-1.png)

*Notice the validation boundary before indexing, and the retained source that makes rebuilding possible.*

In your ingestion service, put validation before the write that makes a record available as knowledge. Validate its schema, identity, time, provenance, and source support. Index accepted records with version information. At query time, preserve the identity scope and meaning assigned during validation, and include the supporting passage when evidence matters. Promotion is not permission to forget where the record came from.

## Make the boundary executable

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.06-information-extraction-pipelines) is a small validator with tests. `Validate` accepts a proposed record and retained documents, then returns `Promote` and a list of reasons. Any reason means quarantine. It does not call a model, resolve identities, run a review queue, or build an index.

Here are its core checks. `textAt` reads the recorded byte span; `hedged` searches for words marking uncertainty or attribution. That word list is deliberately crude: it includes “after,” so it cannot substitute for understanding modality in context.

```go
// The quoted evidence must sit at the recorded span in a retained source.
if !ok {
	reasons = append(reasons, "source document not retained")
} else if textAt(src, r.Span) != r.Evidence {
	reasons = append(reasons, "evidence not found at span: generated, not extracted")
}
if r.Modality == "asserted" && hedged(r.Evidence) { // "may", "said", "after"
	reasons = append(reasons, "asserted record from hedged evidence")
}
if r.AttributedTo != "" { // an attributed claim stays that person's statement
	reasons = append(reasons, "attributed claim: keep as "+r.AttributedTo+"'s statement")
}
if r.Subject.EntityID == "" || r.Object.EntityID == "" {
	reasons = append(reasons, "unresolved entity")
}
```

The tests make the outcomes explicit:

- The asserted Acme/Beta triple is quarantined for hedged evidence.
- Dana's richer, conditional record is also quarantined, even with resolved identities, because it is attributed. There is no third “promote as claim” outcome in this validator.
- Evidence absent from the recorded span, unresolved entities, and missing sources each prevent promotion.
- The customer's delivery claim is quarantined.
- The plain, sourced assertion that Acme completed its acquisition of Gamma, with both identities resolved, is promoted.

Quarantine here does not mean every record is false. Dana's record preserves the claim accurately but does not qualify for promotion under this toy's policy. Nor does the program implement a human process for reconsidering it.

The error text “generated, not extracted” is stronger than the span check warrants: mismatched offsets also fail it. And passing these checks does not establish truth or even full source support. The example demonstrates a promotion boundary, not a complete validator.

## Keep validation useful after the first write

I would evaluate extractor choices on representative documents, including negation, ambiguous identities, unusual formatting, and adversarial content. Break errors down by relation and consequence. A false product mention adds noise; a false account identity can leak data. An aggregate score hides that difference.

**Recall** measures the share of relevant items found. A **knowledge graph** stores entities connected by typed relationships, called edges. A query following those edges can only use relations that extraction produced, validation accepted, and promotion wrote.

My architectural inference is that graph retrieval recall is bounded by extraction recall for the relations its queries need. This is not a measured result or a claim about every retrieval path. The boundary applies to following extracted edges; retrieving the supporting passage is a separate path. Keep reviewed passages that should produce each relation type, and check missing edges before tuning graph queries.

Version changes need the same scrutiny as initial promotion. Run old and new extractors over the same retained sources, compare proposals, and review high-impact differences before replacing the extractor. Rebuild indexes when promoting the new version. If a record is corrected or its source deleted, propagate that change to the derived representation and indexes under the lifecycle policy. A successful validation yesterday cannot excuse stale knowledge today.

## Guidelines

1. **Gate queryable records on validation.** Check that proposals cannot bypass the promotion decision.
2. **Retain immutable sources and exact evidence.** Verify spans, then separately check whether the passage supports the record.
3. **Preserve modality, conditions, and attribution.** Test that the memo's “may acquire” cannot become a completed acquisition.
4. **Leave uncertain identities unresolved.** Resolve within tenant and domain scope before promotion; check authorization separately.
5. **Test errors by relation and consequence.** Include negation, ambiguous identities, and passages that should produce missing relations.
6. **Compare versions and propagate corrections.** Review changed proposals against retained sources and update derived records and indexes when their sources change.

I want extraction to make source material queryable without laundering claims into facts. Keep the evidence attached, preserve uncertainty, and make promotion a decision you can inspect. Next in the [series](https://substack.com/@soypetetech), I'll look at when those validated relationships justify an explicit schema or knowledge graph.
