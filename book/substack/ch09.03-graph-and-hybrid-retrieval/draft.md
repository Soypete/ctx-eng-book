---
title: Similar Is Not Connected
module: ch09.03-graph-and-hybrid-retrieval
scheduled: 2027-01-25
mood: professor
---

Ask an assistant backed by vector search, "Which services depend on the payments database?" and watch what comes back: the payments runbook, a postmortem that mentions the database, and the billing FAQ. All three are about payments. None of them answers the question.

The answer is a set of paths. `checkout` depends on `payment-api`, which depends on `payments-db`. `refunds` depends on `payments-db` directly. That is an invented service map, but the failure is real: vector search found documents that *sound like* the question, because sounding like the question is the only thing it measures.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that vector search is a candidate generator, not an authority: it finds passages with similar meaning, and something downstream still has to check scope, freshness, and permission. This time the question is what to do when similar meaning is the wrong kind of evidence altogether.

My argument has two halves. When the relationship is the evidence, retrieve the relationship with a governed graph traversal. And when you combine retrieval methods, plan which ones run instead of running all of them and hoping fusion sorts it out.

## Three retrievers, three kinds of evidence

A **retriever** is the code that finds candidate context for a question. A **candidate** is something that might belong in the model's context, not something that already earned its place. Three retrievers come up constantly:

- **Lexical search** (BM25 is the classic scoring function) matches the words in the question. It is good at identifiers, error codes, and exact terms.
- **Dense search**, also called vector or semantic search, compares learned numeric representations of meaning. It finds paraphrases: "payment store" when the document says "payments-db."
- **Graph retrieval** starts from a known thing and follows explicit, typed relationships. In a **graph**, things are **nodes** (services, people, documents) and relationships are **edges** with a type, such as `depends_on`. Walking those edges is **traversal**.

Dense search finds what is similar. Traversal finds what is connected. "Which services depend on X?" is a connection question, so it needs connections.

## A graph path is a candidate too

It is tempting to treat a graph as the answer machine. It isn't. A path is a candidate with more structure, and it carries its own failure modes.

First, the question has to resolve to the right node. "The payments database" has to become `payments-db`, not `payments-db-replica` or the payments team. That step is **entity resolution**, and if it misses, every path after it is about the wrong thing.

Second, follow only the edge types the question needs. An incident write-up that *mentions* the database is connected to it, but not as a dependency. A `mentions` edge followed as `depends_on` turns a postmortem into an architecture diagram.

Third, an edge encodes only what it says. "Occurred after" is not "caused by." A permission path in the graph is evidence for an authorization service to evaluate, not a grant the model gets to interpret for itself.

Fourth, bound the walk. Limit depth, relation types, time validity, and cost, and check authorization as you go. Each edge should also carry its **provenance**, the record of where it came from (a deploy manifest, an extraction job, a human), so you can tell a declared dependency from one a model guessed.

## Hybrid should mean planned

**Hybrid retrieval** means using more than one retriever for a question. The lazy version runs lexical, dense, graph, and a SQL lookup on every request and merges whatever comes back. That adds latency, and worse, it adds noise that the merge step has to fight.

The better version is a plan. Start from the validated question: what the user asked, already checked against who is asking and what they may see. Then ask what shape its evidence takes. Wording or paraphrase goes to lexical and dense search. A relationship path goes to the graph. A question that needs both gets the generators it needs, and no more. Required lookups, like the caller's account or the current policy, don't compete in a ranking at all. They fill their own named slots in the context.

![A question is routed by evidence shape to lexical and dense search, graph traversal, or a selected mix; only authorized candidates are fused, with lineage, into context.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.03-graph-and-hybrid-retrieval/diagram-1.png)

*Notice that the evidence-shape decision comes first, and that a restricted node is dropped before fusion, so it never takes a rank.*

