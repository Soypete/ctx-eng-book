---
title: Every Guardrail Needs an Address
subtitle: Put each check before the boundary it protects, and make its evidence and failure outcome explicit.
module: ch10.00-guardrails-and-ontology-based-validation
mood: broken
scheduled: 2027-02-01
---

An expense assistant pays a travel claim that still needs approval. Then its guardrail fires: a filter spots “I've submitted the payment” and replaces the reply with “I can't do that without approval.” The employee reads the refusal. The money has already moved.

That's an invented failure, but it exposes the design problem. The filter checked the text exactly as intended. It was standing at the wrong door.

I don't want “add guardrails” on an architecture diagram without an address. A **guardrail** is a check between something untrusted and something you want to protect. It needs a condition, an enforcement point, evidence, and an explicit result when it fails. Otherwise, we're naming an aspiration.

## Give the check somewhere to live

The **host** is the application code around the model: it holds credentials, calls services, and decides what executes. The model proposes fields for an expense payment. The host owns every transition from proposal to payment.

That gives us places to put checks that a web application already needs:

- **Input:** authenticate the **principal**, the person or service on whose behalf the request runs. Validate the request's shape, referenced entities, and scope in request handling.
- **Retrieval:** authorize which records can become search candidates and which can be loaded. This belongs in the data-access path, before content enters the model's **context**, everything it sees when answering.
- **Model output:** parse the proposed fields and check their types, references, quantities, and required evidence before accepting the proposal.
- **Execution:** re-authorize the exact action and resource, enforce business rules and required confirmation, and check versions before the side effect.
- **Postcondition:** verify that the committed state matches the approved action, then record the evidence.

Retrieval deserves more than “check permissions somewhere.” Finding candidate records and loading their contents are both authorization boundaries. The authenticated principal must determine what the data-access path can return. A test should assert that unauthorized content never reaches the assembled context; a polite final answer proves nothing about that boundary.

The same distinction matters for a **tool call**, a model's request for the host to run an operation. **Prompt injection** is untrusted content trying to act as instructions. If retrieved text steers the model toward a payment proposal, the execution check still has to require permission and approval for that payment. Retrieved text is evidence to assess, not authority to execute.

Filtering the answer afterward cannot un-show private data or un-pay an expense. These checks protect different things.

## Describe the domain, then enforce the rules

An **ontology** defines domain vocabulary and relationships. A **knowledge graph** holds assertions about particular things using that vocabulary. Neither automatically rejects invalid records.

Ontology languages such as RDFS and OWL can infer types from relationships instead of rejecting a record whose types don't match your expectations. That's useful for inference. It isn't the refusal behavior an expense validator needs.

Pick the mechanism by what it must enforce. JSON Schema checks structure. Database constraints and application rules enforce invariants. SHACL defines constraints over graph data. A policy decision determines whether an action is permitted. A graph query can confirm a relationship in a versioned dataset; it cannot prove the dataset is complete or the original assertion is true.

For our expense, the host must resolve the employee and report, establish that the principal may read the report, check the amount and category against policy, and require the necessary approval. The **policy version** identifies the rule set used for that decision. Checking that version is part of checking whether the decision still applies.

I want the evidence behind each answer, too. Which report established approval? Which policy supplied the category limit? A valid field is not proof of a true claim, and a relationship in a graph is not permission to spend money.

![A model proposal passes schema, report, and policy checks, is checked again at commit, and reaches ledger verification; failures lead to rejection, clarification, or review.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.00-guardrails-and-ontology-based-validation/diagram-1.png)

*Notice that an allowed proposal still faces an execution check before payment and a state check afterward.*

## An earlier allow is evidence, not authority

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.00-guardrails-and-ontology-based-validation) runs the expense proposal through output validation, execution, and postcondition checks using invented data. It calls neither a model nor a payment service.

Here, `h` is the host, `p` is the proposal, and `principal` identifies the caller. `h.Policy.Version` names the policy loaded for proposal validation; `h.CurrentPolicy()` supplies the version currently in force. The demo makes them equal by default. Its stale-policy test changes the latter to exercise rejection.

