---
title: A Diagram Is Not a Contract
subtitle: Small components only compose when their contracts say what success, failure, and the data between them mean.
module: ch12.01-small-composable-systems
mood: confused
scheduled: 2027-02-26
---

A team replaces keyword search with vector search, which matches text through numeric representations called embeddings instead of exact words. The retriever—the component that searches for relevant documents—still implements the same interface, and the architecture diagram does not change. Then the support assistant starts telling customers their laptops have no warranty.

The warranty policy never went anywhere. The new retriever misses its deadline and returns an empty list instead of an error. The old one returned an error, and the pipeline answered, “I can't check that right now.” An empty list means something else downstream: “I searched and found nothing.”

This is an invented failure. But the distinction is ordinary: a failed search is not evidence of absence. The diagram has no opinion about that. Your contract needs one.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post asked which data a request actually needs; this one asks where the boundaries that enforce that answer should sit. I want small components because I want boundaries I can enforce, especially when something behind them changes.

## Small pieces still need agreements

The UNIX lesson is focused programs that work together; Ritchie and Thompson's [1974 system paper](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/cacm.html) documented the simplicity and interfaces behind that style. I take it as a design heuristic, not a requirement to turn every AI component into a separate process or pass everything as text.

Splitting retrieval, policy, model calls, and actions into components can make failures easier to locate. It also introduces handoffs, partial failures, and version skew: components running incompatible versions of a shared format. Complexity moves into the agreements between them.

A **contract** is a written, tested agreement about what crosses a boundary. A method signature tells me what shape comes back. It does not tell me whether “nothing” means no matches or a search that never finished.

Here is the contract I would want beside a retriever interface. **Provenance** means the record of where a result came from, including its source, index, and version. Freshness tells me whether that result is current enough for the task.

| Boundary question | Agreement to write down and test |
|---|---|
| What can cross? | Define result types, identifiers, and schema version—the version of the exchanged data format. |
| What do scores mean? | Specify score meaning and ordering, including whether consumers may compare scores across implementations. |
| What is in scope? | Bind allowed sources and exact resources to the authenticated actor, purpose, and policy. |
| What counts as success? | Specify the deadline, empty-result meaning, errors, and whether an incomplete search is acceptable. |
| Can I trust the source? | Carry provenance and freshness evidence; define how stale a result may be. |
| Can I trace a failure? | Make contract violations and component failures observable alongside the relevant versions and sources. |

Those are production requirements, not a claim that the little example below implements all of them. Source ownership and authority belong in this agreement too. A retriever cannot quietly redefine what the consumer is allowed to see.

## Put the checks at the handoffs

The **retrieval adapter** wraps a search backend and returns typed candidates with provenance. **Validation and policy** check those candidates against the request's trusted identity and allowed resources. A **context envelope** packages the accepted context with its sources and scope. The **model gateway** calls the model, enforces budgets, and records its version. The **tool executor** validates and commits proposed actions, such as a database write.

**Failing closed** means stopping a request that cannot safely proceed and recording why. For this warranty lookup, I choose that behavior when retrieval cannot finish: the answer must distinguish “couldn't check” from “checked and found nothing.”

![Authorized sources pass through a retrieval adapter, validation and policy, a context envelope, a model gateway, and a tool executor; retrieval, validation, and execution failures have explicit exits.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.01-small-composable-systems/diagram-1.png)

*Notice the separate failure exits: a retrieval deadline miss stops this request instead of becoming an empty success.*

“Authorized sources” describes the intended input boundary, not a reason to trust every result. The adapter must honor the request's scope; validation and policy must reject out-of-scope input before it reaches the model. An HR document slipping into a warranty lookup is an authorization failure, not irrelevant search noise.

Incomplete retrieval also needs an agreement. If part of a search fails, this contract rejects the incomplete result. A system that permits partial results needs to make incompleteness explicit across the boundary and define how the consumer handles it. Silently returning ordinary success is the bug. The diagram shows the stricter choice used here.

I would split a component out when it has a coherent responsibility, an independently testable contract, different scaling or security needs, or a failure to contain. Different search algorithms alone do not justify separate services. “Do one thing” means one coherent reason to change. It does not mean one function per service.

## Show me the replacement test

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.01-small-composable-systems) runs the same contract checks against a keyword retriever, a careless vector adapter, and a corrected vector adapter. All satisfy the same interface. The careless adapter fails because it returns scores outside the agreed range, includes an HR source outside the request's scope, and turns a deadline miss into empty success.

Here is the corrected adapter's core. `req` carries the query, allowed sources, and a time budget; `scores` holds the index's results. `ErrDeadline` means the search did not finish. The vector helpers calculate similarity from word counts in this teaching example.

```go
scores, complete := v.ix.search(req.Query, req.Budget)
if !complete { // An unfinished search cannot establish absence.
	return nil, ErrDeadline
}
q := vec(req.Query)
var out []Candidate
for _, d := range corpus {
	s, ok := scores[d.ID]
	if !ok || !req.AllowedSources[d.Source] {
		continue
	}
	dv := vec(d.Text)
	cos := s / (math.Sqrt(dot(q, q)) * math.Sqrt(dot(dv, dv)))
	out = append(out, Candidate{d.ID, d.Source, cos, "vector:emb-v1"})
}
```

The remaining code sorts the candidates and returns them. The shared checks verify score range, ordering, provenance, scope, and an explicit deadline error. The corrected adapter passes those checks; the backend is still the same index.

That last distinction matters. Converting scores into the expected range satisfies a range check. It does not establish that scores from different retrievers mean the same thing, or that a threshold tuned for the old retriever remains valid. I would require evidence for that consumer assumption before accepting the replacement.

The example's embeddings are word counts, and its latency is a simulated budget comparison. It does not exercise caller cancellation or a real backend deadline. A production contract must account for those interruption paths too; this program does not prove them.

## Passing the contract is the start

The suite can pass while retrieval gets less useful. Its checks do not establish relevance or downstream task reliability. I want recorded fixtures—saved requests and expected behavior—and comparison of the answers produced downstream, including whether an interrupted lookup becomes an honest inability to answer.

Then I would run the replacement in **shadow mode**: it receives real traffic alongside the old component, but its answers are not used. Compare retrieval outputs and downstream task results, inject timeouts and malformed responses, and verify that rollback restores the previous implementation.

Provenance has a job here. I want the boundary's failure record to identify the source and versions involved so I can connect a violation to the component or data that changed. Freshness belongs in validation too: a result with valid fields still needs to meet the task's freshness requirement. These are extensions beyond the example's simple provenance check.

The model cannot guarantee these checks for us. The surrounding pipeline owns authorization, validation, state, actions, and recovery. Asking the model to notice missing context does not repair a boundary that reported failure as success.

## Guidelines

1. **Split at an enforceable boundary.** Name the responsibility, contract, scaling or security need, or failure the split contains.
2. **Write meanings beside types.** Specify score semantics, ordering, scope, versions, deadlines, and empty-result meaning.
3. **Test incomplete searches explicitly.** Make deadline errors visible and define whether partial results may proceed.
4. **Validate scope and freshness before model input.** Require provenance that lets you check the source and trace failures to versions.
5. **Run the same contract checks against every replacement.** Then compare downstream task results; passing structural checks is not evidence of equivalent usefulness.
6. **Exercise failure before cutover.** Shadow the replacement, inject timeouts and malformed responses, and verify rollback.

I want the small boxes. I also want the agreement that says what each box may return when its day goes badly. That is what makes replacement testable. Next in the [series](https://substack.com/@soypetetech): typed envelopes that carry source, authority, freshness, and errors across those boundaries without dropping their meaning.
