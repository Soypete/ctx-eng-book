---
title: The Nearest Chunk Is Not the Answer
module: ch09.02-vector-and-semantic-retrieval
scheduled: 2027-01-22
mood: confused
---

A customer asks the support assistant how to rotate an API key. The vector search returns a near-perfect match: clear steps, the right vocabulary, a very high similarity score. The steps are for last year's product version, and the runbook in second place belongs to a different customer.

That is an invented failure, but nothing in it is exotic. The search did exactly what it was built to do. It found the text that sounds most like the question. Nobody asked it whether that text was current, whether this customer was allowed to see it, or whether its source still existed.

This post is part of my [context engineering series](https://substack.com/@soypetetech). In the previous post I argued that you should classify a question before choosing how to retrieve for it: an order number belongs to a keyed database lookup, a rare error string belongs to keyword search. This post covers the case where semantic search, finding text by meaning rather than by exact words, *is* the right tool, and why it is still only the first step.

My argument: **semantic search generates candidates. It does not decide authority, scope, or freshness, so the code around it has to.**

## What dense retrieval actually does

An **embedding** is a list of numbers a model produces for a piece of text, arranged so that texts with similar meaning land near each other. **Dense retrieval** (also called vector or semantic search) embeds your documents ahead of time, embeds the question at request time, and returns the stored pieces whose embeddings are closest to the question's.

Those stored pieces are **chunks**: passages cut from larger documents so each one can be embedded and returned on its own. "Closest" is usually measured with **cosine similarity**, which compares the direction of two vectors. The search returns the **top-k**, the k highest-scoring chunks, and those get pasted into the model's prompt as context.

This is genuinely useful. If the customer writes "rotate my key" and your docs say "replace a credential," keyword search can miss the match. Dense retrieval can find it, because the two phrasings mean similar things.

But look at what the score measures: closeness in a learned representation. It does not measure truth. It does not know which product version the reader runs, which customer they work for, or whether the document was withdrawn last Tuesday. An embedding can preserve the general topic while losing the one identifier, effective date, or scope restriction that made the passage applicable.

So I treat the output of a vector search the way I treat the output of any query against a derived dataset: a set of **candidates** that still need checking before anything downstream relies on them. The checking belongs to the **pipeline**, the application code that retrieves, filters, and assembles context before the model sees any of it.

## Chunk around evidence, not around token counts

The chunk is the unit the system can return, so it is also the unit of evidence. Embed a whole manual and the one applicable procedure gets buried in an average of everything else. Split every sentence and you strip away the prerequisite in the line above and the exception in the line below.

Chunk around meaningful units instead: a policy clause, a group of troubleshooting steps, a function, a section. Keep the document ID, the location in that document, the heading hierarchy, and links to neighboring chunks so the pipeline can expand context when it needs to.

## Put scope in metadata, not in the vector

**Metadata** here means the structured fields you store next to each chunk: tenant (the customer account the content belongs to), document type, product version, validity dates, language, authority, and who is allowed to read it.

These are constraints you know *before* similarity ranking. Apply them as filters before or during the search, not as something you hope the embedding captured. "This chunk is about API keys" survives embedding. "This chunk applies only to tenant `acme` on version 3" does not, and you should not ask it to.

One corollary: don't put secrets or unrestricted access-control data into an index whose filters can't actually enforce them. If the index can't keep a chunk away from the wrong reader, the chunk shouldn't be in that index.

## The index is a copy, so point back to the original

A vector index is derived from your real documents. Call those the **canonical source**: the system that owns the text and decides whether it is current. Every search result should carry a pointer back to it, so the pipeline can fetch current text, check access, and keep provenance (the record of where the evidence came from). I call that lookup **hydration**: resolving a candidate against its source before it reaches the prompt.

Without hydration, a deleted or corrected document keeps answering questions until someone rebuilds the index. Record ingestion time, source version, embedding version, and deletion state for each chunk, and decide in advance how corrections and deletions reach the index.

The embedding model belongs in that version record too. Treat the embedding model, preprocessing, chunking rules, distance function, index settings, and corpus snapshot as one versioned retrieval system. Change any of them and the rankings can change, even when no document did.

![A question is embedded with the index's model version and filtered by scope before ranking; top-k candidates are dropped unless their canonical source is current and visible.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.02-vector-and-semantic-retrieval/diagram-1.png)

*Notice that the top-k results are not the prompt: one more check sits between them and the model.*

## What that looks like in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.02-vector-and-semantic-retrieval) is a tiny in-memory index with hand-written three-number vectors standing in for a real embedding model, so it runs offline and gives the same answer every time. It indexes five invented chunks for two customers, `acme` and `globex`. The search function checks the embedding model, filters on metadata, then ranks:

```go
// The query and the index must come from the same embedding model.
if model != ix.EmbeddingModel {
	return nil, ErrModelMismatch
}
for _, c := range ix.Chunks {
	// Scope is metadata, applied before ranking, not hoped for in the vector.
	if f != nil && (c.Tenant != f.Tenant || c.Version != f.Version) {
		continue
	}
	cands = append(cands, Candidate{c, dot(normalize(c.Vec), qn)})
}
```

Here `qn` is the question's vector. Because both vectors are normalized to length one, the dot product is the cosine similarity.

Run it with no filter, and the top three for an `acme` user on version 3 asking how to rotate a key are: the version-2 runbook, `globex`'s runbook, and a withdrawn FAQ. All three score higher than the correct answer. With the tenant and version filter, the withdrawn FAQ still ranks first, because the index doesn't know its source was deleted. Hydration against the canonical store drops it, leaving the chunk that says "replace a credential." That is the paraphrase dense retrieval exists to find, and it only reaches the prompt after two checks that have nothing to do with similarity.

The tests assert each of those steps, plus one more: a query embedded with a newer model than the index is an error, not a quiet comparison between incompatible vectors.

The example skips the parts that need real infrastructure: an embedding API, an authorization service, and a production-scale index.

## Tune with a judged workload, not defaults

Production indexes usually use **approximate nearest-neighbor (ANN)** search, which skips most of the comparisons to stay fast. That trades some retrieval accuracy for latency and memory. The defaults are someone else's tradeoff.

Tune against a **judged workload**: real questions paired with the chunks a person marked as correct. Measure candidate recall (did the right chunk make the top-k?), latency percentiles, the stale-result rate, the unauthorized-candidate rate, and whether the final answer is supported by what was retrieved. Changing chunk size, overlap, k, the embedding model, or the index is a change to the retrieval system, and it deserves the same before-and-after comparison.

Better yet, design from the queries backward. Start with representative questions and the filters they require. Decide the evidence unit and which source is authoritative. Only then chunk, attach metadata, pick an embedding model, and configure the index. Compare it against a keyword or simple structured baseline. Dense retrieval earns its place when it finds paraphrased evidence those simpler methods miss, at a cost you can accept.

## Guidelines

1. **Treat nearest neighbors as candidates.** Nothing reaches the prompt on similarity score alone.
2. **Filter on scope before ranking.** Tenant, version, validity dates, and access belong in enforced metadata; test that an out-of-scope chunk never appears in results.
3. **Chunk around evidence units.** Keep document ID, location, hierarchy, and neighbor links on every chunk.
4. **Hydrate from the canonical source.** Drop any candidate whose source is deleted, superseded, or not visible to this reader.
5. **Version the whole retrieval system.** Reject queries embedded with a different model than the index, and rerun your judged workload on any change to chunking, k, model, or index settings.
6. **Beat a simpler baseline.** Keep dense retrieval only where it recovers evidence that keyword or structured lookup misses.

Semantic search is good at one thing: finding text that means roughly what you asked. Let it do that, then make the rest of the pipeline decide what is allowed, current, and true. Next in the [series](https://substack.com/@soypetetech): what happens when one retriever isn't enough, and how to combine dense candidates with keyword results and explicit relationship paths without turning "hybrid" into querying everything.
