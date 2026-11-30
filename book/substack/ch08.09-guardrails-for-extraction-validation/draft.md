---
title: Validated Is Not the Same as True
module: ch08.09-guardrails-for-extraction-validation
scheduled: 2027-01-15
mood: professor
---

A support ticket says, "Acme is not renewing with Globex this cycle." The extractor reads it and emits `Acme renews_with Globex`, confidence 0.97. The JSON is valid, both companies exist, and `renews_with` is a relation the schema allows. Every check passes, the statement lands in the graph, and a week later the sales assistant cheerfully tells someone Acme renewed.

That example is invented, but the shape is not exotic. A well-formed false claim is exactly what a schema check is built to let through. Shape was never the question.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued for choosing an extraction method per field: parsers for stable formats, trained taggers for stable labels, a language model where the language varies. Whichever method you pick, it produces the same thing: a proposal, meaning a candidate statement nobody has checked yet. This post is about the boundary that proposal has to cross before anything downstream treats it as knowledge.

## Extracted structure is a proposal

A **knowledge graph** stores facts as statements that connect two entities through a named relation, like `Acme renews_with Globex`. **Extraction** is the step that reads documents and proposes those statements. **Retrieval** is the later step that pulls statements out of the graph and puts them in front of a model or a person as context.

That last part is why this matters. Once a statement is in the graph, retrieval treats it as authoritative. Nobody downstream rereads the ticket. So the moment a proposal becomes a graph statement, which I'll call **promotion**, is the moment you either catch the error or ship it into every future answer.

Here is the narrower contract I want from validation. Validation can establish that a proposal has the right shape, uses relations and entity types the application supports, is backed by the passage it cites, points at the right entities, came from a source allowed to say it, and doesn't break known rules. It cannot establish that the statement is true. "Everything in the graph was validated" is still an overclaim.

That sounds like a downgrade. It isn't. The narrow contract is the one you can actually test, and it stops malformed, unsupported, contradictory, or unauthorized proposals from becoming retrievable facts.

## One threshold is not a guardrail

The tempting design is a single confidence cutoff: accept anything above 0.9. The Acme statement scored 0.97.

A language model's self-reported confidence is not a calibrated probability by default. A **calibrated** score is one where 0.9 means right about nine times in ten on your data, and you only know that if you measured it on labeled examples. Even then, one number blurs different questions: how good is the source, how sure was the extractor, do other extractors agree, did the checks pass? Keep those as separate fields so you can see which one moved.

Confidence also ignores consequence. A wrong "Acme renews with Globex" embarrasses a salesperson. A wrong "Dana has admin access to Billing" can grant access someone should not have. Those should not share an acceptance rule.

## Validate in named gates

So instead of one threshold, I want a sequence of named gates, each one answering a single question:

1. **Structure.** Required fields, types, identifiers, units. Is the relation one the application allows at all?
2. **Semantics.** Do the two entities it connects have the types the relation expects? A person does not `renews_with` a company.
3. **Source support.** Does the cited **span**, the exact passage the extractor points to, exist in the source and actually support the statement? This is where negation, hedging ("may renew"), and attribution ("the customer claims") get caught.
4. **Identity.** Do both names resolve to one entity, inside the right **tenant**, meaning the customer or account whose data this is? "Acme" in your tenant is not "Acme" in someone else's.
5. **Authority.** Is this kind of source allowed to support this kind of statement? A support ticket can say a customer is renewing. It cannot grant admin access.
6. **Promotion.** Accept, send to review, or reject into **quarantine**, a holding area normal retrieval never reads. Decide on consequence as well as uncertainty.

![Extractor output passes structure, type, source-support, identity, and authority gates before a promotion decision accepts it into the graph, sends it to review, or quarantines it.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.09-guardrails-for-extraction-validation/diagram-1.png)

*Notice that nothing reaches the graph retrieval reads without passing every gate, and a rejection still leaves a record.*

The real system also needs a conflict rule for when a new source contradicts an old one: does the new statement replace the old, or do both stand with dates? Decide that explicitly. And remember that a fact missing from the graph is not evidence that it is false. The graph only knows what got extracted.

## What the gates look like in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.09-guardrails-for-extraction-validation) runs invented proposals through those six gates. It calls no model; the proposals stand in for whatever your extractor emits. Each gate returns accept, review, or reject with a reason, and the loop keeps every result:

```go
func Validate(c Catalog, p Proposal) Record {
	rec := Record{Proposal: p, Final: Accept}
	for _, g := range gates {
		d, why := g.check(c, p)
		rec.Gates = append(rec.Gates, GateResult{g.name, d, why})
		if d == Reject { // stop: later gates can't rescue it
			rec.Final = Reject
			return rec
		}
		if d == Review { // remember, but keep checking
			rec.Final = Review
		}
	}
	return rec
}
```

Run it and the 0.97 Acme statement is rejected at the source gate because its span says "not." A 0.99 claim that Dana has admin access, extracted from a ticket where Dana *asked* for access, is rejected at the authority gate. The same claim from the access log, at a lower 0.62, goes to review instead of being accepted: access is high-consequence, so it waits for approval no matter the score. The tests also check that changing confidence never changes a decision.

The negation check in the example is a keyword list. That is deliberately crude and will miss "Acme's renewal fell through." In production, that gate is a real entailment check, meaning a test of whether the passage logically supports the statement, and it needs its own evaluation. The point of the example is the structure: separate gates, named reasons, and no score that skips them.

## Keep the decision record

For every proposal, keep the source and span, the extractor version and the version of the rules it was checked against, the resolved entities, each gate's result, who or what made the final call, timestamps, and whether a later statement replaced it. That **decision record** is how you answer "why does the graph believe this?" six months from now.

Keep rejected high-risk proposals in quarantine too, when policy allows, rather than deleting them. Recurring rejections tell you which extractor, document type, or relation is failing.

Then test the gates like any other code. Write the counterexamples on purpose: a well-shaped false claim, a negated relation, an ambiguous name, a stale source, another tenant's entity, two authoritative sources that disagree, the same document delivered twice. If you already evaluate retrieval with something like [RAGAS](https://docs.ragas.io/) or gate releases with [DeepEval](https://github.com/confident-ai/deepeval), bring that discipline here: a versioned set of cases, and a gate that names which check failed.

What I'd measure: how often false statements get accepted, how often true ones get rejected, how much review finds, how many bad statements escape every gate, how long corrections take, and whether anything downstream ever reads unapproved statements.

## Guidelines

1. **Treat every extracted statement as a proposal.** Nothing enters the graph retrieval reads without passing named gates.
2. **Require a cited span and check it.** Reject a statement whose span is missing from the source, negates it, or doesn't mention both entities.
3. **Resolve identity inside the tenant.** Reject entities that only resolve in another tenant; send ambiguous names to review.
4. **Bind relations to permitted source types.** Write down which source classes may support each relation, and test that the others are rejected.
5. **Never auto-accept on confidence alone.** Route high-consequence relations to review regardless of score, and test that changing confidence doesn't change the decision.
6. **Record every gate result.** Keep the source, span, versions, and decision for accepted and rejected proposals alike.

A reliable graph is not one where everything was validated. It is one where every statement was accepted under a named policy, with its evidence attached. Next in the [series](https://substack.com/@soypetetech), I'll take this pipeline across languages, where a good average score can hide an extractor that quietly fails on one language.
