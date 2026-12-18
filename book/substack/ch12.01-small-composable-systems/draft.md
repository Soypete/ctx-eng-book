---
title: A Diagram Is Not a Contract
module: ch12.01-small-composable-systems
scheduled: 2027-02-26
mood: confused
---

A team swaps its keyword search for a vector search, the kind that matches on meaning by comparing numeric embeddings of the text instead of exact words. The new retriever implements the same `Retrieve(query)` interface, the tests compile, and the architecture diagram does not change at all. Two weeks later, the support assistant starts telling customers that their laptop has no warranty.

The warranty policy never went anywhere. The new retriever is slower, and when it misses its deadline it returns an empty list instead of an error. The old one returned an error, and the pipeline answered "I can't check that right now." An empty list means something else downstream: "I searched and found nothing." The model did exactly what it was told and reported the absence with confidence.

This is an invented failure, but every piece of it is ordinary. And it is the reason I want to talk about the oldest design advice in our field before we build any more AI boxes.

This post is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post was about necessary access: of everything a system was allowed to read, how much did the task need? That argument depended on boundaries, like a policy check that runs before anything reaches the prompt. This one asks where those boundaries should go, and what it takes for a boundary to hold when you replace what sits behind it.

## The UNIX lesson, minus the folklore

You know the maxims: write programs that do one thing well, and write programs that work together. They were articulated in McIlroy, Pinson, and Tague's 1978 foreword to the UNIX issue of the *Bell System Technical Journal*. Ritchie and Thompson's [1974 paper on the UNIX system](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/cacm.html) documented the simplicity and interfaces that made that style possible.

I find the lesson useful for AI systems because it gives us vocabulary for boundaries: small components that fetch or transform data through interfaces you can inspect and test. I do not read it as proof that every AI component should be its own process, or that everything should pass around plain text. It is a design heuristic, not a deployment diagram.

## Composition moves complexity into contracts

A production AI system collects a lot of jobs: retrieval, policy, conversation state, tools, the call to the model, evaluation, and recovery when something fails. Splitting those jobs into components can make failures much easier to locate. It can also add network hops, partial failures, version skew (components quietly running incompatible versions of a shared format), and more things for someone to own on call.

Splitting does not remove complexity. It moves it to the seams. A seam is only an improvement if it has a **contract**: a written, tested agreement about what crosses it. Types are the start, not the end. A useful contract for a retriever also says what the scores mean, what order results come in, which sources are in scope, what the deadline is, what an empty result means, what errors look like, and where each result came from (its **provenance**: which index, which version, which source).

The swap in the opening matched the method signature and broke the contract in at least three places. Score scales changed, scope filtering moved, and "empty" changed meaning. Nothing in the type system noticed.

Here is the pipeline I have in mind, one box per job. The **retrieval adapter** wraps a search backend and returns typed candidates with provenance. The **context envelope** is the packaged set of context, with its sources and scope attached, that the next stage hands to the model. The **model gateway** is the code that calls the model: it enforces token and cost budgets and records which model version answered. The **tool executor** checks and commits any action the model proposes, such as a refund or a database write. **Failing closed** means a stage that cannot do its job stops the request and records why, instead of passing partial input along.

![A pipeline from authorized sources through a retrieval adapter, validation and policy, a context envelope, a model gateway, and a tool executor, with failure edges from the adapter, the policy check, and the executor all routed to a single fail-closed box.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.01-small-composable-systems/diagram-1.png)

*Notice that three different stages have their own explicit exit to "fail closed and record." The retriever's deadline miss is one of them, and it is not allowed to masquerade as an empty success.*

## Split where you can enforce something

So where should the seams go? A component earns its own boundary when it has a coherent responsibility, a contract you can test independently, different scaling or security needs, or a failure that should be contained. Good candidates:

- retrieval adapters that return typed candidates and provenance;
- policy enforcement that receives a trusted identity and exact resources;
- model gateways that enforce budgets and record versions;
- tool executors that validate and commit side effects;
- durable workflow state that survives retries and restarts.

