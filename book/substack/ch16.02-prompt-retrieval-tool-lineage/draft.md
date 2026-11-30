---
title: A Green Span Is Not a Receipt
module: ch16.02-prompt-retrieval-tool-lineage
scheduled: 2027-04-16
mood: confused
---

The assistant told the customer their refund was on its way. The trace agreed: an `issue_refund` step, status OK, a couple hundred milliseconds. Finance has no record of the refund.

That's an invented incident, but every piece of it is ordinary. A **tool** is an application operation the model can ask to run, like issuing a refund. The OK status meant the model asked for that tool and the call into the application returned. It did not mean the payment provider accepted anything. The trace was accurate about what happened. It just answered a different question than the one the customer was asking.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I wrote about tracing: following one request through every step of a language system so you can see which boundary it crossed and where it failed. A **trace** is that record of one run, and each timed step inside it is a **span**. This post is about what a trace can't tell you on its own.

My argument: a trace says that operations occurred. **Lineage** says which versioned inputs became which outputs, and which effects actually happened. You need both.

## The same gap exists on the input side

Now the customer asks about the refund window, and the assistant quotes last year's policy. The retrieval span is green and fast and returned eight results. That tells you almost nothing.

The current policy could be missing from the model's input for at least five different reasons:

- **not found**: retrieval never returned it;
- **found but unauthorized**: it came back, but this caller isn't allowed to see it;
- **stale**: it came back, but the copy was older than your freshness limit;
- **ranked below the cutoff**: it was allowed and fresh, but scored too low; or
- **removed by budget**: it ranked in, but the **context budget** (the maximum tokens you're willing to send the model) ran out first.

Each one has a different fix. The first is an indexing problem. The second is a permissions question, and possibly the system working correctly. The third is a sync job. The fourth is your ranker. The fifth is your prompt layout. A retrieval span that says "8 results, 40 ms" can't distinguish any of them, so you end up fixing whichever one you guessed first.

The cure is to keep **candidate generation** (what retrieval returned) separate from **admission** (what actually went into the model's input), and to record an outcome for every candidate, not only the winners.

## Record what the model was actually sent

Prompt templates get versioned. Prompts don't. And the same template renders different input under a different user, purpose, time, retrieval result, or **compaction** step (shrinking older context so it fits).

So for each model call I want a small record: the template and its version, the rendering code version, the model and parameters, and an ordered **manifest** of what was admitted. The manifest is just the list of items in the model's input, in order, each with its role, source, version, and the policy decision that let it in. Add any transformation that changed meaning on the way: a summary, a translation, a compaction step.

Two cautions.

First, don't copy the content into the trace. Prompts, retrieved documents, and tool arguments may carry secrets or regulated data. Store references to the source records, and keep the payloads in the systems whose access and retention rules already apply to them. A lineage store that duplicates production data is a second database with worse access controls.

Second, a **digest** (a hash of the rendered request) can prove two captured payloads match. It can't reconstruct the content, it can't show two prompts mean the same thing, and a hash of a short, guessable value like an account number is not a secret. Treat lineage references as protected metadata.

## The receipt is the effect boundary

Back to the refund. A tool call has a lifecycle, and the model only owns the first step.

![A tool call's lineage runs from the model's proposal through validation, authorization, and dispatch to a provider receipt; a denial ends with no effect and a timeout loops back through reconciliation by key.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.02-prompt-retrieval-tool-lineage/diagram-1.png)

*Notice that only the provider receipt leads to a state change; the proposal at the left is intent, not evidence.*

A model **proposal** is the model asking for an operation. Your application validates the arguments against the tool's schema (its declared argument types and rules), checks whether this caller may do this exact thing, and then dispatches it. The **receipt** is the provider's confirmation that it accepted or completed the operation. Until you have it, you have intent.

So classify every operation as one of: proposed, denied, dispatched, ambiguous, failed, or succeeded. (Add compensated if you can undo effects.) "Ambiguous" is the honest name for a timeout: you sent the request and don't know whether it landed.

This is where an **idempotency key** earns its keep. It's an identifier attached to one intended operation, so a retry resolves to the same effect instead of creating a second one. It also gives lineage something stable to follow. During a rolling deployment, where new workers replace old ones a few at a time, the worker that sent attempt one may be gone by the time attempt two goes out. If your lineage is keyed by process, you'll see one ambiguous call and one unrelated success. Keyed by operation, you see one refund that succeeded on the second try.

## Make the distinction testable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.02-prompt-retrieval-tool-lineage) has two small pieces. `Admit` runs invented retrieval candidates through authorization, freshness, ranking, and a token budget, and records one of the five outcomes for each. `Classify` reads every attempt that shares an idempotency key and reports the effect. There are no real services and no model.

This is the core of `Classify`, with `a` as one attempt:

```go
case a.Receipt != "":
	return Succeeded // only the provider's confirmation counts
case !a.Authorized:
	if effect == Proposed {
		effect = Denied
	}
case a.Sent && a.TimedOut:
	effect = Ambiguous // sent, outcome unknown: reconcile, don't assume
```

The tests check that a proposal alone is never classified as an effect, that each missing document gets a distinct reason, and that a retry on a second worker resolves what the first worker could only call ambiguous. Running the program shows the refund question answered both ways: the new policy document was removed by budget, and one refund succeeded on retry while another is still ambiguous.

## Lineage pays off in replay and drills

Once you have candidates, manifests, and proposals on record, you can run a **counterfactual replay**: score the captured candidates with a new ranker, render a new prompt against the same manifest, or run a new validator over last month's proposals. Keep those replays isolated from live tools and label their outputs as evaluation data, or your diagnostic run becomes the next incident.

Lineage isn't useful because every object has an ID. It's useful when an engineer can pick a bad outcome and reconstruct which source, which version, which policy decision, and which effect produced it. So test that directly: run an incident drill, pick a real bad outcome, and time how long an authorized investigator takes to rebuild the chain.

## Guidelines

1. **Record an outcome for every retrieval candidate.** Not found, unauthorized, stale, below cutoff, and removed by budget must be distinguishable in your records.
2. **Store an ordered manifest for every model call.** Include template, model, and policy versions; reference the content rather than copying it.
3. **Never mark a tool call successful without a provider receipt.** Test that a bare proposal is classified as proposed.
4. **Classify timeouts as ambiguous and reconcile by idempotency key.** Don't let a retry mint a new key.
5. **Key tool lineage by operation, not process.** Verify a retry on a different worker joins the same record.
6. **Run replays against captured inputs with live effects disabled.** Give the replay environment no credentials for real tools.
7. **Schedule an incident drill.** Time how long it takes to rebuild the chain from source to effect for one real bad outcome.

A trace tells you where to look. Lineage tells you what was there. Next in the [series](https://substack.com/@soypetetech), I'll zoom out from single runs to the aggregate signals—state, cost, and tail latency—that tell you something is going wrong across thousands of them.
