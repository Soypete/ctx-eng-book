---
title: The Nearest Chunk Is Not the Answer
subtitle: Semantic search finds candidates; your application still has to check their scope, authority, and freshness.
module: ch09.02-vector-and-semantic-retrieval
mood: confused
scheduled: 2027-01-22
---

A customer asks the support assistant how to rotate an API key. Search by meaning returns a beautifully relevant runbook for an old product version. The next result belongs to another customer.

That is an invented failure, but nothing in it is exotic. The search found text about the right task. Nobody checked whether the instructions applied to this customer. Excellent vocabulary match. Terrible support ticket.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I argued for routing a question before retrieving for it: a fact the application can look up, like an account's current plan, should not come from search. This post covers the questions where search is the right route.

I use **semantic search**, finding text by meaning rather than exact words, when a question and its evidence might use different phrasing. But **semantic search generates candidates. It does not establish authority, scope, or freshness. The code around it has to check those.**

## Similarity gets you to the starting line

An **embedding** is a list of numbers a model produces to represent text. **Dense retrieval**, also called vector search, embeds stored passages and the question, then ranks passages by how close their representations are. Those passages are **chunks**: pieces cut from larger documents so they can be retrieved individually.

A common comparison is **cosine similarity**, which measures how closely the vectors' directions align. The **top-k** results are the k highest-ranked chunks. They are candidates for the model's prompt, not automatically evidence it should use.

This is useful when the customer says “rotate my key” and the documentation says “replace a credential.” Different words, similar meaning. Dense retrieval can recover relevant passages that keyword search misses.

But similarity does not establish truth, permission, or completeness. An embedding can preserve the topic while losing an identifier, effective date, or scope restriction. I treat its results like any query against a derived dataset: proposals that need checking. The **pipeline** is the application code that retrieves, checks, and assembles those proposals into prompt context.

That starts before the query. Chunk around an evidence unit: a policy clause, a group of troubleshooting steps, a function, or a section. A whole manual can bury the procedure; isolated sentences can lose prerequisites and exceptions. Preserve the document ID, location, heading hierarchy, and neighboring links so the pipeline can recover the surrounding evidence.

## Make scope an enforced constraint

**Metadata** is the structured information stored beside each chunk. It includes the **tenant**, meaning the customer account the content belongs to, along with product version, validity dates, language, document type, and authorization scope. **Authority** means which source is entitled to establish the answer for this question. Similarity cannot choose that for you.

These are constraints known before ranking. Use them to limit eligible candidates. A passage about credential rotation should not qualify merely because it sounds right when it belongs to another customer or describes an inapplicable version.

For a customer-scoped request, I treat the tenant constraint as required. The example below permits an absent filter to demonstrate the bug; that is not a safe request contract to copy into a service. Nor should an index contain secrets or unrestricted access-control data if its filtering boundary cannot enforce their restrictions.

## The index is a copy

The **canonical source** is the system that owns the authoritative content. An index result should point back to that source. **Hydration** means resolving the candidate against it to fetch current text, verify access, and preserve **provenance**, the record of where the evidence came from.

The distinction matters: metadata in a derived index does not replace checking current content and access at the source. A relevant-looking result can still refer to something withdrawn after indexing.

Here is the information I need across that boundary:

| Record with the indexed chunk | Verify or retrieve from the canonical source |
|---|---|
| Document ID, location, hierarchy, neighboring links | The current text that the candidate points to |
| Tenant, product version, validity interval, authority, authorization scope | Whether the evidence is applicable and this reader may access it |
| Ingestion time, source version, embedding version, deletion state | Whether the source still exists and is current |

Hydration does not replace maintaining the index. Define how corrections and deletions propagate and how the index is rebuilt. Otherwise the application keeps retrieving candidates it must discard. A copied deletion field is a record to maintain, not proof that nothing changed afterward.

Treat the embedding model, preprocessing, chunking rules, distance function, index settings, and corpus snapshot as one versioned retrieval system. Record the vector-normalization contract too: whether and how vectors are scaled before comparison. Changing any component can change rankings and requires evaluation against the previous behavior.

