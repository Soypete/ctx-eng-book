---
title: Pick an Extractor per Field, Not per Fashion
subtitle: Choose methods by each field's errors and consequences, then make every proposal pass the same checks.
module: ch08.08-knowledge-extraction-methods
mood: professor
scheduled: 2027-01-18
---

The incident ticket says “the payments gateway certificate had expired.” The language model returns “expired TLS certificate on the payments gateway.” That sounds reasonable. The ticket never says TLS.

I can find the exact quote the model used. I still can't find those extra letters.

In *Your Ontology Is Not a Prompt*, the last post in my [context engineering series](https://substack.com/@soypetetech), we gave a model a list of relationships it could propose from meeting notes. The application still had to check each proposal against the note. Here's a question I like to ask before we even get that far. Why did we send the ticket ID to a language model?

**Extraction** means reading a document and proposing values for individual **fields**, the pieces of information the application wants. This invented ticket has an ID, an opening date and an incident cause. I can read the ID with a regular expression, a rule that matches a pattern in text. I'd like to see the regular expression for “what went wrong.”

**Choose the method field by field. Make every method show its work.**

## Start with the field

Dates in a controlled format and open-ended incident causes are different problems, even when they live in the same ticket. They differ in ambiguity, volume, and what happens when you get them wrong.

What is the cheapest method I can inspect that meets this field's **error budget**? That's the amount of wrong or missing information I can tolerate given its downstream consequences. I'd measure cost on our own documents, including how often somebody has to review the result.

A few definitions make the choices easier to compare. A **supervised tagger** learns from labeled examples to mark text with types. Named-entity recognition, or **NER**, finds mentions such as “Acme Corp” and labels them as organizations. A classifier assigns a label to an input.

A **schema** defines the types and relationships the application recognizes. **OpenIE**, short for open information extraction, lets you explore relationships before you've settled on a schema. It proposes a subject, relationship and object, like “gateway / had / expired certificate.”

| Method | Useful when | Failure to test |
|---|---|---|
| Parser or rule | Formats and vocabulary are stable | Unexpected variations get missed |
| Supervised tagger or classifier | Labels are stable and annotated examples exist | Performance changes on unfamiliar documents |
| OpenIE | You're discovering relations before settling the schema | Relations are noisy or inconsistently named |
| Language model | Language varies and you can supply the schema at runtime | Unsupported additions, inconsistent results, and cost |

I wouldn't pick a winner from this table. A weak rule can accept garbage. A classifier trained on your documents can outperform a general model. Test them.

Keep the jobs separate, too. NER finding “Acme” and “Acme Corp.” doesn't establish that they're the same company. OpenIE finding a relation doesn't define your domain's schema. A model doing several linguistic jobs in one call doesn't take responsibility for identity, validation, or retries away from your system.

## Put one contract behind every method

Call each proposed value a **candidate**. It isn't a fact yet. An **extraction contract** defines the fields, allowed values, and checks each candidate must pass. Give that contract a version so comparisons can identify which rules were applied.

The shared checks include **normalization**, putting values into a consistent form, and **provenance**, the record of where a proposal came from. Here that includes its **span**, the exact stretch of source text it cites, and the method version that produced it.

If you're building a **knowledge graph**, a store of entities and typed relationships, **promotion** is the decision to make a candidate available as graph state for later queries. Other candidates stay unresolved, go to human review, or enter **quarantine**, where rejected proposals stay with their rejection reasons.

![Each field routes to a parser, tagger, OpenIE, or constrained language model; all routes pass through one shared contract before acceptance, review, or quarantine.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.08-knowledge-extraction-methods/diagram-1.png)

*Follow the parser's arrow to the same validation checks the language model faces.*

In a **cascade**, I use parsers for stable formats, domain taggers for stable entity types, and a model limited to the contract's schema for ambiguous passages or complex events. The routing decision comes from evaluation. It isn't the model declaring itself qualified.

That also doesn't mean every failed parser automatically calls a model. In the example below, routing is fixed per field. When the date parser encounters “opened last Tuesday,” it **abstains**, meaning it declines to answer, and the candidate goes to review. I want that uncertainty visible. Whether a different route is justified depends on measured errors, latency, cost, and review capacity.

## Follow a candidate through the code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.08-knowledge-extraction-methods) is runnable with `go run .` from its directory. It routes the ticket ID and date to regular expressions and the cause to a fake model with canned output. It makes no network call and contains no trained classifier or OpenIE implementation.

Its `Candidate` record carries `Field`, `Value`, `Span`, `Method`, `MethodVersion`, and `Abstain`. Those are proposals and evidence, not just strings to insert into a graph.

Here is the core of the shared validator. `k` is the contract, `c` is the candidate, and `doc` is the ticket text. Just above the switch, `rule, ok := k.Fields[c.Field]` looks up the field's checks. `ok` tells us whether that field exists in the contract.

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

The fake model returns both of these proposals for the same ticket.

| Proposed value | Claimed source span | Outcome |
|---|---|---|
| “expired TLS certificate on the payments gateway” | “the payments gateway certificate had expired” | Review under the rule for model-proposed causes |
| “database failover” | “the primary database failed over” | Reject because the span is missing |

Here's the line I'd put a breakpoint on for the TLS bug. `rule.Check(c.Value)` only checks that the cause isn't empty. The quote exists and the cause has text. Both checks pass. The only thing between that extra “TLS” and automatic acceptance is `ReviewModel`, which sends every model-proposed cause to a person.

The database failover proposal never gets that far. Try finding “the primary database failed over” in the ticket. The validator can't either.

The ticket ID and date pass. Tests also check that rule-routed fields never call the model and that a rule candidate with a fabricated span gets rejected. Rules don't get a backstage pass.

The program returns decisions and reasons. It leaves the review inbox, quarantine storage and the actual judgment about what the quote supports to you.

## Measure the choice, including its limits

Build a reviewed collection of representative documents. Include rare entities, negation, uncertainty such as “may have been,” pronouns referring to earlier entities, conflicting claims, and adversarial text.

For each field, measure **precision** (how many proposed values were right) and **recall** (how many expected values we found). Check source support and identity errors separately. Then look at rejections, abstentions, review load, latency, cost and whether the application answers downstream questions correctly.

Keep spans, method versions and the contract version so you can investigate differences. To replay a decision you'd also need the same ticket revision. The example doesn't pin it or decide what happens to old approvals and rejections when the contract changes.

Run a new extractor in **shadow mode** by processing the same documents without promoting its proposals. Compare versions document by document, especially where disagreements have serious consequences. That gives a contract or method change something concrete to answer for.

**F1** combines precision and recall into one score. A lower F1 can accompany a safer system if it abstains on relationships that control access. A higher F1 can hide unsupported qualifiers. I want the evidence and operational measurements alongside that score, not buried beneath it.

## Guidelines

1. **Assign a method to each field using representative errors.** Test that rule-routed fields never call the model.
2. **Validate every method through the same versioned contract.** Check both that the span exists and that it supports the proposed value.
3. **Retain source spans and method versions.** Include contract versions in comparisons and identify what your replay records cannot reconstruct.
4. **Make abstention an explicit outcome.** Test its route to review or unresolved state, and keep consequential uncertainty out of automatic promotion.
5. **Compare changes in shadow mode.** Inspect high-consequence differences and report field-level quality, review load, latency, and cost.

I'd keep the ID parser's test and the unsupported “TLS” in the same evaluation set. One tells me when I'm paying for a model call I can avoid. The other tells me when my checks would accept more than the ticket says.

Next in the [series](https://substack.com/@soypetetech), *Validated Is Not the Same as True* asks what each check actually establishes before we let an application use a proposal as a fact.
