---
title: Route the Assertion, Not the Document
subtitle: Choose the cheapest extraction method that meets each fact's contract, then validate every result before accepting it.
module: ch14.07-extraction-method-selection
mood: professor
scheduled: 2027-03-31
---

A supplier contract arrives as a PDF with an XML e-invoice attached. The whole thing goes into an LLM prompt: “extract the invoice number, due date, parties, renewal terms, and penalties.” The invoice number was sitting in an XML field the whole time.

The penalty clause, the one that can cost real money, gets summarized with the same confidence as the renewal date. This pipeline is invented. Its design mistake is choosing one extractor for fields that have different costs, failure modes, and consequences.

I want to choose the cheapest method that meets each field's definition of correctness. “Cheapest” means cost per extracted fact that survives validation and review, not the price of a model call. That's the comparison behind this installment of my [context engineering series](https://substack.com/@soypetetech).

## Start with the fact you need

**Information extraction** turns documents into structured facts a system can use. I call each extracted fact an **assertion**. An invoice number, a party's role, and a penalty obligation are different assertion types, even when they come from the same document.

Before choosing an extractor, write an **assertion contract**: what counts as a correct result for that type. Include:

- The **source span**, the exact source text supporting the assertion.
- The output schema, allowed labels, and qualifiers such as dates and conditions.
- **Provenance**, the record of where the assertion came from and which method and policy produced it.
- **Abstention**, what the extractor returns when it cannot supply an acceptable answer.
- The downstream consequence of being wrong.

A date shown in search results and a date used to release a payment can be the same string. They do not have the same acceptance policy. I need that distinction before I can decide whether an automated answer is good enough.

## Give each type a route

I call each candidate extraction method a **route**. Start with the simplest credible baseline: a parser for fields in an actual structured format; rules for stable, locally testable patterns; a trained model for repeated statistical labeling; an LLM for ambiguous or changing language where its evaluated quality earns the cost; or human review when consequences exceed demonstrated automated confidence.

Read the XML when the field is in XML. But deterministic does not mean correct: a supplier changes a date format, or two patterns overlap, and a rule can fail consistently. Likewise, unstructured text alone does not justify an LLM. A trained model is not cheap if labels and maintenance dominate the workload.

That list is a starting point, not a universal price ranking. The contract determines which methods qualify; evaluation determines which qualifying route earns its cost.

A **router** is the code that chooses a route and records why. A **hybrid pipeline** combines these methods. My requirement for that pipeline is explicit contracts and shared validation: each route must justify its selection, and none gets to bypass the checks afterward.

A passing assertion is **promoted**, meaning accepted for downstream use. An invalid or uncertain assertion is rejected or **escalated**, meaning sent for inspection or human review.

![A document routes each assertion type to a parser, rules, a trained model, an LLM, or human review, with all routes meeting at shared validation before promotion or escalation.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.07-extraction-method-selection/diagram-1.png)

*Notice that even a human-reviewed assertion must pass shared validation before promotion.*

## Make the decision inspectable

The [full Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.07-extraction-method-selection) uses an invented contract document and fake extractors. Nothing calls a model. Its `Contract` represents an assertion contract; `Choose` returns a `Decision`, which contains a route and a reason.

`Consequence` is an integer-backed enum ordered as `Display`, `Automated`, and `Payment`. `AutoCeiling` is the highest consequence automation was evaluated for. The invoice-number fixture sets `Structured` to true and stays within that ceiling. The penalty fixture sets `LLMMeets` to true but exceeds the ceiling, so it goes to review.

Here is the router's body:

```go
switch {
case c.Consequence > c.AutoCeiling: // stakes beat cheapness
	return Decision{Human, "consequence exceeds automated confidence"}
case c.Structured:
	return Decision{Parser, "field exists in a structured format"}
case c.StablePattern:
	return Decision{Rules, "stable, locally testable pattern"}
case c.ModelMeets: // set by evaluation, not by optimism
	return Decision{Model, "trained model met the contract in evaluation"}
case c.LLMMeets:
	return Decision{LLM, "LLM met the contract in evaluation"}
default: // nothing earned it: a person decides
	return Decision{Human, "no automated route met the contract"}
}
```

The consequence check comes first deliberately. It sends even a structured field to review if the consequence exceeds the configured ceiling. It does not require humans for every payment-related field: the example's due-date contract permits automation at `Payment`.

The important limitation is that `ModelMeets` and `LLMMeets` are hardcoded booleans here. There is no evaluation job behind them, no measured threshold or sample size, and no automatic refresh after a model or prompt changes. They illustrate where evaluation results enter a policy; they are not evidence that a real extractor qualifies.

`Structured` and `StablePattern` also assume their prerequisites hold. The example does not detect a missing XML attachment or implement a fallback chain. In a real router, I would treat a missing expected field as a failed prerequisite, then choose another route only if it meets the same contract. Otherwise, abstain or escalate. “Usually supplied as XML” is not evidence that this document contains it.

## Keep the evidence separate from the value

The example stores an `Assertion` with `Type`, `Value`, `Span`, `Route`, `Reason`, `ExtractorVersion`, and `PolicyVersion`. Validation returns an `Outcome` with `Promoted` and a list of `Problems`. That makes an accepted result and a failed result inspectable without prescribing a database or queue service.

Run it and the invoice number, due date, and party role pass. The penalty obligation is queued for review. The renewal result takes the LLM route and prints this failure: **`escalated: span not found in source`**.

The fake LLM paraphrased the evidence it put in `Span`. That is different from normalizing the extracted `Value`. A value can use a normalized date format while its span preserves the original wording. Grounding checks whether the evidence appears in the source; separate value checks determine whether the normalized result is valid and supported. A span match alone does not establish that relationship.

The example checks empty values, allowed labels, source-span presence, and recorded route and versions. The full contract also needs separate checks for syntax, how many values are allowed, date rules, and whether the assertion names the right entity. Report failures separately so a wrong label and missing evidence do not become one unhelpful “invalid.”

The diagram includes validation after human review. The example stops at the review queue; it prints that status without implementing a queue or processing a reviewer's answer.

Agreement cannot replace these checks. Two extractors can share the same broken upstream parse and agree on the same wrong answer. The example's `Reconcile` function sends conflicting values to review; agreed results still require validation. If rules and an LLM return incompatible dates, averaging them does not produce evidence.

## Test whether the routing policy still earns its place

Evaluate the routes and the router by assertion type. Use precision and recall to establish whether a route meets the contract, and coverage, abstentions, and review rate to expose what it cannot handle. Include format changes and malformed or adversarial inputs. I would inspect abstentions and named validation failures when a supplier's format changes, rather than let an aggregate success rate hide the affected type.

A passing flag describes evaluated behavior, not a permanent property of an extractor. I would re-evaluate affected routes when their inputs, models, or contracts change. Recording the route, its reason, and extractor and policy versions preserves which decision produced an assertion. The example does not implement reprocessing of previously promoted assertions; a changed flag does not retroactively validate them.

Then compare the hybrid with single-method baselines on latency, cost per accepted assertion, and downstream task impact. Routing adds maintenance. If one method meets every relevant contract more cheaply, the router has not earned its place.

## Guidelines

1. **Write a contract per assertion type.** Specify evidence, output, qualifiers, abstention, and consequence before selecting a method.
2. **Check route prerequisites on the actual input.** Parse structured fields when present; make missing inputs fail visibly.
3. **Check consequence before cost.** Escalate beyond evaluated automated capability, even when extraction looks easy.
4. **Validate evidence and values separately for every route.** Record named failures and inspect disagreements.
5. **Preserve the route, reason, extractor version, and policy version with each assertion.** Keep failed validation inspectable too.
6. **Re-evaluate affected types after changes and compare against single-method baselines.** Include abstentions, review burden, and cost per accepted assertion.

I want the cheapest route that meets the assertion's contract and fails visibly when it cannot. That makes method selection an empirical systems decision I can inspect and revise. Next in the [series](https://substack.com/@soypetetech), I'll follow those assertions through storage, caching, correction, and deletion to look at the cost of the whole pipeline.
