---
title: Pipe Envelopes, Not Prose
module: ch12.02-pipes-files-explicit-interfaces
scheduled: 2027-03-01
mood: confused
---

A customer asks the support assistant whether she can still return a jacket she bought 50 days ago. The assistant says yes: refunds are allowed within 60 days. That was true until yesterday, when the refund policy changed to 30 days. The policy service knew. It returned the old policy with an expiry timestamp attached. Then the retrieval step turned the result into a tidy sentence, "Policy refund-v3: refunds allowed within 60 days," and the timestamp never made it to the next step.

Nothing crashed. Every step did its job. The information that would have stopped the wrong answer existed, and the system threw it away when one step handed its result to the next.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post borrowed an old UNIX idea: build AI systems from small parts, and split them only where the handoff is a contract the next part can test. This post is about what that contract should look like. My answer: pass envelopes between stages, not prose.

## Bytes were enough for UNIX

A **pipeline** here is the code that gets context from sources to the model: retrieve, validate, rank, assemble, then call the model. Each step is a **stage**, and the place where one stage hands its output to the next is a **boundary**.

UNIX pipes compose byte streams, and that works because `grep` doesn't need to know who is allowed to read a line or whether it went stale an hour ago. Context pipelines do. Whether a stage may use an item depends on things that are not in the item's text:

- **Where it came from and under whose authority.** Which source, which owner, which version. This trail is called **provenance**.
- **What it is.** Its type, its identifiers, and the version of the schema it was written in.
- **Who may use it, and for what.** The actor, the **purpose** (refund lookup, not marketing), and the authorization decision that let it in.
- **Whether it is still good.** When it took effect, when it expires, and whether the stage that produced it succeeded or returned a partial result.

Turn the item into a paragraph and all four go with it. The model may still read "expired yesterday" if you wrote that into the sentence, but your code can't check a sentence. Neither can an audit log, a deadline, or a policy check. The pipeline can only enforce the distinctions it still has.

## Put the metadata on the outside

An **envelope** is a small, versioned wrapper that carries that boundary metadata beside the payload. Here is the refund policy from the opening, as the policy service actually returned it:

```json
{
  "schema": "context-item/v2",
  "status": "ok",
  "source": "policy-service",
  "effective_at": "2026-05-09T12:00:00Z",
  "expires_at": "2026-08-06T12:00:00Z",
  "authorization": {"decision_id": "authz-81", "purpose": "policy-lookup"},
  "payload": {"policy_id": "refund-v3", "text": "refunds allowed within 60 days"}
}
```

Retrieval, validation, ranking, and assembly each take envelopes in and put envelopes out. Every stage passes the metadata along. That includes errors and cancellation. A stage that times out returns an envelope that says so, not an empty string the next stage reads as "nothing found." When the request is cancelled or its deadline passes, the next stage hears about it too.

That lets each stage check before it spends anything:

![A context item passes a validation gate before any stage spends work on it](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.02-pipes-files-explicit-interfaces/diagram-1.png)

*Notice that the rejection happens before the model stage, and it produces a typed error, not a shorter prompt.*

The envelope is a contract at each handoff. It does not have to be one universal format that every stage in your company shares. A ranking stage might reject a `context-item/v1` it no longer understands, or an item with missing provenance, before it spends a network call or a model call on it. That rejection is the whole point.

## The same item, two pipelines

The [companion example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.02-pipes-files-explicit-interfaces) is a small Go program that runs the refund scenario both ways. The prose pipeline flattens the item to a sentence and calls the model. The envelope pipeline runs one check at the boundary:

