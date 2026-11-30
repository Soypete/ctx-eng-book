---
title: Every Guardrail Needs an Address
module: ch10.00-guardrails-and-ontology-based-validation
scheduled: 2027-02-01
mood: broken
---

The expense assistant pays a $900 travel claim that still needs a manager's approval. Then its guardrail fires. A filter scans the reply, spots "I've submitted the payment," and swaps in a polite "I can't do that without approval." The employee reads the refusal. The money has already moved.

That story is invented, but the design is common: one check, bolted onto the end, inspecting text. The filter worked exactly as built. It was simply standing at the wrong door.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I looked at measuring retrieval: did the system find the evidence the answer needed, and how much of what it found was useful? This post is about the other half of reliability: what stops a wrong or unauthorized request, record, or action from getting through, even when retrieval did its job.

My argument: "add guardrails" is not an architecture. A guardrail is a specific check at a named boundary, with a defined result when it fails.

## Four questions before you call it a guardrail

A **guardrail** is any check that stands between something untrusted and something you want to protect. The untrusted thing might be a user's request or a model's output. The protected thing might be a database, a payment, or the model's **context** (everything the model is shown when it answers).

For each one, I want four answers:

1. What condition does it check?
2. Where is it enforced?
3. What evidence does the check use?
4. What happens when it fails?

The filter in the opening has a good answer to the first and a bad answer to the second. It checked "the reply mentions an unapproved payment" after the payment ran.

One more piece of vocabulary. The **host** is the ordinary application code around the model: it holds credentials, calls services, and decides what actually executes. The model can only propose. In the expense case the model proposes a few fields (which report, which category, how much), and the host owns every step from there.

## Place each check at the boundary it protects

A request to a language system crosses several boundaries. Each one protects something different, so each one needs its own check.

- **Input:** who is asking, and is the request well-formed and in scope? Authenticate the user and check that the things they mention exist.
- **Retrieval:** may this user see this record? Check that before the record is fetched into the model's context, not after.
- **Model output:** does the model's proposal parse, use known values, and point at real records?
- **Execution:** right before the side effect, is this exact action on this exact resource still allowed?
- **Postcondition:** after the effect, does the stored state match what was approved? Record the evidence.

Filtering only at the end fails in two ways. If sensitive data reached the model during retrieval, scrubbing the reply doesn't un-show it. If a bad **tool call** (the model asking the host to run an operation) already ran, rewriting the prose doesn't un-pay it. You have to stop those things at the door they walk through.

![A model proposal passes schema, entity, and policy checks, is re-checked at commit, and is verified afterward; failures go to reject, clarify, or human review.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.00-guardrails-and-ontology-based-validation/diagram-1.png)

*Notice that "allowed" at the policy check is not the last word: the commit step asks again.*

## Ontologies describe; schemas and policy decide

A tempting shortcut is "we have an ontology, so we validate against it." An **ontology** is a formal vocabulary: the types of things in your domain and how they relate. It is good at describing. It is not automatically a gate.

Ontology languages like RDFS and OWL were built for inference. If your ontology says only employees submit expense reports, and a record says a vendor submitted one, the reasoner may conclude the vendor is an employee instead of rejecting the record. That is the opposite of what a validator should do.

So pick the mechanism whose behavior matches the requirement. JSON Schema checks shape. Database constraints enforce invariants on stored data. SHACL, a language for writing shape constraints over graph data, rejects records that don't fit. A policy engine answers "may this person do this." A graph query can confirm that a known relationship exists in the data you have; it can't prove the data is complete or the original claim was true.

For the expense payment, two more terms. The **principal** is the authenticated person or service on whose behalf the action runs. The **policy version** names the exact rule set in force, so a decision made under last month's limits can be caught. With those, the chain looks like this:

```text
request schema valid
  -> employee and report identities resolved
  -> principal may read report
  -> policy version is current
  -> amount and category satisfy policy
  -> required approval exists
  -> proposed payment re-authorized at commit
```

## A pass at proposal time is not permission at commit time

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.00-guardrails-and-ontology-based-validation) runs that chain against invented data. It doesn't call a model or move money. A fake proposal goes through output-boundary checks first. Only an `allow` reaches `Commit`, the execution boundary. In this excerpt, `h` is the host, `p` is the model's proposal, and `key` is an **idempotency key**: an identifier for one intended payment, so a retry with the same key can't create a second one. `h.decide` writes every result to an audit log.

```go
// An earlier allow is evidence, not authority: check again before the effect.
if !h.MayPay(principal, p.ReportID) || h.CurrentPolicy() != h.Policy.Version {
	return h.decide("execution", Reject, "re-authorization failed at commit")
}
// Same idempotency key on retry: pay at most once.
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

The tests check the claims, not just the happy path. A permission revoked between proposal and commit is caught at execution, even though the output check already passed. A malformed amount, a category outside the vocabulary, and an over-limit claim are each rejected with no payment. An unknown report asks for clarification instead of guessing. A commit that doesn't match the approved amount goes to review.

## Failure is part of the contract

Notice that the example has more than two outcomes. A validator that can only say yes or no forces every gray case into one of them. Give each check an explicit list: reject, ask the user to clarify, fetch missing evidence, route to a human, answer without taking action, or stop.

Automatic repair is tempting ("the model wrote 'Travel', I'll lowercase it"). It is safe only when the repaired value is validated again and the repair doesn't widen what the user is allowed to do or change what they asked for.

Then log enough to explain each decision later: the policy and schema versions, the decision inputs (redacted where they need to be), the result code, the evidence identifiers, and the final action.

Test the failures on purpose: malformed output, unknown entities, stale policies, contradictory facts, unauthorized paths, amounts right at a limit, instructions injected into retrieved text, and the validator itself being down. A guardrail that fails open, letting the action through when its policy service times out, is a suggestion. Fail closed: no decision means no action.

And measure both directions. How often does an unsafe case escape? How often does a valid request get rejected? How often does a clarification actually resolve the request? How long does a policy decision take? The question is not how many guardrails you have. It's whether each important boundary stops the failures it was built to stop.

## Guidelines

1. **Name the boundary for every check.** If you can't say whether it runs at input, retrieval, output, execution, or postcondition, it isn't designed yet.
2. **Authorize before content reaches the model.** Test that a record the user can't read never appears in the assembled context.
3. **Re-authorize at commit.** Test that a permission revoked after the proposal passed still blocks the side effect.
4. **Reject with a validator, not an ontology.** Validate with schemas, constraints, shapes, or policy; don't expect an ontology's inference to refuse a record.
5. **Give every validator explicit failure outcomes.** Assert that no outcome other than allow produces a side effect.
6. **Fail closed when the validator is down.** Inject a policy-service outage and assert the action does not run.
7. **Track escapes and false rejections together.** A guardrail that blocks everything has perfect safety and no users.

Retrieval quality gets the right evidence in front of the model. Guardrails decide what that evidence, and the model's proposals, are allowed to do. Next in the [series](https://substack.com/@soypetetech), I'll apply this to personalization: why "remembering the user" is really governed data access, and why a model's guess about who you are must never count as authorization.
