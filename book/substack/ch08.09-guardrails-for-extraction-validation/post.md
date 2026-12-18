---
title: Validated Is Not the Same as True
subtitle: Treat extracted statements as proposals, and make every acceptance decision carry its evidence and policy.
module: ch08.09-guardrails-for-extraction-validation
mood: professor
scheduled: 2027-01-15
---

A support ticket says, “Acme is not renewing with Globex this cycle.” The extractor reads it and emits `Acme renews_with Globex`. The JSON is valid, both companies exist, and the application allows that relation—so a pipeline checking only those things accepts a false statement.

This is an invented example. But the bug is familiar: we checked whether the output fit, then treated that as evidence it was right. The braces are doing their job. We gave them somebody else's job too.

A **knowledge graph** stores statements connecting entities through named relations, like `Acme renews_with Globex`. **Extraction** reads source material and proposes those statements. **Retrieval** later pulls statements from the graph to give a person or model context. If retrieval treats an accepted statement as authoritative, the extraction mistake becomes an answer mistake.

The last post, “Pick an Extractor per Field, Not per Fashion,” chose an extraction method for each field. Whichever method wins, its output still needs a boundary before retrieval can use it. An extracted statement is a **proposal**, a candidate that has not yet earned acceptance. **Promotion** is the decision to make it available to normal retrieval. Validation supplies evidence for that decision; it does not certify universal truth.

## Give validation a contract it can keep

Validation can check shape, supported terms, preserved evidence, and compliance with known application rules. A statement can pass those checks and still be wrong. “Everything was validated” tells me very little until I know what the checks were.

My alternative is a sequence of **gates**, named checks that answer separate questions. Put them at the boundary where ingestion turns proposals into retrievable statements:

1. **Structure:** Are required fields, identifiers, types, and units present? Is the relation allowed?
2. **Semantics and time:** Do the entities have the types the relation requires, is its direction correct, and does the statement satisfy the application's temporal rules?
3. **Source support:** Does the cited **span**, the exact supporting passage, exist in the source and support the statement? Preserve negation, uncertainty such as “may renew,” and attribution such as “the customer claims.”
4. **Identity:** Do the names resolve under the application's identity rules, within the right **tenant**, meaning the customer or account whose data this is? An ambiguous name needs review; another customer's entity is not a substitute.
5. **Authority and conflicts:** Is this **source class**, the kind of record such as a support ticket or an access log, permitted to support this relation? If accepted evidence conflicts, apply an explicit rule for which statement replaces the other or whether both remain with dates.
6. **Promotion:** Accept, request human or policy review, or reject according to consequence and uncertainty. Keep rejected proposals in **quarantine**, a holding area normal retrieval cannot read, when retention policy permits.

![Proposals pass named checks before promotion accepts them into the graph, requests review, or rejects them into quarantine.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.09-guardrails-for-extraction-validation/diagram-1.png)

*The diagram shows the example's core gates: review and quarantine are separate from the graph normal retrieval reads.*

The important distinction is support versus authority. A passage can mention admin access without being an authorized record of an access grant. Passing the source check cannot waive the authority check.

## Keep confidence in its lane

A language model's self-reported confidence is not a calibrated probability by default. **Calibration** means checking whether scores correspond to observed correctness on labeled examples. Without that measurement, I would not use the score as a probability of truth.

Keep source quality, extractor confidence, agreement between extractors, and validation results separate. They describe different uncertainties. Confidence remains useful as a feature to evaluate when setting promotion thresholds on a labeled validation set, separately for each relation type. It is not a permission slip to skip the gates.

Consequence matters too. Some identity, policy, and authorization statements need an authoritative source or explicit approval regardless of score. A proposal waiting for review has not been promoted. Normal retrieval must not treat that pending proposal as accepted knowledge.

## Start with the acceptance loop

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.09-guardrails-for-extraction-validation) is a small runnable program using invented proposals; it calls no model. Its README includes commands to run the program and tests.

