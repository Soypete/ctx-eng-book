---
title: Don't Search for What You Can Look Up
module: ch09.01-lexical-and-relational-retrieval
scheduled: 2027-01-20
mood: confused
---

A support assistant gets asked, "What plan is Acme on?" It runs a search over account notes, and the top result is a note from March: "Acme asked about moving their plan tier up to Enterprise next quarter." The assistant answers "Enterprise." The billing system says Acme downgraded to Pro on October 1.

That exchange is invented, but nothing in it is exotic. The search worked. It found the note that best matched the words in the question. The failure happened one step earlier, when the system treated "what plan is this account on?" as a search problem at all.

This post opens the retrieval part of my [context engineering series](https://substack.com/@soypetetech), where context engineering means deciding what information a model sees before it answers. Last time I closed out extraction by arguing that one quality score can hide the languages where an extractor fails. Retrieval has the same trap in a different shape: one mechanism asked to answer every kind of question.

My argument: classify what a question needs before you pick how to retrieve it. Search proposes candidates. Lookups against the system that owns a fact return answers. Mixing those up is how a well-ranked, out-of-date note becomes the customer's plan.

## Retrieval generates candidates

**Retrieval** here means any step that fetches information to put in front of a model. The common kinds are:

- **Lexical search**: matching the words in a query against words in documents, usually ranked with BM25 (more on that below).
- **Dense search**: turning text into vectors (lists of numbers called **embeddings**) and finding passages whose vectors are close, so "login keeps failing" can find "intermittent authentication errors."
- **Graph traversal**: following typed relationships, like "this order belongs to this account, which is governed by this contract."
- **Relational lookup**: a keyed, scoped query against the **system of record**, the database that owns the fact (billing, for a customer's plan).

The first three are **candidate generators**. They propose evidence that may be useful. A high rank tells you a passage resembles the query. It does not tell you the passage is authoritative, current, in scope for this user, or even about the right entity.

A relational lookup is a different operation. It doesn't compete in a relevance ranking. It fills a slot the task requires, like "current tier for this account," from the state that governs it.

So before trusting any route, I ask five questions:

- **Authority**: which source owns this claim?
- **Semantics**: does the representation keep the entity and meaning the question needs?
- **Scope**: is this candidate allowed for this user, **tenant** (the customer organization whose data it is), and purpose?
- **Freshness**: which version and effective time does it reflect?
- **Evaluation**: what tests showed this route works for this kind of question?

## Route the question first

"Find discussions of intermittent authentication failures" is a ranking problem. "Fetch order 2026-1841 for this tenant" is a keyed lookup. "Which policy version governed this approval?" is a lookup with a date in it. Similarity is useful for the first one and unsafe as the source of truth for the other two.

![An information need is routed by what it requires: exact facts go to a scoped lookup and come back as authoritative state; search and traversal routes produce candidates that still have to be verified.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.01-lexical-and-relational-retrieval/diagram-1.png)

*Notice that only the lookup path skips the "candidates" box. Everything ranked still has to be checked.*

One rule about who does the routing: the application derives scope, like the tenant and account, from authenticated session state. A model can suggest search terms. It should never invent a tenant filter, and it should never swap an authoritative lookup for a broad search because the search was easier to call.

## BM25 ranks. It doesn't match exactly.

**BM25** is the standard lexical ranking function. It scores a document higher when query terms appear often in it, when those terms are rare across the whole collection, and when the document is short enough that the matches aren't diluted. It's effective for error codes, rare product names, quoted phrases, and domain words whose spelling matters.

But it is still a ranking function, not a database `WHERE` clause. Before anything is scored, an **analyzer** rewrites the text: lowercasing, splitting on punctuation, sometimes stemming or adding synonyms. I wrote a small [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.01-lexical-and-relational-retrieval) for this post: a tiny BM25 index and an account lookup over invented data, no database or model required. Its analyzer turns `ERR-4012` into two tokens, `err` and `4012`. The top BM25 result for `ERR-4012` is a short chat log that says "err 4012 again" twice and never contains the string `ERR-4012`. The runbook you actually wanted ranks second.

When exactness is the requirement, use a keyword field (stored raw, not analyzed), a phrase query, or a structured key. The same example's keyword-field filter returns only the runbook.

The opposite overstatement is also wrong. "Lexical search doesn't understand synonyms" depends on how you configured it: analyzers, query expansion, and fields all change the behavior. Test the system you deployed, not the label on it.

## Relational lookups carry authority

User tier, current order status, granted permissions, and whether a workflow step committed all belong behind typed, scoped queries against the system of record. Select only the fields the task needs, and keep the version and effective time with the answer:

```sql
-- scope and effective time are part of the query, not a filter applied afterward
SELECT tier, effective_at, version
FROM account_entitlement
WHERE tenant_id = $1
  AND account_id = $2
  AND effective_at <= $3   -- "as of" lets you answer "what governed this decision?"
ORDER BY effective_at DESC
LIMIT 1;
```

The query alone doesn't make the answer safe. Parameterized inputs, row-level policy, transaction isolation, and authorization all decide whether you can use the result. But no vector index over entitlement documentation can stand in for the current account record.

The companion example runs an in-memory version of that query beside its BM25 index. Its tests pin down four claims. The top search hit for "what plan tier is acme on?" is the stale Enterprise note, while the lookup returns Pro, version 2. The `ERR-4012` ranking behaves as described above. Two tenants that both have an account called "acme" each get their own row, and an unknown tenant gets "not found" instead of someone else's data. And an as-of date in June returns the Enterprise version that governed then.

"Not found" matters here. It is an answer. It is not a cue to fall back to search and hope something similar turns up.

## Combine only when the task needs it

Some questions really are mixed. A support request might need a relational lookup for the customer's product version, lexical search for the error code they pasted, and dense search for their description of the symptoms. That's fine, if it's planned.

Apply authorization and metadata filters before candidate generation where the backend allows it, so out-of-scope documents never enter the ranking. Keep each result's source, score type, and retrieval version attached. Scores from different systems aren't on the same scale: a BM25 score and a vector similarity score can't be compared or added without a **fusion step**, a deliberate rule for combining separate rankings into one.

Then evaluate each route against the failures it actually has. For lexical search, build judged queries (queries where you already know which documents are correct) with rare terms, phrases, misspellings, identifier variants, and negation. For relational lookups, test wrong-tenant, missing, stale, concurrently updated, and superseded records.

## Guidelines

1. **Classify the question before you retrieve.** Decide whether it needs an authoritative fact, a literal match, a paraphrase match, or a relationship path, and route it there.
2. **Answer authority questions with a scoped lookup.** Never let a ranked search result supply a customer's tier, status, or permissions.
3. **Take scope from the session, not the model.** Tenant and account filters come from authenticated state; the model only proposes search terms.
4. **Use keyword fields or keys when the exact string matters.** Don't rely on BM25 to return only documents that contain an identifier verbatim.
5. **Treat "not found" as an answer.** Don't fall back to search when an authoritative lookup comes back empty.
6. **Keep source, score type, and version with every result.** Don't compare or merge scores from different retrievers without a fusion step.
7. **Test each route against its own failures.** Misspellings and identifier variants for lexical search; wrong-tenant and superseded records for lookups.

Search is good at finding things that resemble your question. It was never meant to decide what's true about one account right now. Route the question first, look up what you can look up, and treat everything ranked as a candidate. Next in the [series](https://substack.com/@soypetetech), I'll take on dense retrieval: what makes semantic search governable, from how you chunk documents to how you keep a vector index from escaping the rules that apply to its source.
