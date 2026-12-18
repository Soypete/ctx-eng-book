---
title: A Green Span Is Not a Receipt
subtitle: Record which inputs reached the model and which tool operations produced confirmed effects.
module: ch16.02-prompt-retrieval-tool-lineage
mood: confused
scheduled: 2027-04-16
---

The assistant told the customer their refund was on its way. The application recorded a successful call to `issue_refund`. Finance has no record of the refund.

That's an invented incident. A **tool** is an application operation the model can ask to run. In this scenario, the handler returned after handing off the request, before the payment provider confirmed it. The green status described that handoff. It answered a different question than the customer was asking.

Last time in this series I wrote about tracing the pipeline that builds a model's input. A **trace** records one request's path through a system; a **span** is a timed step inside it. My argument is that a trace needs **lineage**: the record of which versioned inputs became which outputs and which operations produced confirmed effects. A successful step alone doesn't supply that evidence.

I'm talking about lineage for an individual request: what reached this model call, under which decisions, and what followed. Recording a prompt template and retrieved documents is part of that job. Rejected candidates and unresolved effects belong in the record too.

## The same gap exists on the input side

Suppose the customer asks about the refund window and the assistant quotes an old policy. Retrieval—the search for material to give the model—completed successfully. The current policy still didn't reach the model.

That absence can mean different things:

- **Not found:** retrieval never returned the document. Investigate the query, source, and index versions.
- **Found but unauthorized:** retrieval returned it, but this caller wasn't allowed to see it. Inspect the authorization decision; exclusion may be correct.
- **Stale:** the returned version failed the freshness rule. Inspect its version and the timestamp used by that rule.
- **Ranked below cutoff:** the document was allowed and fresh, but its score was too low. Inspect ranking and the cutoff.
- **Removed by budget:** it passed those checks but didn't fit the **context budget**, the maximum tokens allocated to the model's input. Inspect what consumed that space.

These are different investigations. Retuning ranking won't explain a document removed by budget. Very productive way to spend an afternoon, though.

Keep **candidate generation**, what retrieval returned, separate from **admission**, what actually entered the model's input. Capture candidates at retrieval and carry their records through the filtering and prompt-building decisions. Record an outcome for every returned candidate, including exclusions. “Not found” is what you can conclude when a document you're investigating is absent from that captured candidate set; it isn't a rejection event for a document the system never saw.

For freshness, record the timestamp the rule actually evaluated alongside the canonical record version. Make its meaning explicit: a source update time and an index build time answer different questions. A bare `stale` label without the clock and policy behind it leaves the investigator guessing again.

## Record what the model was actually sent

Versioning a prompt template is useful. It doesn't identify the rendered input. The same template can produce different context under a different identity, purpose, policy, retrieval result, or **compaction** step—shrinking older context so it fits.

I want an ordered **manifest** for each model call: a list of the admitted items, their roles, and the evidence for their inclusion. Here is the record shape I'd start from, using the fields described in the [book module](https://github.com/Soypete/ctx-eng-book/blob/main/book/chapters/ch16-observability-for-context-systems/modules/ch16.02-prompt-retrieval-tool-lineage.md):

| Record | Fields to preserve |
| --- | --- |
| Model call | Template identifier and version, rendering code version, model and tokenizer versions, parameters, instruction layers, demonstration identifiers, manifest identifier, rendered-request digest |
| Manifest item, in input order | Role, source reference and authority, record and representation versions, policy or scope decision, transformations |
| Retrieval route | Query reference and transformation version; source, index, embedding, schema, and policy versions; identity, purpose, authorization references; candidates, scores, freshness timestamps, exclusions |
| Transformation | Input and output references, type and version, uncertainty or loss indicators, applicable policy or purpose |

A transformation might be filtering, translation, or summarization. Recording its input and output connects the source to what the model actually received. When a tool result becomes input to a later model call, preserve that connection through the result reference too.

Use version-pinned references, not just identifiers for mutable records. Exact replay requires protected snapshots or immutable references, kept under the source data's retention rules. If those inputs are no longer retained, don't describe a reconstruction from current data as an exact replay.

Don't copy sensitive content into an unrestricted trace. Keep payloads under their existing access and retention controls, and protect lineage references as metadata. A **digest**, a hash of the rendered request, can verify that captured payloads match. It cannot reconstruct them, prove they mean the same thing, or make a short, guessable sensitive value safe.