![A question uses the index's embedding model version; scope filters constrain retrieval, and candidates pass canonical-source checks before entering prompt context.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.02-vector-and-semantic-retrieval/diagram-1.png)

*The top-k results are not the prompt: current-source and access checks still sit between them.*

## Follow the failure through the code

The [full runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.02-vector-and-semantic-retrieval) uses an in-memory index and invented customers, `acme` and `globex`. Its vectors are hand-written so it runs offline. From that folder, run `go run .` to see the failure and the checked result; `go test .` verifies the behavior.

This excerpt comes from its search method. Here `ix` is the index, `model` identifies the query's embedding model, `q` is the query vector, and `f` holds tenant and product-version constraints. `qn` is the normalized query vector; `cands` collects candidates. Normalizing both vectors to length one makes their dot product equal cosine similarity.

```go
// The query and the index must come from the same embedding model.
if model != ix.EmbeddingModel {
	return nil, ErrModelMismatch
}
qn := normalize(q)
var cands []Candidate
for _, c := range ix.Chunks {
	// Scope is metadata, applied before ranking, not hoped for in the vector.
	if f != nil && (c.Tenant != f.Tenant || c.Version != f.Version) {
		continue
	}
	cands = append(cands, Candidate{c, dot(normalize(c.Vec), qn)})
}
```

The hand-written vectors deliberately put the wrong evidence ahead of the applicable guide. This demonstrates control flow, not measured embedding quality:

| Stage | Leading result | What the check changes |
|---|---|---|
| Similarity only | The old-version runbook, followed by another customer's runbook and a withdrawn FAQ | Nothing is excluded on scope or source state. |
| Tenant and version constrained | The withdrawn FAQ | The wrong-version and other-customer runbooks are excluded before ranking. |
| Canonical-source check | The guide saying “replace a credential” | The withdrawn FAQ is dropped because its source is marked deleted. |

The last row is the paraphrase we wanted all along. It becomes eligible through checks that similarity cannot perform.

Keep the example's boundary in view. Its hydration function checks whether a source record is missing or deleted; it does not fetch updated text or implement authorization. Its tests prove the scoped filtering, deletion check, normalized comparison, and rejection of a query embedded with a different model. They do not prove production retrieval quality or source availability.

## Measure the checked path

**Approximate nearest-neighbor search (ANN)** avoids exhaustive comparisons, trading retrieval accuracy for latency and memory. The example uses exhaustive comparisons, so its filter loop does not demonstrate how a production ANN index behaves with restrictive filters.

Evaluate the filters your requests actually require. A **judged workload** is a set of representative questions paired with evidence a person has marked as relevant. Start with those questions, identify the applicable source and evidence unit, and record the required scope. Then compare retrieval configurations on the same workload.

Measure candidate recall: whether relevant evidence makes it into the returned candidates. Also measure stale-result and unauthorized-candidate rates, latency percentiles, and whether the eventual answer is supported by the retrieved evidence. Returning the right chunk and producing a supported answer are separate checks.

Include source verification in the path you measure. Search timing alone does not describe a pipeline that also fetches canonical content. The offline demo supplies no production latency budget or source-outage behavior to copy.

Compare against keyword search and simple structured lookups, too. Dense retrieval earns its place when it recovers paraphrased evidence those methods miss at acceptable cost. Changing chunk size, overlap, k, the model, or the index deserves the same measured comparison.

## Guidelines

1. **Require scope before ranking.** Test that wrong-tenant and inapplicable-version content is excluded.
2. **Chunk around evidence boundaries.** Preserve document identity, location, hierarchy, and neighboring links.
3. **Verify candidates against canonical content.** Check current text and access before admitting evidence to the prompt.
4. **Record and maintain source history.** Track ingestion time, source and embedding versions, and deletion state; define correction, deletion, and rebuild behavior.
5. **Version and evaluate the retrieval system together.** Check model compatibility and normalization, then rerun the judged workload when a component changes.
6. **Compare the checked path with simpler retrieval.** Measure recall, latency, stale and unauthorized candidates, and answer support under the required filters.

I want semantic search to find the passage whose wording I did not anticipate. I still want application code to check whether that passage applies, is current, and is allowed to reach the reader. That boundary is the point of this installment in my [context engineering series](https://substack.com/@soypetetech). Next comes combining dense candidates with keyword results and explicit relationship paths while keeping those checks intact.