When you do merge ranked lists, **Reciprocal Rank Fusion (RRF)** is a good baseline. Each list contributes `1 / (k + rank)` for every candidate it returned, and the scores add up. It uses rank positions, so you never have to pretend a BM25 score and a cosine similarity are on the same scale ([Cormack, Clarke, and Büttcher, SIGIR 2009](https://doi.org/10.1145/1571941.1572114)). The constant `k` and the choice of lists are configuration, not universal truth. Weighted fusion or a **reranker** (a slower, more careful model that reorders a short list of candidates) may do better on your corpus. And if two retrievers read the same stale source, fusion will happily agree with itself.

## The traversal, in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.03-graph-and-hybrid-retrieval) builds the invented service map above, with stand-in dense and lexical results. Nothing calls a model or a database. Here is the core of the traversal, which walks `depends_on` edges backwards from the database, one hop per depth level:

```go
for _, e := range g.Edges {
	if e.To != cur.id || !rels[e.Rel] || seen[e.From] {
		continue // wrong node, wrong relation type, or already visited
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

`cur` is the node being expanded, `seen` prevents loops, `next` collects the following hop, `rels` is the allow-list of relation types, and `can` is the caller's authorization check. Every result carries the path that produced it. The tests prove that the dense results contain no dependents, that a `mentions` edge is never followed, that the depth limit holds, and that a restricted service never appears, along with anything reachable only through it.

Why check authorization inside traversal instead of filtering at the end? Because dropping hidden results after ranking still leaks information: gaps in the ranks, counts, and positions tell a curious user that something was there.

The example also shows why the plan matters more than the merge. Fuse all three lists for this relationship question and the postmortem ranks first, because two retrievers agreed on it. `checkout`, a real dependent, lands last, tied with the billing FAQ. RRF rewards agreement. It has no idea what kind of evidence the question needed.

## Keep the receipts

When candidates merge, deduplicate by canonical ID, the one stable identifier for a source document or entity, not by text. Then keep the **lineage**: which retrievers found each candidate, at what rank, through which graph path, under which filters and index versions. A graph-derived candidate should carry its path. A document candidate should carry its passage location. Without lineage, you can't tell why something reached the model, and you can't debug it when it shouldn't have.

Lineage is also how you find out whether the graph earns its keep. Run an **ablation**: the same evaluation questions with lexical only, dense only, graph only, selected combinations, and the full hybrid. Compare against a strong baseline: lexical plus dense plus a reranker. Measure recall, precision, latency, cost, unauthorized candidates, and whether the final answer's claims are supported. A graph is useful when it recovers evidence the baseline misses, not because its output looks more explainable. A lift someone else reported bundles their corpus, their queries, and their edges. Treat it as a reason to run your ablation, not a substitute for it.

When the graph route misses, classify the miss before tuning anything. The edge may never have been extracted, which is a bug in the pipeline that builds the graph. The question may have resolved to the wrong node. The path may be deeper than your limit or use a relation type you didn't allow. Or authorization correctly removed it. Each has a different owner, and only the third is fixed by tuning the traversal.

## Guidelines

1. **Route by evidence shape before you retrieve.** Send relationship questions to typed traversal and wording questions to lexical or dense search; don't run every retriever by default.
2. **Allow-list relation types and bound depth.** Test that an edge of the wrong type, such as `mentions`, is never followed.
3. **Authorize during candidate generation.** Assert that a restricted node never appears in any ranked list, not just in the final output.
4. **Fuse ranks, not raw scores.** Start with RRF as a baseline and treat `k` as configuration you evaluate.
5. **Deduplicate by canonical ID and keep lineage.** Every candidate should say which retrievers found it, at what rank, and through which path.
6. **Justify the graph with an ablation.** Keep it only if it beats lexical plus dense plus a reranker on your own questions.
7. **Classify graph misses before tuning traversal.** Record whether a miss was a missing edge, a wrong entity, a depth or type limit, or a correct denial.

Similar is not connected, and more retrievers is not a plan. Retrieve relationships when relationships are the evidence, and decide up front which generators a question deserves. Next in the [series](https://substack.com/@soypetetech), I'll turn that decision into an explicit query plan: what "right" means for a task, where reranking fits, and when retrieval should stop.
