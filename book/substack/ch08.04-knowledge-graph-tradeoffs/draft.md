---
title: Make Your Knowledge Graph Earn Its Keep
module: ch08.04-knowledge-graph-tradeoffs
scheduled: 2027-01-04
mood: professor
---

The demo goes great. You ask the assistant which services are affected if the ledger service changes, and the new knowledge graph returns a tidy chain of dependencies, every hop labeled. Two weeks later, one of those hops was removed in the system that owns the data. Nobody rebuilt the graph. The agent still returns the tidy chain.

That scenario is invented, but the shape is not. A stale graph can be more persuasive than an unavailable one, because it answers with structured, plausible paths. An error message makes people check. A clean path makes people act.

This post is part of my [context engineering series](https://substack.com/@soypetetech), about getting the right information in front of a model at the right time. Last time I argued that a precise edge can still connect the wrong entities, so identity matches and traversals need evidence and scope. This time the question is earlier and blunter: should you build the graph at all?

My answer: a knowledge graph earns its cost only when relationship queries improve a measured reliability outcome more than the simpler interfaces you already have. Otherwise it is a second copy of your data with a nicer diagram.

## A graph is an architectural commitment

A **knowledge graph** stores entities as nodes and relationships as edges, so a query can follow connections: this service depends on that one, which depends on a third. Following those edges is **traversal**. The appeal for AI systems is real. An agent (a model that calls tools in a loop to finish a task) can retrieve a path instead of a pile of documents, and the path can explain why an answer holds.

But "graph or no semantics" is a false choice. Your relational schema already encodes meaning. So do your API contracts, tool validation, taxonomies, and policy code. The question is whether those meanings now need to be shared and traversed across changing paths or team boundaries, and whether a graph does that better than what you run today.

And unless the graph is your system of record, it is **derived state**: a copy built from the databases that actually own the data. Every copied node and edge needs synchronization, deletion propagation, provenance (where the fact came from), versioning, and a way to rebuild. That's the bill the demo leaves out.

## Start with the questions, not the store

Before you pick a graph model or a database, write down the **competency questions**: the specific questions the system must answer, with known answers you can test against. For example:

- Which services are transitively affected by this deployment?
- Through which delegated relationships may this principal access a resource?
- What evidence and time interval support this relationship?

Then answer them with the simplest interface backed by your real sources: a SQL query, an existing tool, a search index. That baseline is not a disposable stopgap. It teaches you the domain vocabulary, who owns which data, how people actually ask, and where answers go wrong. Make it a strong baseline, too. If the competitor is document retrieval, compare against good retrieval (embeddings plus keyword search plus a reranker), not a strawman.

If fixed joins stay clear and fast, you may never need the graph. That's a fine outcome.

## When a graph might pay for itself

A graph deserves a serious evaluation when several of these hold:

- variable-depth traversal is common, and you can't know the depth at design time;
- relationships carry properties that matter, such as authority, confidence, provenance, or validity intervals;
- many domains share identifiers and relationship vocabulary;
- new path patterns show up often enough that hard-coded joins keep breaking;
- authorization or impact analysis depends on following relationships;
- answers need to preserve the path that produced them.

None of these is sufficient alone. Recursive SQL handles a modest dependency graph. A join table can hold relationship attributes. A policy engine may be safer for authorization than exposing traversal to a general query interface.

Stay with what you have when reads are keyed by known IDs, joins have a fixed depth, document relevance matters more than relationship structure, your identity resolution isn't mature enough to populate trustworthy edges, or freshness would depend on a fragile duplicate pipeline. And be honest about one more: if nobody on the team can own schema changes, query governance, and rebuilds, the graph will rot.

Two clarifications save a lot of arguments. First, traversal doesn't require formal logic. An **ontology** is a formal model of a domain's classes and rules, and a **reasoner** is software that infers new facts from those rules. A labeled graph with no reasoner can answer explicit path queries just fine, and an ontology-backed graph can still contain false assertions. One study of generating SPARQL (the standard query language for RDF graphs) from plain-language questions found that checking generated queries against the ontology improved the authors' benchmark results ([Allemang & Sequeda, 2024](https://arxiv.org/abs/2405.11706)). That supports ontology checking for that task, not a reasoner in every graph. Second, graph algorithms need a named decision. A shortest path needs a defensible edge cost, and blending latency, confidence, and permission into one number hides policy inside arithmetic.

## Run a reversible pilot

Here's the loop I'd use. It tests a **graph projection**: a derived graph view built from your sources, keeping their identifiers and versions. Every "no" returns to the interface you already run.

![A decision loop from competency questions to a source-backed baseline, a measured comparison, and a small graph projection, with every "no" returning to the existing interface.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.04-knowledge-graph-tradeoffs/diagram-1.png)

*Notice that adoption is the last box, not the first, and both decision points have an exit back to what you already run.*

Pick one domain question with a known answer set. Keep the source systems authoritative. Build the smallest projection that can answer it. Then score it against the baseline on the same eval cases. Measure path precision and recall, identity errors, freshness lag, unauthorized expansion (traversal reaching records the caller isn't allowed to see), latency, operator effort, and whether the downstream task actually succeeds.

Then break it on purpose: delete a source record, apply a correction, rebuild, and check the answers.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.04-knowledge-graph-tradeoffs) does a tiny version of this with invented services. The existing interface is a two-hop SQL-style join; the pilot is an adjacency list traversed to any depth. On a dependency chain deeper than two hops, the join misses services and the projection finds them. Then the example deletes one dependency in the source. The unrebuilt projection still finds every correct answer, plus extra paths the source no longer supports, so its precision drops while its recall looks perfect. That is the tidy chain from the opening. After a rebuild, it is exact again.

The adoption rule is the part I'd steal. A `Score` holds precision, recall, and a count of answers read from an older source version than the current one:

```go
// Adopt only on a gain fixed before the pilot ran, and only if a rebuild
// after a source change restores fresh, equally precise answers.
func Decide(baseline, pilot, afterRebuild Score, minGain float64) string {
	if pilot.Recall-baseline.Recall < minGain {
		return "keep existing interface: graph does not earn its cost"
	}
	if afterRebuild.StaleAnswers > 0 || afterRebuild.Precision < pilot.Precision {
		return "keep existing interface: projection cannot be rebuilt reliably"
	}
	return "adopt graph projection with rebuild and correction controls"
}
```

The tests cover both outcomes. On variable-depth questions the graph wins. On shallow questions the join ties it, and the decision is to keep the join. It leaves out authorization, entity resolution, and operator effort, so it shows the shape of the decision, not that your graph is ready.

## Count the whole bill

The license and the query latency are the small line items. The rest of the bill is domain modeling and stakeholder agreement, entity resolution and correction workflows, ingestion and deletion propagation, ontology and query migration, authorization on nodes, edges, paths, and the source records behind them, provenance and time, backup and rebuild, eval sets for path correctness, and people who can debug traversal when it goes sideways.

Compare that bill with the failure cost of your current design. If agents keep missing variable-depth dependencies or can't explain relationship-based decisions, a graph may pay for itself. If the real problem is stale policy lookup or bad document ranking, the graph is a detour.

## Guidelines

1. **Write competency questions with known answers before choosing a store.** If you can't list them, you aren't ready to evaluate a graph.
2. **Build a source-backed baseline first, and make it strong.** Compare against your best existing query or retrieval, not a strawman.
3. **Set the adoption margin before the pilot runs.** Decide how much better the graph must be, on which metric, before you see the results.
4. **Keep sources authoritative and stamp every projection with a source version.** A graph answer should be able to say how old it is.
5. **Inject a deletion and a correction, then rebuild.** Adopt only if the rebuilt projection returns fresh, exact answers.
6. **Name the decision before running a graph algorithm.** No shortest path without a defensible edge cost.

Knowledge graphs aren't magic infrastructure or an inevitable destination. Pick the smallest semantic system that makes the important decision more reliable and that your team can keep governed. Next in the [series](https://substack.com/@soypetetech): once you've decided a graph earns its keep, how do you tell whether it's populated enough to answer your questions? A complete diagram can still produce an empty answer.
