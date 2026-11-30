---
title: Pipe Envelopes, Not Prose
subtitle: Keep source, freshness, authorization, and failure status attached until the next stage has checked them.
module: ch12.02-pipes-files-explicit-interfaces
mood: confused
scheduled: 2027-03-01
---

The refund policy arrived with an expiry timestamp. The retrieval step turned it into a tidy sentence, and the timestamp disappeared. The support assistant then answered from an expired policy.

That's the invented failure in the Go example below. Nothing crashes. The information needed to reject the policy exists, but the system throws it away at the handoff. Apparently the timestamp didn't make the editorial cut.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The previous post argued for splitting systems at boundaries with testable contracts. Here I want to make that contract concrete: keep the information your code needs to decide whether the next step may use an item.

## The sentence is missing the decision

A **pipeline** is the code that moves context from sources to the model: retrieve, validate, rank, assemble, then call the model. Each step is a **stage**. A **boundary** is the handoff between stages.

UNIX pipes compose byte streams. Context needs more than bytes because the text alone doesn't tell the next stage whether it may use it. I want the handoff to preserve:

- **Provenance:** the trail back to the source and the authority under which it supplied the item.
- **Type and schema:** what the item represents, its identifier, and the version of the structure the consumer must understand.
- **Authorization:** which actor and purpose the item was admitted for, and the decision that allowed it.
- **Freshness and status:** when it is valid, and whether the producing stage succeeded or returned an incomplete result.

A sentence can mention those things. But turning structured fields into prose makes the next stage recover distinctions it previously could check directly. The pipeline can only enforce the distinctions it still has.

An **envelope** is a versioned wrapper that carries this metadata beside the payload, the actual content. In the Go example, the refund policy's envelope names `policy-service` as its source, identifies the policy in the payload, and carries an authorization decision for `policy-lookup`.

That is a starting contract, not complete provenance for every source. A source name doesn't answer every question about authority or freshness. Define what the receiving stage needs, then reject incomplete provenance before spending work on the item.

## Put the check at the handoff

The envelope belongs wherever the handoff happens. It can be a function's return value or the structured body passed between services. The important part is that the consumer receives checkable fields, rather than only the text extracted from them.

An error also needs a distinguishable result. By **typed error**, I mean a failure the caller can identify in code, such as expired context or an unsuccessful upstream stage. A timeout must not become an empty success that the next stage interprets as “nothing found.” Deadlines and cancellation must survive the handoff too, so a stage doesn't keep spending work after the request should have stopped.

![A policy envelope passes schema, status, authorization, and freshness checks before transformation and the model stage; rejected items produce a typed error and audit event.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.02-pipes-files-explicit-interfaces/diagram-1.png)

*Notice that rejection happens before the model call, while accepted items retain provenance through the next handoff.*

The diagram describes the contract I want. The [full Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.02-pipes-files-explicit-interfaces) demonstrates a narrower part: an already-expired policy reaches the model when flattened early, and gets rejected when its envelope survives. Here is its boundary validator, with comments explaining the checks:

```go
func Validate(it Item, now time.Time, purpose string) error {
	switch {
	case it.Schema != "context-item/v2": // don't guess an unsupported structure
		return fmt.Errorf("%w: %q", ErrSchema, it.Schema)
	case it.Status != "ok": // incomplete upstream work isn't an empty success
		return fmt.Errorf("%w: status %q from %s", ErrNotOK, it.Status, it.Source)
	case it.DecisionID == "" || it.Purpose != purpose: // keep purpose attached
		return fmt.Errorf("%w: %q", ErrUnauthorized, purpose)
	case !it.ExpiresAt.IsZero() && !now.Before(it.ExpiresAt): // reject before use
		return fmt.Errorf("%w: %s expired", ErrExpired, it.Payload["policy_id"])
	}
	return nil
}
```

The tests check that the prose path passes the stale payload through, while the envelope path returns `ErrExpired` without calling the model. Another fixture changes the upstream status to `partial` and expects `ErrNotOK`. That's a useful test to borrow: incomplete retrieval must remain distinguishable from a successful search with no matches.

The example's “model” counts calls and echoes text. It proves where validation stops work, not how a real model answers. It has no policy service, authorization engine, or deadline propagation.

Its limits matter. The caller supplies `purpose`; checking that string and a nonempty decision ID does not verify the decision's authority. The expiry check catches an item already marked expired, not a source change before that timestamp. And accepting only `context-item/v2` demonstrates rejection of an unsupported structure, not a complete schema-evolution policy. The contract need not force every stage to share one universal representation.

For the customer-facing failure, I would map `ErrExpired` to “I can't confirm the current policy.” The example doesn't implement that response. It gives the application an explicit failure to handle, instead of silently allowing an answer from rejected context.

## Keep the envelope through model-written stages

A summarizer is also a stage, even when a model writes its payload. A summary still needs a trail back to its sources and the conditions under which it may be used. Otherwise summarization recreates the opening bug halfway through the pipeline.

I would treat the generated text as a new payload whose surrounding code must preserve the required provenance, authorization, freshness, and failure status. This post doesn't prescribe how to combine those fields across multiple sources. That rule belongs in the transformation's contract; a fluent summary is not evidence that the rule was followed.

**Final assembly** is the step that turns accepted context into the model's input. This is where prose belongs, after validation. I would render the source and relevant validity information alongside the accepted policy text, while keeping the structured envelope available to the surrounding code. Putting an expiry in the prompt cannot replace checking it before the call.

The demo is deliberately simpler: after validation it renders only the policy identifier and text. It demonstrates the early-rejection check, not complete provenance preservation through assembly. Keep that distinction when borrowing the code.

## Share the wrapper, preserve the operation

The same argument limits the “everything is a file” analogy. A database snapshot, a search, a graph traversal, and an event subscription have different query, consistency, and authorization behavior. Hiding them behind `open(query)` hides guarantees the consumer needs.

I would share the envelope and the rules for errors, deadlines, and cancellation while keeping operations explicit: `lookup`, `search`, `traverse`, `subscribe`. The wrapper carries the contract; it doesn't make those operations interchangeable.

Then test each stage and the chain for malformed envelopes, incompatible schema versions, partial output, timeouts, duplicate delivery, cancellation, and lost provenance. Record contract violations and dropped metadata at those same boundaries. The useful question is concrete: did the next stage receive the information its checks require?

## Guidelines

1. **Return an envelope from retrieval.** Keep source, schema, authorization, freshness, and status beside the payload; verify that the next stage receives them.
2. **Validate before spending work.** Test that rejected input cannot trigger the next model or network call.
3. **Keep failures distinguishable.** Test partial output separately from empty success, and map rejection to an explicit application response.
4. **Preserve metadata through transformations and assembly.** Inspect what survives a summary and what reaches the final model input; keep enforcement in code.
5. **Keep operations explicit.** Document the consistency and authorization guarantees of each operation instead of hiding them behind a generic file read.
6. **Test the handoffs as a chain.** Include cancellation, duplicate delivery, incompatible schemas, and provenance loss, not just valid payloads.

I want small transformations whose outputs the next stage can check. An envelope earns its place by keeping those checks possible all the way to assembly. Next in the [series](https://substack.com/@soypetetech): giving a task a named set of eligible sources is useful, but what actually prevents it from reaching outside that set? That's the distinction between a logical namespace and infrastructure isolation.
