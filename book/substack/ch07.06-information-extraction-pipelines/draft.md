---
title: An Extracted Fact Is Only a Proposal
module: ch07.06-information-extraction-pipelines
scheduled: 2026-12-23
mood: confused
---

A board memo says: “Dana said Acme may acquire Beta after regulatory approval.” The ingestion job's **extractor**, the code that pulls structured records out of text, turns that sentence into a tidy row: `Acme — acquires → Beta`. A week later, an analyst asks the assistant which companies Acme owns, and Beta is on the list.

This is an invented failure, but every step in it looks reasonable on its own. The extractor found real names in a real document. The database stored what it was given. The model answered from the data it retrieved. Somewhere between the memo and the row, a reported possibility with a condition attached became a completed acquisition, and nothing downstream could tell.

The previous post in my [context engineering series](https://substack.com/@soypetetech) kept public web pages as attributed evidence instead of letting search rank stand in for authority. This post moves inside the ingestion pipeline that feeds the model's context, to the step that turns passages into structured records. **My argument: an extracted record is a proposal with a source, not a fact, until validation decides it may be promoted.**

## Why extract at all

Documents are already usable context. You can retrieve a passage and hand it to the model as text. **Information extraction** earns its cost when the system needs to filter, join, aggregate, traverse, or enforce policy over facts that only exist in prose: every acquisition in a quarter, every ticket that mentions a refund, every person linked to an account.

Extraction converts passages into structured records: the **entities** a passage names (people, companies, products), the **relations** between them, and the **events** it describes. Those records are **derived state**: data your system computed from a source, rather than data someone entered on purpose. Derived state needs what any other state needs: a schema, a link back to where it came from, a version, and a lifecycle.

The word I care about is *proposed*. If a support ticket says “The customer claims the package never arrived,” an extractor can produce a delivery claim. It has not established that the package was not delivered. The record's authority is still the customer's statement, and its evidence is still that ticket passage.

## Finding a name is not knowing who it is

Extraction is several tasks wearing one name, and they fail differently.

- **Mention detection** finds a span of text that refers to something: “Jordan,” “Beta,” “the account.”
- **Entity resolution** links that mention to a known identity, or deliberately leaves it unresolved.
- **Relation extraction** proposes a typed relationship between two entities.
- **Event extraction** records something that happened, with participants, time, and outcome.

Detecting “Jordan” does not tell you which customer, employee, or country the passage means. Linking a person to an account does not grant anyone access to that account. Each step is a separate decision, and an unresolved mention is a legitimate output. Guessing an identity so the row looks complete is how one customer's history ends up in another customer's context.

## A triple is too small for most sentences

The usual shape for extracted relations is a **triple**: subject, predicate, object. `Acme — acquires → Beta`. It is compact and graph-friendly, and it throws away exactly the parts of the memo sentence that changed its meaning:

- **modality**: *may* acquire, not acquired;
- **condition**: after regulatory approval;
- **attribution**: Dana said it, so the memo records a claim, not a decision;
- **identity**: “Beta” has not been resolved to a known company.

A safer record carries those distinctions, plus **provenance**: the record of where the value came from, down to the document and the offsets (the **source span**) of the passage the extractor read.

```json
{
  "type": "acquisition_proposal",
  "subject": {"text": "Acme", "entity_id": null},
  "object": {"text": "Beta", "entity_id": null},
  "modality": "possible",
  "condition": "regulatory approval",
  "attributed_to": "Dana",
  "source_document": "doc-481",
  "source_span": [120, 178],
  "extractor_version": "events-v3",
  "validation_status": "proposed"
}
```

This record is longer because the claim is more complex than a triple. Match the schema to the decisions the data will support, not to a wish to make every sentence graph-shaped.

There is one more failure a richer schema can't prevent on its own. If a language model doing extraction outputs a fact the source passage doesn't contain, it has generated that fact, not extracted it. Requiring an exact source span for every record is what lets you detect it.

## Separate proposing from promoting

The fix is a boundary in the pipeline. Extractors propose records. A validation step decides whether each proposal may be **promoted**: written into the durable, queryable store that retrieval and the model will treat as knowledge. Everything else waits in quarantine or goes to a human.

![A retained source feeds an extractor, whose records must pass validation before promotion and indexing; failures go to quarantine.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.06-information-extraction-pipelines/diagram-1.png)

*Notice that nothing reaches the index without passing validation, and the source is retained so the index can be rebuilt when the extractor changes.*

Rules, trained models, and language models can all sit in the extractor box. Use deterministic parsers for stable formats and constrained model extraction where wording varies too much for rules. That choice is empirical. The validation step is not optional.

## Make promotion executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.06-information-extraction-pipelines) is a small validator. It takes one proposed record and the retained source documents and returns a promote-or-quarantine decision with reasons. It does not call a model, resolve entities, or build an index.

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

The tests run the memo sentence through it. The bare triple is quarantined for hedged evidence. The richer record passes the modality check but stays Dana's statement. A record whose evidence text isn't in the source is rejected as generated. The customer's delivery claim is not promoted. Only a plain, sourced assertion with both entities resolved goes through.

The hedge list is deliberately crude, a stand-in for a real modality classifier. And an exact span match proves the passage exists, not that it supports the record. Those are the limits of the toy, and they are worth saying out loud: a passing test here means “this record has a source and doesn't contradict its own evidence,” not “this record is true.”

## Missing edges are invisible

When extracted relations feed a **knowledge graph** (a store of entities connected by typed relationships, called edges), extraction quality stops being a local metric. A graph query answers by following edges from one entity to the next. It can only follow edges that extraction produced, validation accepted, and promotion wrote.

A relation the extractor missed, or attached to an entity it never resolved, is invisible to every later query. No query depth, ranking change, or score blending brings it back. My inference from that: graph retrieval **recall**, the share of relevant facts a query actually finds, is bounded by extraction recall on the relation types your queries follow. That is an architectural argument, not a measured result, but it changes what to evaluate.

Score recall per relation type, not as one aggregate. Keep a reviewed sample of passages that *should* have produced edges. When a graph query underperforms, check that sample before tuning the query. A missing edge is an ingestion defect, and its fix belongs in the extraction pipeline.

Aggregate precision hides consequences too. A false product mention adds noise. A false account identity leaks data. A missed negation reverses an action. Break errors down by entity type, relation, and what the downstream decision does with them, and compare extractor versions over the same retained sources before you swap one in.

## Guidelines

1. **Store extraction output as proposed until validated.** Test that no record reaches the queryable store without a validation decision.
2. **Require an exact source span for every record.** Reject records whose evidence text isn't at that span in the retained source.
3. **Keep modality, conditions, and attribution as fields.** Assert that “may acquire” never becomes an asserted acquisition.
4. **Allow unresolved entities.** Quarantine records with unresolved identities instead of guessing a match.
5. **Version extractors and keep sources.** Rebuild derived records and indexes from retained documents when the extractor changes.
6. **Measure recall per relation type.** Check missing edges before tuning graph queries.

Extraction makes implicit structure in your documents queryable. It hurts reliability when generated relations lose their source, identity, time, or uncertainty along the way. Extractors propose; validation and domain policy decide what becomes durable knowledge. Next in the [series](https://substack.com/@soypetetech), I'll start on meaning: when those validated relationships are worth an explicit schema or knowledge graph, and when a simpler representation is enough.
