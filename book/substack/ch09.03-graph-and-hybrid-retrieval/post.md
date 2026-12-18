---
title: Similar Is Not Connected
subtitle: Choose retrieval methods for the evidence a question needs, and make every relationship earn its place in context.
module: ch09.03-graph-and-hybrid-retrieval
mood: professor
scheduled: 2027-01-25
---

Ask an assistant backed by vector search, which finds passages with similar meaning, "Which services depend on the payments database?" It returns a payments runbook, a postmortem, and a billing FAQ. All three are about payments; none answers the question.

The answer is a set of paths: `checkout` depends on `payment-api`, which depends on `payments-db`; `refunds` depends on `payments-db` directly. This is an invented service map. It illustrates a specific failure: finding relevant language does not establish a dependency.

Last time I argued that semantic search finds candidates, not answers. This question shows the other limit: some answers are not passages at all. I want the retrieval plan to start with that distinction. When relationships are the evidence, retrieve relationships. Adding more search results won't make them appear.

## Choose the evidence before the search

A **retriever** finds candidate context for a question. A **candidate** might belong in the model's context; it has not yet earned its place. The useful distinction is what each retriever can supply:

- **Lexical search** matches words and identifiers; BM25 is a scoring function for this kind of search.
- **Dense search**, also called vector search, compares numeric representations of meaning to find similar passages, including paraphrases.
- **Graph retrieval** follows explicit relationships. A graph has **nodes**, such as services, and **edges**, such as `depends_on`, connecting them. Following those edges is **traversal**.

Dense search finds what is similar. Traversal finds what is connected. For the payments question, I need `depends_on` paths, not more passages containing "payments."

**Hybrid retrieval** uses more than one retriever. Running all of them on every question adds latency and candidate noise. I would start with a validated question: the requested task, the caller's identity, and the scope they are permitted to access. The retrieval planner then selects the methods that can supply the required evidence.

For this question, the decision is concrete: dependencies require graph traversal. Wording or paraphrase calls for lexical and dense search. A task needing both gets a selected combination. Required authoritative lookups, such as the current policy, fill designated places in context instead of competing with search results for relevance.

This describes the decision the planner must make, not an implementation of a natural-language router. The Go example below receives an evidence category that has already been chosen. It does not discover that category, and it supplies no measured routing latency. A wrong choice here can prevent the graph from running at all.

Before the diagram, two terms: **fusion** combines ranked candidate lists, and **lineage** records how a candidate reached the result, including its retrievers and graph path. Deduplication uses a **canonical ID**, the stable identifier for a source or entity, so the same result does not occupy several places.

![A validated question selects lexical and dense retrieval, graph traversal, or a selected combination; authorized candidates are fused with lineage into context.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.03-graph-and-hybrid-retrieval/diagram-1.png)

*Notice that evidence selection precedes retrieval, and restricted graph nodes never enter the ranked candidates.*

## Make the path earn its place

A graph path is still a candidate. It has more structure, not automatic authority.

Start with **entity resolution**: connecting the question's name to the correct node. "The payments database" must resolve to `payments-db`, not its replica or the payments team. Dense or lexical search can supply a starting candidate for that resolution; it does not establish that the candidate is correct. Check the entity and its scope before following its edges.

Then follow only relationships that answer the question. A postmortem may have a `mentions` edge to the database. Treating that as `depends_on` turns an incident report into an architecture diagram. Likewise, "occurred after" does not mean "caused by." A permission path is evidence for an authorization service to evaluate, not a grant for the model to interpret.

Edges also need **provenance**, a record of where the relationship came from, and validity: whether it applies to the task's time and scope. The pipeline that extracts or promotes edges is part of retrieval correctness. An edge that was never created is a pipeline defect; an existing edge still needs its validity checked before use. Recording provenance without checking it is bookkeeping, not validation.

Bound traversal by relation type, depth, time, authorization, and cost. Preserve the path with the candidate, so the eventual context carries the relationship that supports the answer rather than just a service name.

## Follow the dependency in code