Bad candidates are the ones split for symmetry. I would not put vector, keyword, and graph retrieval into three services just because the algorithms differ, if one team and one transaction boundary can run them more reliably together. "Do one thing" means one coherent reason to change. It does not mean one function per service.

## Make "swappable" a test

Swappability is the promise everyone draws on the whiteboard and almost nobody checks. Two retrievers can share a method signature and still differ in score scale, provenance, authorization guarantees, latency, and what an empty result means. So I want replacement to be a claim with a test behind it.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.01-small-composable-systems) runs one contract test against three retrievers that all satisfy the same Go interface: a keyword retriever (`lexical`), a vector retriever wrapped the quick "it compiles, ship it" way (`vector-drop-in`), and the same vector index behind an adapter that honors the contract (`vector-contract`). A missed deadline is supposed to come back as the error `ErrDeadline`. The documents are invented. The output:

```text
lexical          replaceable
vector-drop-in   4 violations
  - warranty-2026: score 3.00 outside [0,1]
  - ticket-8812: score 3.00 outside [0,1]
  - payroll-q3: source "hr" outside request scope
  - deadline miss returned 0 candidates and err=<nil>, want ErrDeadline
vector-contract  replaceable
```

The drop-in returns raw scores that blow past any threshold tuned for the old retriever. It assumes the caller filters scope, so an HR document rides along with the warranty answer. And it turns a timeout into "found nothing." The check that catches the opening failure is short:

```go
// A deadline miss must be an error. An empty list means
// "searched everything in scope and found nothing", and the next
// stage will tell the user exactly that.
slow := req
slow.Budget = time.Millisecond
late, err := r.Retrieve(slow)
if !errors.Is(err, ErrDeadline) {
	v = append(v, fmt.Sprintf("deadline miss returned %d candidates and err=%v, want ErrDeadline", len(late), err))
}
```

The fix was not a new interface. It was an adapter around the same index that normalizes scores, filters to the request's sources, and reports an incomplete search as an error.

The example is deliberately small. Its "embeddings" are word counts and its latency is a simulated budget, so it proves the contract test catches these violations, not that your vector search behaves like mine. In production I would add recorded fixtures from real traffic, run the replacement in shadow mode (it sees real traffic beside the old one, but its answers are never used), compare downstream task results and not just retrieval output, inject timeouts and malformed responses, and confirm that rollback works before cutover. A clean diagram does not prove loose coupling. A passing replacement test gets closer.

## The model is a stage, not the filter

It is tempting to treat the model as the component that will sort it out: hand it whatever came back and trust it to ignore the junk. That puts a probabilistic transformation in charge of jobs it cannot guarantee. The model in the opening did not misbehave. It summarized the context it got. The surrounding pipeline owns source selection, authorization, validation, state, side effects, and recovery.

That also tells you what to measure. Track contract violations per component, end-to-end latency, retry amplification (one failure turning into many retries downstream), version skew (components quietly running incompatible versions of a shared format), and downstream task reliability. Composition improves reliability when it creates enforceable boundaries and contained failures, not when a monolith becomes many boxes.

## Guidelines

1. **Split a component out only when it has its own testable contract, scaling or security needs, or failure to contain.** Do not split for symmetry.
2. **Write the contract past the type signature.** Specify score scale, ordering, scope, deadline, empty-result meaning, errors, and provenance.
3. **Make a deadline miss an error, never an empty success.** Test that a retriever over budget returns an error the next stage can see.
4. **Run one contract test suite against every implementation of an interface.** Block a replacement that fails any check, even if it compiles.
5. **Shadow a replacement before cutover.** Compare downstream task results, inject timeouts and malformed responses, and verify rollback.
6. **Give every stage an explicit fail-closed path that records why.** Do not rely on the model to notice that upstream context is missing.

UNIX got the shape right: small pieces, explicit seams. The part that makes it work for AI systems is the contract at each seam, tested every time something behind it changes. Next in the [series](https://substack.com/@soypetetech), I'll look at what actually crosses those seams: typed envelopes that carry source, authority, freshness, and errors, and why turning everything into a pipe of plain text quietly throws that information away.