The caller supplies `key`, an **idempotency key** identifying one intended payment so a retry doesn't create another. The demo uses a generated label and reuses the same key in its retry test; it doesn't derive a production payment identity. `h.decide` returns a decision and appends it to the audit log. This excerpt is from `Commit`:

```go
if !h.MayPay(principal, p.ReportID) || h.CurrentPolicy() != h.Policy.Version {
	return h.decide("execution", Reject, "re-authorization failed at commit")
}
if _, done := h.Ledger[key]; !done {
	if err := h.Pay(key, p.Cents); err != nil {
		return h.decide("execution", Review, "payment outcome unknown: "+err.Error())
	}
}
// Postcondition: the committed state must match what was approved.
if h.Ledger[key] != p.Cents {
	return h.decide("postcondition", Review, "ledger does not match proposal")
}
```

The tests exercise a permission revoked after proposal validation, a stale policy, malformed amounts, unknown categories, missing approval, and unknown reports. They also check retries and a committed amount that doesn't match the proposal. These are specific failure tests, not a measured safety rate for a deployed system.

There are limits worth keeping visible. The code checks permission before calling `Pay`; it doesn't demonstrate an atomic authorization-and-payment operation. A change between those steps remains a race. Its “current” policy is a callback, not proof that a real permission or policy source is fresh. Its ledger is an in-memory map, not a demonstration of reading committed state from a distributed store.

The example gives those responsibilities an address. It doesn't settle their production implementation. Rechecking stale evidence still leaves you with stale evidence.

## Make failure a usable result

The example returns a `Decision` containing `Boundary`, `Outcome`, and `Reason`. That gives the caller something concrete to handle. An unknown report returns `clarify`; missing approval returns `review`; a forbidden action returns `reject`. Only an output `allow` advances to execution.

Those results should drive the user interaction: ask which report was intended, surface the approval requirement, or explain the rejection. A postcondition review is different: the effect has already happened and needs investigation. Don't present it as a payment safely prevented.

The broader contract can also retrieve missing evidence, give an answer without taking action, or stop. Automatic repair needs the same discipline: validate the repaired value again, and don't broaden authority or change user intent.

Record policy and schema versions, appropriately redacted decision inputs, result codes, evidence identifiers, and the final action. That connects a decision to the data and rules that supported it. The demo's small audit record isn't that complete provenance record; dumping every proposal into a log isn't a substitute for deciding what belongs there.

Test the boundaries with malformed output, contradictory facts, stale policies, unauthorized paths, amounts at limits, injected instructions, and validator outages. **Fail closed** means no decision produces no action; **fail open** means an unavailable check lets the action through.

Measure unsafe escapes alongside false rejections using cases whose expected outcomes are known, including valid requests and planted attacks. Track clarification success, policy-decision latency, and postcondition failures too. Blocking everything is easy. It also makes for a very quiet product.

## Guidelines

1. **Name each check's boundary, condition, evidence, and failure outcome.** Require all of them in the implementation review.
2. **Authorize candidate selection and content loading before model exposure.** Assert that unauthorized content never enters context.
3. **Re-authorize the exact action at execution.** Test revoked permission and stale policy; document what the check assumes about freshness and concurrent changes.
4. **Use validators for rejection.** Assert schema, relationship, and policy failures explicitly instead of expecting ontology inference to refuse them.
5. **Return explicit outcomes and verify committed state.** Test both blocked proposals and effects that require postcondition review.
6. **Fail closed on validator outages.** Assert that an unavailable decision cannot permit the protected action.
7. **Measure escapes and false rejections together.** Keep expected outcomes and decision evidence with the failure tests.

I want every consequential boundary to have a check I can locate, test, and explain from its evidence. Better context helps a model propose something useful; the host still decides what may happen. Next in my [context engineering series](https://substack.com/@soypetetech), that same distinction applies to personalization: remembering a user means governing access to their data.
