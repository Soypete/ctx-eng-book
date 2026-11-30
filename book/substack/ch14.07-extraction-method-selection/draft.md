---
title: Route the Assertion, Not the Document
module: ch14.07-extraction-method-selection
scheduled: 2027-03-31
mood: professor
---

One supplier contract arrives as a PDF with an XML e-invoice attached. The whole thing goes into one LLM prompt: "extract the invoice number, due date, parties, renewal terms, and penalties." The invoice number was sitting in an XML field the whole time. The penalty clause, the one that can cost real money, gets summarized with the same confidence as the renewal date.

That pipeline is invented, but the design is common: pick one extractor per document and push every field through it. The fields don't share a cost, a failure mode, or a consequence. Putting them behind one extractor ties all three together.

This is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that you can only compare extraction methods against the same contract, meaning the same definition of a correct result, and that the unit to price is an extracted fact that survives validation and review, not a raw model call. This post is about what to do with that comparison: route each kind of fact to the cheapest method that meets its contract.

## The unit is the assertion

**Information extraction** turns documents into structured facts a system can use as context. I call each extracted fact an **assertion**: "invoice INV-0042 is due 2027-04-15," "Acme Widgets is the supplier," "late delivery may incur a fee."

A single document holds very different assertion types. Some are deterministic fields. Some are ambiguous language. Some are relationships you need domain knowledge to interpret. Asking "should we use rules or an LLM for this document?" is the wrong question. Ask it per assertion type.

Before choosing anything, write the **assertion contract** for each type:

- the **source span**: the exact text the value must come from;
- the output schema and allowed labels (supplier or customer, not "vendor");
- qualifiers such as dates and conditions;
- **provenance**: which method, version, and policy produced it;
- **abstention**: what the extractor does when it can't tell;
- the downstream consequence if it is wrong.

That last item does most of the work. A date shown in search results and a date used to release a payment are the same string. They do not have the same acceptance policy.

## Five candidate routes

With a contract in hand, list the candidate methods. I call each one a **route**. I start from the simplest credible baseline and only move down the list when the cheaper option fails the contract:

1. **A parser**, when the field exists in a real structured format. If the invoice number is in XML, read the XML.
2. **Rules**, for stable patterns you can test locally, like an ISO date after "Payment due."
3. **A trained model**, for a repeated statistical labeling task with enough examples to learn from.
4. **An LLM**, for ambiguous or changing language where its *evaluated* quality earns the cost.
5. **Human review**, when the consequence exceeds what any automated route has shown it can handle.

None of these is automatically right. Rules are not exact just because they are deterministic: a supplier changes their date format and your regex fails the same way on every invoice. Text being unstructured is not, on its own, a reason to use an LLM. And a trained model is not cheap if labeling and retraining dominate its cost.

This is not a contest between old and new techniques. It is a routing problem.

## Route by type, then validate everything the same way

A **router** is the code that picks a route for each assertion type and records why. Pipelines that mix methods, often called hybrid pipelines, tend to turn into "run everything and keep whatever agrees." I want the opposite: every item has a stated reason for its route, and every route lands in the same validation. An assertion that passes is **promoted**: written to the store your system later reads context from. One that fails is rejected or escalated to a person.

![A document fans out to five routes by assertion type and consequence, and every route converges on one shared validation step before promotion or escalation.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.07-extraction-method-selection/diagram-1.png)

*Notice that no route skips validation, including the cheap ones.*

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.07-extraction-method-selection) uses one invented contract document and fake extractors; nothing calls a model. Each `Contract` is an assertion contract in code. It records what offline evaluation showed about each route, plus `AutoCeiling`, the highest consequence that automation was evaluated for. The router, `Choose`, returns a `Decision`: a route plus the reason for it. This is its whole body:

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

The order is the argument. Consequence is checked first, then cost from cheapest to most expensive. That reason is stored on the assertion along with the extractor version and the version of the routing policy itself. Six months from now, when someone asks why a penalty clause went to a reviewer and the renewal terms didn't, the answer is in the data instead of in someone's memory.

Run it and four types route automatically while the penalty obligation goes to review. The interesting line is the LLM's renewal terms: the fake LLM paraphrased its source span, the shared check for a verbatim span failed, and the assertion was escalated instead of promoted.

Shared validation means separate, named checks: syntax, allowed labels, grounding (the span really appears in the source), how many values are allowed, date rules, and whether it names the right entity. The example implements a few of them. Each failure is reported on its own, so "wrong label" and "made-up evidence" don't collapse into one vague "invalid."

## Agreement is evidence, not proof

The tempting shortcut is to run two methods and trust whatever they agree on. Agreement is useful evidence. It is not proof when both methods share training data, prompts, or the same broken upstream parse. Two extractors reading the same mangled PDF text can agree on the same wrong answer.

Disagreement isn't something to average away either. If rules say the 15th and the LLM says the 5th, the answer is not the 10th, and a two-out-of-three vote doesn't help much when the voters copied each other. Disagreement is a reason to inspect or escalate. In the example, `Reconcile` sends disagreements to human review, and agreed results still go through validation, where a shared ungrounded span still fails.

## Test the router, not just the extractors

Each route needs its own evaluation, and so does the router that chooses between them. For each assertion type I'd track coverage, precision and recall, abstention rate, review rate, latency, and cost per accepted assertion (one that passed validation), plus the effect on whatever downstream task uses the context. Include format changes and malformed or adversarial inputs, because that's where rules drift and LLMs improvise.

Then compare the hybrid against single-method baselines. Routing adds code, versions, and tests. If one method meets every contract on your data, the router hasn't earned its maintenance cost yet.

Extraction does not need abstract perfection. It needs explicit error tolerances tied to consequences.

## Guidelines

1. **Write an assertion contract per type before choosing a method.** Include source span, allowed labels, abstention, and consequence.
2. **Parse structured fields instead of prompting for them.** If a field exists in XML, JSON, or a table, no model should guess it.
3. **Check consequence before cost in the router.** Send any type whose consequence exceeds what automation was evaluated for to review.
4. **Store the route, its reason, and the extractor and policy versions on every assertion.**
5. **Run every route through the same named validation checks.** Reject any value whose span is not in the source.
6. **Escalate disagreements; never average or vote them away.**
7. **Benchmark the hybrid against single-method baselines.** Keep the router only if it beats them on your production data.

The cheapest extraction method is the least expensive route that meets its contract and fails visibly when it can't. That's an empirical systems decision, not a capability contest. Next in the [series](https://substack.com/@soypetetech), I'll widen the frame from one extraction step to the whole pipeline: what it costs to store, cache, correct, and delete these assertions once they exist.
