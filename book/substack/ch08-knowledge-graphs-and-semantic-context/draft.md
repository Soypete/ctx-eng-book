---
title: The Graph Is Not the Point
module: ch08-knowledge-graphs-and-semantic-context
scheduled: 2026-12-25
mood: confused
---

The compliance assistant was asked which vendors still lack a signed data-processing agreement. It named three. One of them had signed months ago. Its contract folder had simply never been processed, so the vendor had no "signed agreement" link in the store, and the model read "no link" as "no agreement."

That scenario is invented, but the failure is ordinary. Nobody lied. The retrieval worked. The model did what models do with missing information: it filled the gap with the most plausible reading. The store could not say "I never looked," so the answer said "they never signed."

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I argued that anything a pipeline extracts from documents is a proposal until it is validated. This post asks the next question: once you have validated facts about entities and their relationships, what do those facts *mean*, for this task, at this time? My argument is that the answer is a design problem about meaning, not a decision about graph storage. A knowledge graph is one way to carry meaning. It is not the point.

## Meaning has to live somewhere

When I say **semantics**, I mean the agreed meaning of the things your system talks about: what counts as a vendor, what "signed" requires, which agreement replaces which, and when a relationship stops applying. Every application already has semantics. The question is whether they are written down where software can test them, or left in prose for a model to reconstruct each time.

You have several ways to write them down. A **schema** defines the shape of a record: which fields exist and what types they hold. A **taxonomy** is a controlled set of categories, so "processor" and "sub-processor" mean one thing each. An **ontology** goes further: it names concepts, the relationships allowed between them, and what follows logically from those relationships. A **knowledge graph** stores entities as nodes and relationships as edges, often shaped by an ontology.

Relational tables, API contracts, policy models, and event schemas carry meaning too. My rule is to choose the least elaborate representation that makes the decision-relevant meaning explicit and testable. If a column with a check constraint answers the question, you do not need an ontology. If you need to ask how a subcontractor three hops away connects to a customer's data, a graph may earn its keep.

## The distinctions a model will otherwise guess

Whatever you choose, the job is the same: preserve distinctions a model would otherwise have to rebuild from text. Here is the list I check:

- **Identity.** Are "Harbor Logistics" and "Harbor Logistics LLC" the same vendor? Deciding that is **entity resolution**, and it belongs in the system, not in the model's head.
- **Provenance.** Who asserted this relationship, and from which document?
- **Time.** When does it apply? An agreement that expired in January is still in your data in December.
- **Scope and authority.** Which region, contract, or actor does it cover, and who may see it?
- **Coverage.** Did the system actually look? An empty result from a source you never processed is not evidence of anything.

That last one is the opening failure. The model was asked a yes-or-no question over a store that could only answer "link" or "no link." Turning absence into negation was the model's guess, and the store gave it nothing better to work with.

![Sources pass through a meaning layer and validation before the model sees a scoped context; unvalidated proposals are held back.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08-knowledge-graphs-and-semantic-context/diagram-1.png)

*Notice that the model sits near the end: it interprets a bounded context, and the decisions about identity, time, and coverage happen before it.*

## What the model is not allowed to decide

The model still participates. It can interpret a bounded set of facts, propose an extraction, or draft a query. What it should not do silently is:

- decide that two ambiguous records are the same entity;
- turn missing data into a "no";
- invent a missing qualifier, such as a region or an end date; or
- promote a plausible proposal into shared, durable state.

Those decisions belong to the surrounding application, where they can be logged, tested, and reversed. The model gets the result of those decisions, plus the evidence for them.

## Make "unknown" an answer

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08-knowledge-graphs-and-semantic-context) rebuilds the opening scenario with invented vendors. Each **assertion** in its store is a subject, a named relationship (the code calls the name a predicate, such as `has_signed_dpa`), and an object, plus the source document and the dates it applies. The store also keeps a coverage record: which vendors' sources were processed for which relationship. There is no model and no graph database in it, on purpose. The point is the shape of the context, not where it is stored.

Inside the store's `Ask` method, which answers "does this subject have this relationship at time `t`?", the core is:

```go
for _, a := range s.Assertions {
	if a.Subject != subject || a.Predicate != predicate {
		continue
	}
	if a.appliesAt(t) {
		return Answer{Yes, "validated assertion in force", []Assertion{a}}
	}
	expired = append(expired, a)
}
// No edge in force. Only a covered subject lets absence mean "no".
if !s.Covered[subject][predicate] {
	return Answer{Unknown, "source not processed for this predicate", expired}
}
```

Run it and you get three different answers for three vendors: `yes` with the source document, `no` because the only agreement expired, and `unknown` because nobody processed that vendor's folder. The tests pin those down, including that the expired agreement was a `yes` while it was in force. That is the property the opening failure lacked. A store that can say `unknown` gives the model something honest to repeat.

It is a small example. It does not resolve identities or check authorization; it assumes both already happened. Those belong to later posts. What it proves is narrow: the same missing link can mean "no" or "unknown," and only the system knows which.

## When does a graph earn its cost?

Knowledge graphs are genuinely useful when the question is about relationships: shared identifiers across systems, paths of variable depth, or evidence attached to each relationship. They are not universal memory, not a replacement for your authoritative databases, and not a guarantee of truth. A graph built from your sources can be stale, incomplete, wrongly merged, or visible to someone who should not see it.

So treat "a graph will help" as a hypothesis. When I test it, I build the strongest baseline first: embedding-similarity search (dense retrieval), keyword search with BM25, and a reranking model over the same pages. Then I build the graph over those same pages, hold the questions constant, and keep the source page on every extracted edge. If the graph does not beat a good baseline on the multi-hop questions it was meant for (questions whose answer needs several relationships chained together), it did not earn its operational cost.

## Guidelines

1. **Name the decision before the representation.** Write the question the system must answer, then pick the smallest structure (column, taxonomy, ontology, or graph) that makes it testable.
2. **Record coverage separately from facts.** Test that a subject whose sources were never processed returns `unknown`, not `no`.
3. **Attach source and validity dates to every relationship.** Reject an assertion that has no source document.
4. **Resolve identity before you traverse.** Do not follow a relationship from an entity whose identity is still ambiguous.
5. **Pass evidence with the answer.** Give the model the status, the reason, and the source, not just a label.
6. **Benchmark a graph against a strong baseline.** Keep the questions and pages constant, and keep the graph only if it wins on the questions it was built for.

The useful thing here is not a graph. It is a meaning layer that keeps identity, time, source, and coverage visible all the way to the model, so the model interprets decisions instead of inventing them. Next in the [series](https://substack.com/@soypetetech), I'll start building that layer: what schemas, taxonomies, and ontologies each actually promise, and how to pick the smallest one that answers your question.