## Follow the operation to the receipt

Back to the refund. A **proposal** is the model asking for an operation. The application validates the arguments against the tool's **schema**, its declared argument types and rules, then checks authorization and dispatches the request. A **provider receipt** is evidence that the provider accepted or completed that operation. Record which of those it confirms; acceptance and completion aren't interchangeable.

An **idempotency key** identifies one intended operation across retries so those attempts can resolve to the same effect. Keep it stable when the worker process handling the request changes.

![A model proposal passes validation and authorization before dispatch; denial ends without an effect, while a timeout requires reconciliation by key and a provider receipt leads to a state transition.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.02-prompt-retrieval-tool-lineage/diagram-1.png)

*Notice that dispatch and a provider receipt are separate boundaries, with an ambiguous path between them.*

For a third-party tool, ask what its response actually confirms. A returned result counts as a receipt only to the extent that it establishes provider acceptance or completion. A generic successful return doesn't fill that gap.

Preserve the tool and schema versions, a protected argument reference or digest, authorization result, idempotency key, attempt number, timeout and retry classification, provider receipt, redacted result reference, and resulting workflow version. Classify the effect as proposed, denied, dispatched, ambiguous, failed, succeeded, or compensated—an effect subsequently counteracted.

**Ambiguous** means the request was sent but its outcome is unknown. Reconciliation must connect later provider evidence to that same operation before changing the classification. Until then, report the outcome as unconfirmed. If the available provider evidence cannot resolve it, keep the uncertainty visible; a timeout doesn't establish failure or success.

During a **rolling deployment**, new worker processes replace old ones gradually. One worker may time out and another receive the receipt on retry. Lineage must join those attempts by operation, rather than leaving an unrelated timeout and success in separate process histories.

## Make the record testable

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.02-prompt-retrieval-tool-lineage) uses invented data and no real services. `Admit` records admission decisions; `Explain` distinguishes a missing candidate from an excluded one. `Classify` reads attempts for one key and reports the effect. This excerpt groups attempts across workers before classification:

```go
// ByKey groups attempts from every worker by idempotency key, so lineage
// follows the operation rather than the process that first saw the prompt.
func ByKey(attempts []Attempt) map[string][]Attempt {
	out := map[string][]Attempt{}
	for _, a := range attempts {
		out[a.IdempotencyKey] = append(out[a.IdempotencyKey], a)
	}
	for k := range out {
		sort.SliceStable(out[k], func(i, j int) bool { return out[k][i].Number < out[k][j].Number })
	}
	return out
}
```

The tests check distinct exclusion reasons, proposals without effects, and a receipt arriving on another worker. This is a teaching example, not durable storage or provider reconciliation. Its classifier gives a receipt precedence over authorization: that records an effect, not permission. Preserve and investigate the authorization result separately.

Use those records for **counterfactual evaluation**: trying a changed ranker, prompt, or validator against captured inputs. Reranking captured candidates evaluates that candidate set; it cannot show what an earlier search failed to retrieve. Isolate replays from live effects and label their outputs as evaluation data.

Then run an incident drill: choose a bad outcome and check whether an authorized investigator can reconstruct the relevant versions and decisions within your required time. That tests the point of keeping the records.

## Guidelines

1. **Capture retrieval candidates and their admission outcomes separately.** Verify that absence, authorization, freshness, ranking, and budget exclusions remain distinguishable.
2. **Record the freshness timestamp's meaning and the policy that evaluated it.** Preserve the corresponding record version.
3. **Store an ordered manifest for every model call.** Pin source versions, record transformations, and apply source access and retention rules to replay inputs.
4. **Require provider evidence for a confirmed effect.** Preserve authorization separately and leave unresolved outcomes ambiguous.
5. **Join retries by operation and idempotency key across workers.** Test a timeout followed by a receipt on another worker.
6. **Disable live effects during replay and test reconstruction in an incident drill.** Label replay outputs as evaluation data and check the investigation against your required time.

I want to follow a bad answer back to the inputs and decisions that produced it, and a promised refund forward to evidence of its effect. A green span helps locate that investigation; lineage makes it possible to finish. Next in the [context engineering series](https://substack.com/@soypetetech): aggregate state, cost, and tail latency—the slow end of request times—across runs.
