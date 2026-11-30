---
title: Pick an Extractor per Field, Not per Fashion
subtitle: Choose methods by each field's errors and consequences, then make every proposal pass the same checks.
module: ch08.08-knowledge-extraction-methods
mood: professor
scheduled: 2027-01-13
---

The incident ticket says “the payments gateway certificate had expired.” The language model returns “expired TLS certificate on the payments gateway.” That sounds reasonable. The ticket never says TLS.

This is an invented example, but the failure matters: an extractor can attach a real quote to a value the quote doesn't fully support. Meanwhile, the same pipeline could be spending model calls on a ticket ID that a regular expression—a rule for matching a text pattern—can read directly. Fancy plumbing, same leak.

**Extraction** means reading documents and proposing values from them. A **field** is one thing you want out: a ticket ID, a date, a company name, an incident cause. My argument is simple: choose an extractor per field, using evidence about its errors, and validate every method's output under the same rules.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that your domain's schema belongs in checks you can inspect, not just in the prompt. This time the question is which method should propose each value those checks see.

## Start with the field

Dates in a controlled format and open-ended incident causes are different problems, even when they live in the same ticket. They differ in ambiguity, volume, and what happens when you get them wrong.

I ask: what is the cheapest method I can inspect that meets this field's **error budget**? That's the amount of wrong or missing information I can tolerate given its downstream consequences. “Cheapest” is something to measure on our documents, not a universal promise about a category of tools.

A few definitions make the choices easier to compare. A **supervised tagger** learns from labeled examples to mark text with types. Named-entity recognition, or **NER**, finds mentions such as “Acme Corp” and labels them as organizations. A classifier assigns a label to an input.

**OpenIE**, short for open information extraction, proposes subject–relation–object triples without requiring a fixed schema: “gateway / had / expired certificate.” A **span** is the exact stretch of source text associated with a proposal. A **schema** specifies the types and relationships an application recognizes.

| Method | Useful when | Failure to test |
|---|---|---|
| Parser or rule | Formats and vocabulary are stable | Unexpected variations get missed |
| Supervised tagger or classifier | Labels are stable and annotated examples exist | Performance changes on unfamiliar documents |
| OpenIE | You're discovering relations before settling the schema | Relations are noisy or inconsistently named |
| Language model | Language varies and you can supply the schema at runtime | Unsupported additions, inconsistent results, and cost |

These are tendencies, not rankings. A weak rule can accept garbage. A domain-trained classifier can outperform a general model. Benchmark representative documents before choosing.

Keep the jobs separate, too. NER finding “Acme” and “Acme Corp.” doesn't establish that they're the same company. OpenIE finding a relation doesn't define your domain's schema. A model doing several linguistic jobs in one call doesn't take responsibility for identity, validation, or retries away from your system.

## Put one contract behind every method

Call each proposed value a **candidate**. It isn't a fact yet. An **extraction contract** defines the fields, allowed values, and checks each candidate must pass. Give that contract a version so comparisons can identify which rules were applied.

The shared checks include **normalization**, putting values into a consistent form, and **provenance**, the record of where a proposal came from. Here that includes its source span and the method version that produced it.

If you're building a **knowledge graph**, a store of entities and typed relationships, **promotion** is the decision to make a candidate available as graph state for later queries. Other candidates stay unresolved, go to human review, or enter **quarantine**: rejected proposals retained with their rejection reasons.

A constrained language-model extractor is one asked to produce candidates within the contract's schema. That restriction doesn't establish that its values are supported by the document. It still goes through the shared checks.

![Each field routes to a parser, tagger, OpenIE, or constrained language model; all routes pass through one shared contract before acceptance, review, or quarantine.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.08-knowledge-extraction-methods/diagram-1.png)

*Notice the single validation box: every method passes through it, including rules.*

Call this a **cascade**: use parsers for stable formats, domain taggers for stable entity types, and a constrained model for ambiguous passages or complex events. The routing decision comes from evaluation. It isn't the model declaring itself qualified.

