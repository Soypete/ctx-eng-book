---
title: Make Your Knowledge Graph Earn Its Keep
subtitle: A graph has to improve a measured outcome and survive the work of keeping its relationships trustworthy.
module: ch08.04-knowledge-graph-tradeoffs
mood: professor
scheduled: 2027-01-04
---

A stale knowledge graph can return a tidy dependency path after the source relationship has been deleted. The answer still looks structured and plausible. That's what worries me: an error makes people check; a clean path makes people act.

I want a graph proposal to account for that failure before I care about its diagram. My rule is simple: a knowledge graph earns its cost only when relationship queries improve a measured reliability outcome enough to justify the new system your team has to operate.

Otherwise, you have another copy of your data with a nicer diagram.

Last time I argued that a precise edge can still connect the wrong entities, so identity matches and traversals need evidence and scope. This time the question comes earlier: should you build the graph at all?

## Start with the question you need answered

A **knowledge graph** represents entities as nodes and relationships as edges. Following those edges is **traversal**: this service depends on that service, which depends on another. The appeal is being able to retrieve the connections that explain an answer.

But your existing systems already encode meaning in relational schemas, API contracts, validation, and policy code. The architectural question is whether those meanings need to be shared and followed across changing paths or ownership boundaries.

Before choosing a store, write **competency questions**: specific questions the system must answer, paired with known answers for evaluation. Start with a question such as “Which services are transitively affected by this deployment?” Here, transitively means following dependencies through intermediate services, rather than stopping at direct dependents.

Then implement the simplest interface backed by the authoritative sources that answers it. That might be SQL or an existing tool. This baseline teaches you the vocabulary, ownership, access patterns, and failure modes. It is useful work even if you never build the graph.

Make the comparison fair. Recursive SQL, which repeatedly follows relationships, may handle a modest dependency graph. A table can hold relationship attributes. If document relevance dominates the task, compare against strong document retrieval: embeddings for similarity search, keyword search, and a reranker that reorders the candidates. A weak competitor makes an expensive architecture look clever.

A graph deserves evaluation when traversal depth varies, new path patterns make fixed joins brittle, or answers need the path that explains them. Relationships may also carry evidence, authority, or validity intervals—the periods when they hold. None of those signals alone requires a graph. If known identifiers and understandable joins answer your questions, keeping them is a successful outcome.

## Treat every copied relationship as work

Unless the graph owns the authoritative data, it is **derived state**: a copy built from the systems that do. A **graph projection** is that derived graph view, built for the relationships you need to query.

Every copied node and edge needs synchronization, deletion propagation, provenance—where the fact came from—versioning, and recovery. Those responsibilities belong in the adoption decision, before the graph becomes something everyone depends on.

Here's the reversible loop I would use:

![Competency questions lead to a source-backed baseline, measurement, a small graph projection, and comparison; either decision can return to the existing interface.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.04-knowledge-graph-tradeoffs/diagram-1.png)

*Notice that adoption comes after comparison and rebuild checks, with an exit back to the existing interface.*

Pick one domain question with a known answer set. Keep the sources authoritative, preserve their identifiers and versions, and build only the projection needed to answer it. Compare both interfaces on the same fixed evaluation cases.

For the dependency question, I would begin with correctness and freshness, then account for the remaining failure modes:

- **Correctness:** precision asks how much of what you returned is correct; recall asks how much of the expected answer you found. Evaluate paths against the known answers, and record identity errors where relationships connect the wrong entities.
- **Freshness:** measure how far the projection lags its sources. Apply source corrections and deletions, rebuild, and replay the questions against the corrected answers.
- **Access:** measure unauthorized expansion, meaning traversal reaching records the caller may not access. Include authorization for nodes, edges, paths, and the source records retrieved behind them.
- **Operating value:** measure latency, operator effort, and whether the downstream task succeeds. Better retrieval is useful only if it improves the outcome you care about.

Choose the required improvement before seeing the results. Recall alone cannot settle the decision: returning all the right dependencies alongside unsupported ones recreates the failure we started with.

## Make the stale answer visible in code

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.04-knowledge-graph-tradeoffs) is a small demonstration using invented service dependencies. It compares a fixed-depth join over a live source with a graph projection that can follow dependencies to any depth, then deletes a source relationship and rebuilds.

Its join is deliberately limited to two hops. That makes the depth limitation visible; it does **not** demonstrate that a graph beats recursive SQL. A real adoption decision still needs the strongest relevant baseline.

The useful implementation detail is the rebuild. In this excerpt, `Source` holds the authoritative dependency edges and their version. `Projection` holds a copied version and a reverse adjacency list: for each service, the services that depend on it. Rebuilding replaces that list from the source:

```go
// Build (or rebuild) the projection from the source of truth.
func Build(src *Source) *Projection {
	p := &Projection{version: src.Version, rev: map[string][]string{}}
	for _, e := range src.Edges {
		p.rev[e.To] = append(p.rev[e.To], e.From)
	}
	return p
}
```

The answer interface returns the version it read alongside the service list. That lets the evaluator detect answers from an older source version. This is a full in-memory rebuild from one source, not evidence for a production synchronization cadence or a freshness guarantee across multiple sources.

After the deletion, the stale projection still finds the expected services but also returns services whose paths are no longer supported. Recall stays perfect while precision falls. Rebuilding restores the expected answers. That's the failure worth reproducing before adoption.

The program's `Decide` function is also limited: it checks recall improvement and compares rebuilt precision with pilot precision, without checking pilot precision against the baseline. I would not treat its adoption message as a production approval. Use the example to exercise stale answers and recovery; evaluate correctness, access, and operating cost in the actual pilot.

## Put ownership on the bill

A rebuild function does not assign anyone responsibility for keeping the projection trustworthy. I would make that responsibility concrete in the cost comparison:

- **Domain ownership:** who maintains terms, source ownership, identity matching, and correction workflows?
- **Lifecycle ownership:** who handles synchronization, deletion propagation, schema and query changes, backups, and rebuilds?
- **Governance ownership:** who maintains authorization, provenance, validity periods, and the evaluation cases that reveal broken answers?

When relationships cross domains, the contract needs identifier mappings, relationship meaning, permitted direction, freshness, and failure behavior. Shared vocabulary does not remove those obligations. If nobody can own them, the graph has not earned its place.

Compare this work with the failure cost of the existing interface. Repeatedly missing dependencies at varying depths may justify a graph. Poor document ranking or stale policy lookup may call for fixing the system you already have.

## Guidelines

1. **Write a competency question and its known answers before selecting a store.** Make the required outcome testable.
2. **Compare against the strongest relevant source-backed baseline.** Include recursive SQL when it can answer the relationship question.
3. **Set the required improvement before running the comparison.** Inspect precision alongside recall; unsupported paths count against the result.
4. **Preserve source identifiers and versions in the projection.** Check freshness against the authoritative sources.
5. **Inject corrections and deletions, rebuild, and replay the questions.** Verify the corrected answers before adopting.
6. **Assign lifecycle and authorization ownership before counting the pilot as a win.** Include that work in the cost comparison.

I want the smallest system that makes the important decision more reliable and that the team can keep governed. A graph can be that system, but it has to earn the job through the comparison and keep earning it after the source changes. Next in my [context engineering series](https://substack.com/@soypetetech), about getting the right information in front of a model at the right time: whether a chosen graph is populated enough to answer the questions you built it for.
