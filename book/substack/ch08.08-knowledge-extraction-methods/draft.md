---
title: Pick an Extractor per Field, Not per Fashion
module: ch08.08-knowledge-extraction-methods
scheduled: 2027-01-13
mood: professor
---

The incident ticket says `INC-20431`. The extraction pipeline sends the whole ticket to a language model, which returns the ticket ID, the date, and a root cause. The ID and date are right. The root cause says "expired TLS certificate," and the ticket never mentions TLS.

That's an invented ticket, but it's a pattern I keep seeing: one extractor for every field, picked because it's the current default. A regular expression would have found that ticket ID for free and with a test I can read. The model was the right tool for one field out of three, and it was also the only field where it added something the source didn't say.

This is part of my [context engineering series](https://substack.com/@soypetetech), where the current stretch is about building a **knowledge graph**: a store of entities (services, tickets, teams) and the typed relationships between them, which an AI system can query instead of guessing. **Extraction** is the step that reads documents and proposes those entities and relationships. In the last post, "Your Ontology Is Not a Prompt," I argued that an **ontology**, the schema of entity types and relationships your domain recognizes, should be compiled into a small, versioned **extraction contract** for each task: the fields, allowed values, and checks a proposal has to pass. This post is about what produces the **candidates**, proposed values that aren't facts yet, that the contract checks.

My argument: choose an extraction method per field, by evidence, and send every method's output through the same contract.

## A field is the unit of decision

A **field** is one thing you want out of a document: a ticket ID, a date, a company name, an incident cause. Fields in the same document can be wildly different problems. Dates in a controlled format, product codes in tickets, company names in contracts, and open-ended causes differ in how ambiguous they are, how many of them you process, and what it costs when one is wrong.

So the question isn't "should we use a large language model (LLM) for extraction?" It's "what is the cheapest method I can inspect that meets this field's error budget?" The **error budget** is how many wrong or missing values you can tolerate for that field, given what happens downstream when one gets through.

Four families of method cover most of what I see. A **supervised tagger** is a model trained on labeled examples to mark spans of text with types; named-entity recognition (**NER**), which finds mentions like "Acme Corp" and labels them as organizations, is the classic case. **OpenIE** (open information extraction) pulls subject–relation–object triples out of sentences without a fixed schema, so you get "gateway / had / expired certificate" rather than a clean `caused_by` edge. A **span** is the exact stretch of source text a value came from; keeping it is how you check a value later.

| Method | Useful when | Common failure | What it gives you |
|---|---|---|---|
| Deterministic parser or rule | format and vocabulary are stable | misses unexpected variation | explicit behavior, cheap regression tests |
| Supervised tagger or classifier | labels are stable and you have annotated examples | domain and distribution shift | predictable throughput, measurable per-class performance |
| OpenIE | you're discovering relations before the schema is settled | noisy, noncanonical triples | broad exploration with source spans |
| Language-model extraction | language varies and the schema can be supplied at runtime | unsupported additions, nondeterminism, cost | flexible candidates, fast iteration |

Read that table as tendencies, not a leaderboard. A sloppy rule can have terrible precision (the share of accepted values that are right). A domain-trained classifier can beat a general model. OpenIE misses relations. A language model can fumble a format a regex handles perfectly. I'm not going to hand you a ranking, because the ranking depends on your documents. Benchmark on representative data.

Also keep each method's job straight. NER finds mentions and types; it doesn't tell you that "Acme" and "Acme Corp." are the same company. OpenIE proposes surface relations; it doesn't give you a domain model. A language model can do several of these steps in one call, but your system still owns normalization, identity, validation, provenance, and retries.

## One contract behind every method

Here's the shape I want: route each field to a method, then validate every candidate the same way, regardless of who proposed it.

![Fields route to a parser, a tagger, OpenIE, or a constrained model; all four feed one shared validation contract, whose promotion policy accepts, reviews, or quarantines.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.08-knowledge-extraction-methods/diagram-1.png)

*Notice that there is one validation box, not four. No method gets to skip it, including the rules.*

**Provenance** is the record of where a value came from: here, the exact source span and the method version that produced it. **Promotion** is the decision that lets a candidate become graph state that later queries can retrieve. Candidates that fail go to human review or to **quarantine**, a holding area where a rejected candidate is kept with the reason it was rejected.

In practice that becomes a **cascade**, an ordered set of methods where each field goes to the cheapest one that can handle it:

1. parse deterministic identifiers, dates, and enumerations;
2. apply domain taggers or classifiers for stable entity types;
3. call a model constrained to the contract's schema for ambiguous passages or complex events;
4. validate every candidate under the same versioned contract;
5. send consequential uncertainty to review;
6. keep source spans and method versions so you can replay how any value was produced.

I'm not claiming "LLM plus rules" is automatically the best hybrid. The right cascade depends on volume, latency, languages, how much review capacity you have, and whether a false acceptance costs more than a missed extraction.

## The code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.08-knowledge-extraction-methods) takes the invented ticket from the top of this post. Regular expressions extract the ticket ID and the date. A fake model, with canned output and no network call, proposes two causes: one the ticket supports and one it invented. There's no trained classifier or OpenIE system in it; those would plug into the same interface.

Every candidate goes through this function, whatever method produced it (`k` is the contract, `c` the candidate, `doc` the source ticket, and `ok` says whether the contract defines `c`'s field):

```go
// The same checks run whether a rule or a model proposed c.
switch {
case !ok:
	return Reject, "field not in contract " + k.Version
case c.MethodVersion == "":
	return Reject, "no method version: cannot replay"
case c.Abstain:
	return Review, "extractor abstained"
case c.Span == "" || !strings.Contains(doc, c.Span):
	return Reject, "span not found in source"
case !rule.Check(c.Value):
	return Reject, "value fails field check"
case c.Method == Model && rule.ReviewModel:
	return Review, "consequential field from a model"
}
```

Run it and the ticket ID and date are accepted, the supported cause goes to review, and the invented cause is rejected because its span isn't in the ticket. The tests also check that the model is never called for rule-routed fields, that a rule candidate with a span that isn't in the source is rejected too, and that a ticket with "opened last Tuesday" makes the date parser **abstain** (decline to answer) instead of guessing.

The supported cause going to review is on purpose. The model's value says "TLS," which the ticket doesn't, and cause is a field I marked consequential. An exact-substring span check is a crude stand-in for real source-support review, which is the next post's topic.

## Evaluate the pipeline, not the category

You only know a method fits a field by measuring it. Build a reviewed corpus that represents your real source formats, rare entities, negation ("the database did *not* fail over"), hedges ("may have been"), pronouns that refer back to earlier entities, conflicting claims, and adversarial text. Then measure per field: precision, recall (how many right values you got), exact source support, identity errors, constraint rejections, abstentions, latency, cost, review rate, and whether downstream questions get answered correctly.

Run new extractors in **shadow mode** first: they process the same documents as the current pipeline, but their output isn't promoted. Compare versions document by document and look hard at the high-consequence differences.

A single aggregate score hides the part you care about. F1, the usual blend of precision and recall into one number, can go down while the system gets safer, because it now abstains on relationships that grant someone access to something. F1 can go up on a system you can't ship, because it invents qualifiers the source never stated. When I compare methods, I want method, contract version, provenance coverage, abstention, latency, and cost on the report, not one number. A useful version of that experiment builds the same graph from the same pages three ways (with spaCy, an open-source NLP library; with a hand-written ontology; and with a model) and compares the resulting schemas and answers against one baseline.

## Guidelines

1. **Route by field, not by document.** Write down which method extracts each field and why; test that rule-routed fields never call the model.
2. **Start with the cheapest method you can inspect.** Use a parser for stable formats and reach for a model only where the language varies.
3. **Validate every method under one versioned contract.** Rules don't get a bypass; reject any candidate whose span isn't in the source.
4. **Record the method and version on every candidate.** Reject candidates you couldn't replay.
5. **Let extractors abstain, and route abstentions and consequential model output to review.**
6. **Compare methods on field-level metrics in shadow mode.** Report abstention, provenance coverage, and cost alongside F1.

Extraction methods produce proposals. Reliability comes from routing, keeping the evidence, validating everything the same way, and promoting on a measured policy. Next in the [series](https://substack.com/@soypetetech), I'll look at that promotion boundary: what validation can actually prove, and why a confident model is not a reason to accept a fact.