That also doesn't mean every failed parser automatically calls a model. In the example below, routing is fixed per field. When the date parser encounters “opened last Tuesday,” it **abstains**, meaning it declines to answer, and the candidate goes to review. I want that uncertainty visible. Whether a different route is justified depends on measured errors, latency, cost, and review capacity.

## Follow a candidate through the code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.08-knowledge-extraction-methods) is runnable with `go run .` from its directory. It routes the ticket ID and date to regular expressions and the cause to a fake model with canned output. It makes no network call and contains no trained classifier or OpenIE implementation.

Its `Candidate` record carries `Field`, `Value`, `Span`, `Method`, `MethodVersion`, and `Abstain`. Those are proposals and evidence, not just strings to insert into a graph.

Here is the core of the shared validator. `k` is the contract, `c` is the candidate, and `doc` is the ticket text. The lookup retrieves the field's checks as `rule`; `ok` says whether the field exists in the contract.

```go
rule, ok := k.Fields[c.Field] // The same checks run whether a rule or a model proposed c.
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

The fake model proposes these causes:

| Proposed value | Claimed source span | Outcome |
|---|---|---|
| “expired TLS certificate on the payments gateway” | “the payments gateway certificate had expired” | Review: cause is a consequential field from a model |
| “database failover” | “the primary database failed over” | Reject: the span isn't in the ticket |

The first quote exists. The added “TLS” qualifier remains unsupported. The substring check misses that; the policy requiring review of model-generated causes keeps it from being accepted automatically. The second quote doesn't exist, so the validator rejects it earlier.

The ticket ID and date pass. Tests also check that rule-routed fields never call the model and that a rule candidate with a fabricated span gets rejected. Rules don't get a backstage pass.

This is a routing and validation example, not a production review service. It returns decisions and reasons; it doesn't implement a review inbox or persistent quarantine. Its substring check is a stand-in for checking whether the evidence actually supports the value.

## Measure the choice, including its limits

Build a reviewed collection of representative documents. Include rare entities, negation, uncertainty such as “may have been,” pronouns referring to earlier entities, conflicting claims, and adversarial text.

I group the field-level measurements by the decision they inform:

- **Extraction quality:** precision, the share of extracted values that are right; recall, the share of expected values found; source support; and mistaken identities.
- **Operational load:** rejected candidates, abstentions, review rate, latency, and cost.
- **Usefulness:** whether downstream questions get answered correctly.

Preserve source spans and method versions, and report contract versions with results. Those records support investigation and replay—re-running extraction to examine how a value was produced. Don't read the toy record as a complete replay or freshness guarantee: it doesn't pin a source document revision. Nor does a contract version alone specify how previously accepted or quarantined candidates get reconsidered. The example doesn't implement that lifecycle.

Run a new extractor in **shadow mode**: process the same documents without promoting its proposals. Compare versions document by document, especially where disagreements have serious consequences. That gives a contract or method change something concrete to answer for.

**F1** combines precision and recall into one score. A lower F1 can accompany a safer system if it abstains on relationships that control access. A higher F1 can hide unsupported qualifiers. I want the evidence and operational measurements alongside that score, not buried beneath it.

## Guidelines

1. **Assign a method to each field using representative errors.** Test that rule-routed fields never call the model.
2. **Validate every method through the same versioned contract.** Check both that the span exists and that it supports the proposed value.
3. **Retain source spans and method versions.** Include contract versions in comparisons; identify what your replay records cannot reconstruct.
4. **Make abstention an explicit outcome.** Test its route to review or unresolved state, and keep consequential uncertainty out of automatic promotion.
5. **Compare changes in shadow mode.** Inspect high-consequence differences and report field-level quality, review load, latency, and cost.

I want an extractor that earns its place field by field, with evidence I can inspect and a shared boundary between proposals and accepted facts. Next in the [context engineering series](https://substack.com/@soypetetech), I'll look at that promotion boundary: what validation can actually prove, and why model confidence isn't a reason to accept a fact.