```go
func Validate(it Item, now time.Time, purpose string) error {
	switch {
	case it.Schema != "context-item/v2": // reject schema skew, don't guess
		return fmt.Errorf("%w: %q", ErrSchema, it.Schema)
	case it.Status != "ok": // a partial upstream result is not "no results"
		return fmt.Errorf("%w: status %q from %s", ErrNotOK, it.Status, it.Source)
	case it.DecisionID == "" || it.Purpose != purpose: // authorized for *this* use
		return fmt.Errorf("%w: %q", ErrUnauthorized, purpose)
	case !it.ExpiresAt.IsZero() && !now.Before(it.ExpiresAt): // stale is a failure
		return fmt.Errorf("%w: %s expired", ErrExpired, it.Payload["policy_id"])
	}
	return nil
}
```

The tests make the point in both directions. The prose pipeline calls the model once and answers "60 days," and the flattened text no longer contains the expiry, the decision ID, or the purpose. Nothing downstream could have caught it. The envelope pipeline returns `ErrExpired` and makes zero model calls. Each failure has its own error type, so an audit log can tell "stale" from "unauthorized" from "upstream was partial."

It's deliberately small. There's no real policy service, no deadline propagation, and the "model" just counts calls. It shows one thing: a check you can only run while the metadata still exists.

## "Everything is a file" is an analogy

The other UNIX idea people reach for is the file: give every context source a path and an `open()`, and the model can browse. Files do give you stable names and simple read and write semantics, and that part is worth keeping.

But a SQL snapshot, a semantic search, a graph traversal, and an event subscription behave differently. They differ in consistency (is this a point-in-time read or a live feed?), in how you query them, and in how authorization is enforced. Hide all of them behind `open(query)` and the abstraction leaks. The caller can no longer tell which guarantees it is relying on.

So I share the envelope and the same rules for errors, deadlines, and cancellation, and keep the operations typed: `lookup`, `search`, `traverse`, `subscribe`. Implementations can still be swapped. Consumers still know what they're getting.

The same caution applies to two related ideas:

- **Progressive disclosure** means letting a workflow read a short summary of a domain before it loads full documents, like reading a directory listing before opening files. It cuts down on blindly loading context, but it still needs depth and loop limits, freshness, provenance, and evaluation. A directory tree is not a data model, and it is not an authorization system.
- **Mounted context** treats a task's eligible sources like filesystems mounted for that task. It's a good mental model if the mount table, the list of what a task can see, records the backend, allowed operations, policy, consistency, how long the mount lives, and a call or token budget for each source. The table should never contain secrets, and a path permission never replaces the check the backend itself enforces.

## Test the seams

If the boundaries are where meaning gets lost, test there. Test each stage alone and then as a chain, with fixtures for malformed envelopes, schema skew (two stages on different schema versions), partial output, timeouts, duplicate delivery, cancellation, and provenance that goes missing on the way through.

Then measure the same things in production: contract violations per stage, metadata dropped between stages, queue depth, end-to-end latency, and whether you can replay a request from its recorded envelopes and get the same context.

## Guidelines

1. **Pass envelopes between stages, not prose.** Keep source, status, freshness, authorization decision, purpose, and schema version beside the payload until the final assembly step.
2. **Validate at every boundary before spending work.** Test that an expired, unauthorized, or wrong-schema item never triggers a model or network call.
3. **Return typed errors, not empty results.** A timeout or partial upstream result must be distinguishable from "nothing found" in the next stage and in the audit log.
4. **Keep typed operations behind a shared envelope.** Use `lookup`, `search`, `traverse`, and `subscribe` instead of one `open(query)` that hides consistency and authorization differences.
5. **Keep secrets out of mount tables, and keep enforcement in the backend.** A mounted path tells a task where to look; the backend still decides what it may read.
6. **Test the chain with failure fixtures.** Include mismatched schema versions, partial output, duplicate delivery, cancellation, and lost provenance.

The pipe analogy earns its place when it gives you small, typed transformations that fail loudly at the boundary. It stops helping the moment it turns context into anonymous text. Next in the [series](https://substack.com/@soypetetech): if "mounted context" is a namespace a task can see, what actually stops a task from reaching outside it? That's where logical namespaces end and real isolation begins.
