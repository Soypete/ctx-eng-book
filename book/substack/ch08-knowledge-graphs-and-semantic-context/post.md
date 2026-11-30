---
title: The Graph Is Not the Point
subtitle: A missing relationship cannot tell you whether an agreement is absent or nobody ever looked for it.
module: ch08-knowledge-graphs-and-semantic-context
mood: confused
scheduled: 2026-12-25
---

The compliance assistant was asked which vendors still lack a signed data-processing agreement. It named three. One of them had signed months ago, but its contract folder had never been processed.

That scenario is invented. The failure is the point: the vendor had no “signed agreement” relationship in the store, and the model read that as “no agreement.” The query returned without an error. The context still failed. The store could not say “I never looked,” so the answer said “they never signed.”

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I argued that anything a pipeline extracts from documents is a proposal until it is validated. Now comes the next question: what do those validated facts mean, for this task, at this time?

A **knowledge graph** represents entities as nodes and relationships as edges. It is one way to carry that meaning. Buying graph storage does not settle what a missing edge means. That decision is still yours. Sorry.

## Start with the decision

When I say **semantics**, I mean the agreed meaning of the things your system talks about: what counts as a vendor, what “signed” requires, and when an agreement stops applying.

My rule is to choose the least elaborate representation that makes the decision explicit and testable. If a column with a check constraint answers the question, use it. If the question needs relationships followed across several systems, a graph may earn its keep.

A schema defines record shape; a taxonomy defines controlled categories; an ontology defines concepts, relationships, and their logical implications. Those are choices for expressing meaning, not a shopping list. Relational tables and API contracts can carry meaning too.

For the vendor question, I need to preserve these distinctions:

- **Identity:** Are “Harbor Logistics” and “Harbor Logistics LLC” the same vendor? Resolving that identity belongs in the application.
- **Provenance:** Who asserted the relationship, and which document supports it?
- **Time:** Does the agreement apply at the time being asked about?
- **Scope and authority:** Which contract or region does it cover, and who may see it?
- **Coverage:** Were the relevant sources actually processed and validated?

Coverage changes how I interpret an empty result. Under an **open-world assumption**, missing information does not establish that something is false. A **closed-world assumption** lets the application treat absence as false within a declared boundary. The mistake is silently assuming that boundary includes a folder nobody opened.

There is another distinction hiding in the question: “never signed” and “no agreement currently in force” are different claims. The example below answers the latter. An expired agreement is evidence that the vendor signed, even when the answer about current coverage is `no`.

## Put meaning before the model

The meaning layer is the application logic that validates facts and assembles the context the model receives. It is not another database you have to buy.

![Sources pass through meaning and validation before the model receives an answer with evidence and coverage; unresolved proposals are held back.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08-knowledge-graphs-and-semantic-context/diagram-1.png)

*Notice that identity, source, time, and scope are checked before the model receives context with evidence and coverage.*

The model can interpret those facts, propose an extraction, or draft a query. It should not silently merge ambiguous vendors, turn missing data into a negative fact, invent an end date, or promote its own plausible extraction into shared state.

Those decisions belong to the surrounding application, where they can be logged, tested, and reversed. The answer must carry the qualifications that made the decision possible.

## Make “unknown” an answer

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08-knowledge-graphs-and-semantic-context) is a small runnable program with invented vendors. There is no model or graph database. It isolates the decision the opening scenario got wrong.

An **assertion** is a subject, a named relationship, and an object, plus its source document and validity dates. The code calls the relationship name a **predicate**; `has_signed_dpa` means a signed data-processing agreement. Its validity dates determine whether that assertion applies at the requested time.

The store keeps coverage separately: `Covered` maps a vendor identifier to a predicate and then to a boolean indicating whether its sources were processed and validated for that relationship. Coverage is not inferred from how many assertions exist.

The `Ask` method answers whether a subject has that relationship at time `t`. Here is its core, verbatim; `expired` collects assertions that do not apply at that time:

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

Run `go run .` from the example directory. Ridgeline returns `yes` with its source document. Harbor returns `no` with the expired agreement as evidence. Copperleaf returns `unknown` because its folder was never processed.

The returned `Answer` has `Status`, `Reason`, and `Evidence` fields. For Copperleaf, those are `unknown`, “source not processed for this predicate,” and no evidence. That is the context intended for the model. The program prints it; it does not send a prompt or serialize a tool response.

Run `go test ./...` to check the store's behavior, including that Harbor's agreement returns `yes` while it is in force. These tests prove a narrow property: the store preserves the difference between `no` and `unknown`. They do not prove a model will preserve it. I would also check the final response to the opening question: Copperleaf must remain unknown, rather than quietly joining the list of vendors without agreements.

## Coverage is a claim too

The example's boolean is deliberately small. Its fixture supplies coverage by hand; no ingestion job maintains it. It assumes identities are already resolved and authorization already happened.

I would make the processing and validation boundary responsible for coverage in an application. “Processed” needs to certify the relevant source scope, not merely that a job started. Not attempted, attempted but failed, and successfully processed with nothing found cannot all justify `no`. The example demonstrates never processed versus processed; it does not implement a separate failure state.

Freshness matters for coverage just as it does for facts. Coverage needs a stated source snapshot and cutoff time. A new contract or corrected source can invalidate what the previous processing established. The boolean cannot express that, and the agreement's validity dates do not tell you when its folder was last checked.

Identity and governance also constrain the answer. Coverage for an ambiguous vendor identifier cannot settle another vendor's status. An agreement withheld from the current reader is not evidence that no agreement exists. Keep the source, applicable time, identity, and permitted scope attached through context assembly; otherwise the model receives a simpler claim than the system can support.

## Make the graph earn its cost

For a fixed question that a relational join can answer, start there. A graph becomes worth evaluating when shared identifiers, paths of variable depth, or evidence on individual relationships matter. It can still be stale, incomplete, wrongly merged, or unauthorized.

For questions answered from documents, here is a comparison protocol, not a reported win: build a strong baseline using embedding-similarity search, keyword search with BM25, and a model that reranks the retrieved results. Compare it with a graph built from the same pages. Hold the questions constant and retain the source page for every extracted relationship.

Focus on questions that require several relationships chained together, often called **multi-hop questions**. Check whether the graph answers them with the required evidence. Include the work of keeping its facts and coverage fresh in the cost. A prettier representation is not a result.

## Guidelines

1. **Write the decision before choosing storage.** Specify whether “no” means never signed, expired, or no applicable agreement found.
2. **Record coverage separately from assertions.** State its source snapshot, scope, and cutoff; test that unprocessed or failed inputs cannot justify `no`.
3. **Keep evidence and qualifications attached.** Require a source and applicable dates, and check identity and permitted scope before supplying context.
4. **Expose status, reason, and evidence together.** Check that the final answer preserves `unknown`, not just that the store returns it.
5. **Test whether a graph earns its upkeep.** Hold sources and questions constant, and require useful answers with evidence before accepting its maintenance cost.

The useful thing is a system that can explain what it knows, when it applies, and whether it looked. A graph can carry that contract, but it cannot choose the meaning for you. Next in the [series](https://substack.com/@soypetetech), I'll unpack what schemas, taxonomies, and ontologies each promise, and how to choose the smallest one that answers your question.