The [runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.03-graph-and-hybrid-retrieval) uses an in-memory graph and constructed search results. It needs no model or database. Its `Plan` function maps an already-selected evidence category to retrievers; `Graph.Dependents` walks dependency edges backwards from the database.

Here is that traversal's inner loop. `g.Edges` holds the relationships; `e` is the edge being examined. `cur` is the current node and its path, `rels` lists allowed relationship types, `seen` prevents revisits, and `can` checks the caller's authorization. `out` collects candidates; `next` collects nodes for the next depth level. `path` retains the edges supporting each result.

```go
for _, e := range g.Edges {
	if e.To != cur.id || !rels[e.Rel] || seen[e.From] {
		continue
	}
	seen[e.From] = true
	if !can(e.From) {
		continue // authorization is part of generation, not cleanup
	}
	path := append(append([]Edge{}, cur.path...), e)
	out = append(out, Candidate{ID: e.From, Path: path})
	next = append(next, item{id: e.From, path: path})
}
```

The surrounding loop enforces depth. This small example scans its edge list for each expanded node; it is a demonstration, not a production storage design. It records provenance but does not validate edge freshness. Its path formatter produces readable dependency chains for logs and model context; that string alone does not carry the full provenance record.

Authorization happens before a candidate takes a rank. Filtering afterward can leak counts, gaps, or positions if those are exposed. This example also stops traversal at a restricted node, hiding anything reachable only through it. That conservative choice can hide an otherwise visible dependent. The authorization service must decide whether such a result may be shown; the model cannot infer permission from the path.

## Agreement is not evidence quality

**Reciprocal Rank Fusion (RRF)** combines rankings by adding `1 / (k + rank)` for each list containing a candidate. It avoids comparing raw lexical and dense scores as though they shared a scale. The constant `k` and participating lists are configuration to evaluate.

In the constructed example, fusing every list puts the postmortem first, while `checkout` ties with the billing FAQ at the bottom. This illustrates the mechanism, not a measured performance gain: RRF rewards agreement without knowing whether a document answers a dependency question. If retrievers share a stale source, they can agree on the same mistake.

Keep lineage through fusion: retriever names, ranks, graph paths, filters, corpus versions, and exclusions. Document candidates need passage locations. Those records let you distinguish a bad relationship from a bad merge and identify which source version supplied the evidence.

To test whether the graph helps, run an **ablation**: use the same questions while changing which retrieval methods run. Start by comparing the graph route with lexical plus dense search and a **reranker**, a model that reorders a candidate shortlist. Check whether the graph recovers required evidence the baseline misses and whether the answer's claims are supported. Then compare latency and cost, and check for unauthorized candidates. Broaden to individual retrievers, selected combinations, and an **oracle route**, where the evaluation supplies the intended route, to separate routing failures from retrieval failures.

Classify misses before tuning. Did the planner select the wrong route? If the graph ran, was an edge missing, the entity wrong, the path outside the depth or relation limits, or the evidence correctly denied? Only the limits case calls directly for traversal tuning. A reported graph improvement on someone else's corpus is a reason to run this comparison, not a substitute for it.

## Guidelines

1. **Select retrievers from the evidence required.** Test routing separately from traversal.
2. **Check entity, relation type, provenance, and validity before using a path.** Reject `mentions` as dependency evidence.
3. **Bound traversal and authorize during generation.** Test both restricted nodes and visible nodes reachable only through them.
4. **Evaluate fusion configuration.** Check whether agreement promotes irrelevant or stale evidence.
5. **Deduplicate by canonical ID and retain lineage.** Preserve paths, passage locations, ranks, filters, corpus versions, and exclusions.
6. **Compare against lexical plus dense search with a reranker.** Keep the graph only when recovered evidence justifies its operational cost.
7. **Classify misses before changing limits.** Separate routing, missing edges, wrong entities, traversal limits, and correct denials.

Similar is not connected. I want a retrieval plan that chooses relationship evidence when the question requires it, then checks whether that evidence deserves to reach the model. Next in the [context engineering series](https://substack.com/@soypetetech), I'll make that plan explicit: where reranking fits, how context gets a budget, and when retrieval should stop.