Its `Proposal` holds the subject, relation (named `Predicate` in the code), object, tenant, source ID, cited span, confidence, and extractor version. A separate source record holds the source class and text. The application's `Catalog` supplies sources, candidate entities, and relation rules. `Record` retains the proposal, gate outcomes, and final decision.

Here is the control flow, taken from that program:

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

A rejection stops the chain. A review result stays pending while later checks run; a later acceptance cannot erase it. The record contains every gate that actually ran, including its reason.

The authority check is a lookup: fetch the source's class and compare it with the relation's `AllowedSources`. In the example, `has_admin_access` permits only `access_admin_log`. A ticket where Dana requested access fails that check. An access log passes authority but still goes to review because the example marks that relation as high-consequence.

Confidence is recorded but does not affect this example's decisions. Its tests deliberately vary the score to verify that boundary. That is a teaching policy, not evidence that every production system should ignore uncertainty.

## Test the hard gate, not just the loop

The example rejects the Acme proposal because its span contains a negation cue. It also checks that the span exists and mentions both named entities. Those are limited checks, not proof that the passage supports the relation.

An **entailment check** asks whether the cited passage actually supports the proposed statement. Finding both names is insufficient. “May renew” is not “renews,” and reporting somebody else's claim does not make it the source's own assertion. A validator needs cases that distinguish those meanings.

The example's keyword list does not solve that problem. It also does not implement persistence, conflict handling, or calibration. I would test the source validator independently, then test the entire chain with labeled counterexamples: well-shaped false statements, negation, ambiguous names, stale sources, unauthorized tenants, and conflicting authority. Keep that case set versioned so a rule change can be compared against the same evidence.

For a first measurement, count false acceptance as accepted false proposals divided by labeled false proposals, and false rejection as rejected true proposals divided by labeled true proposals. The labels come from that curated validation set. These measurements describe the tested cases; they are not a count of every error escaping into production. Separately, verify that downstream retrieval cannot use unapproved state.

## Acceptance needs a history

A **decision record** is the evidence and policy history behind a proposal's outcome. Retain the source and span, extractor version, version of the validation rules, normalized statement, resolved identities, gate results, reviewer or policy decision, timestamps, and whether another statement superseded it—meaning replaced it under the declared rules.

That record connects freshness to governance. A passage supporting a statement at an earlier time does not automatically establish that it remains current. Declare the temporal and authority rule: does new evidence replace the accepted statement, or do both coexist with their dates? While review is pending, the new proposal remains unavailable; any earlier statement must still satisfy the application's temporal rules.

Human or policy review must produce a recorded decision. “Someone looked at it” is not enough to explain why retrieval can now use it.

Test duplicate delivery, changes to allowed entity and relation definitions, deletion, and replay as well. Replay means processing retained inputs again. Check whether the resulting state and decision history follow the declared policy. The small Go example does not provide that storage machinery.

Keep rejected high-risk proposals when policy permits, so recurring failures remain inspectable. And remember that a statement missing from the graph is not evidence that it is false: absence is not a substitute for source evidence.

## Guidelines

1. **Gate promotion explicitly.** Test that review and quarantine records never enter normal retrieval.
2. **Check what the cited passage supports.** Include negation, uncertainty, and attribution in the validator's labeled cases.
3. **Resolve identities within the tenant.** Reject cross-tenant matches and route ambiguous names to review.
4. **Bind each relation to permitted source classes.** Test unauthorized sources even when their statements look plausible.
5. **Set acceptance policy by consequence and measured uncertainty.** Require the specified authority or approval regardless of confidence.
6. **Preserve and test the decision history.** Record evidence, rule versions, decisions, and replacement state; exercise stale evidence, conflicts, deletion, duplicate delivery, and replay.

I want a graph whose statements were accepted under named policies, with evidence and limitations that retrieval preserves. That is a claim we can inspect and test. “Validated, therefore true” is not. Next in my [context engineering series](https://substack.com/@soypetetech), I'll take this boundary across languages, where aggregate accuracy can hide an extractor's failures in a particular language.
