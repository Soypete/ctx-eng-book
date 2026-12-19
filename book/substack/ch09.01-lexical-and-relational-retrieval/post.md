---
title: Don't Search for What You Can Look Up
subtitle: Route each question to the source that can answer it before you start ranking results.
module: ch09.01-lexical-and-relational-retrieval
mood: confused
scheduled: 2027-01-22
---

A support assistant gets asked, “What plan is Acme on?” It searches account notes, finds a discussion about upgrading to Enterprise, and answers “Enterprise.” The billing system says Pro.

That exchange is invented. The failure is concrete: a note about a possible change became an answer about current state. Better ranking doesn't fix the decision to search for a fact the application could look up.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context engineering means deciding what information a model sees before it answers. Last time, in “Validated Is Not the Same as True,” I argued that passing a check doesn't make an extracted statement true. Retrieval has a similar trap: finding a passage that mentions a fact doesn't make it the current answer. My rule for retrieval is simple: decide what kind of answer the task requires before choosing how to fetch it.

Search can find the upgrade discussion. Billing owns the current plan. I want both available, with different jobs.

## Decide what the question needs

**Retrieval** is the step that fetches information for the model. The routes do different work:

- **Lexical search** matches words in documents to words in a query. BM25, a ranking function based on term frequency, term rarity, and document length, is a common way to order those matches.
- **Dense search** represents text as lists of numbers called **embeddings**, then finds passages with similar representations. It serves questions expressed through paraphrases or related concepts.
- **Graph traversal** follows typed relationships, such as an order belonging to an account.
- **Relational lookup** queries a known record in the **system of record**, the source that owns the fact, using structured identifiers and access constraints.

Search and traversal produce **candidates**: evidence or paths that might help answer the question. A high ranking doesn't establish that a result is current, authorized, or about the right account. A relational lookup supplies a required fact from governed state without entering a relevance contest.

For Acme's current plan, I need a scoped lookup. Here, **scope** means the account and access boundaries that apply to the request, including the **tenant**, the customer organization whose data it is. For discussions about possible upgrades, I need candidates from notes. The old discussion can be useful evidence for that question without becoming the current plan.

![Questions route to a scoped relational lookup for authoritative state or to lexical, dense, and graph routes for candidates.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.01-lexical-and-relational-retrieval/diagram-1.png)

*Notice the separate state and candidate paths; both require valid scope, freshness, and authority before the model uses their results.*

The diagram separates lookup results from ranked candidates. It isn't permission to trust every database row. “Authoritative state” is a requirement the lookup must meet.

## Put the decision before the search call

In the application request path, establish the authenticated task state before selecting a retrieval route. Tenant and account scope come from that state. A model may propose search terms; it must not invent a tenant filter or replace a required lookup with a broad search.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.01-lexical-and-relational-retrieval) is a small program with invented notes, a lexical index, and an account lookup. It calls no database or model. Its `Need` structure describes the task through question text, an account identifier from authenticated task state, and the requested attribute, such as tier.

This excerpt shows its routing rule. `Route` names the selected operation, and `codeLike` checks whether the question contains an identifier shaped like an error code:

```go
// Classify routes the need before any retriever runs.
func Classify(n Need) Route {
	switch {
	case n.AccountID != "" && n.Attribute != "":
		return RouteLookup // authority question: never rank for it
	case codeLike.MatchString(n.Text) || strings.Contains(n.Text, `"`):
		return RouteLexical // the spelling matters
	default:
		return RouteDense
	}
}
```

The useful boundary is the first branch: a known account and an authoritative attribute select a lookup before any ranking happens. The full program contains the supporting types and implementations.

This is a demonstration, not a production router. It assumes the application has already established the account and attribute; it doesn't turn an ambiguous account name into a verified identifier. I would not treat an unresolved account as permission to take the default search branch. The application still owes the task a scoped lookup.

That is also a failure case to evaluate: did the question reach the operation that can answer it? A perfectly ranked note is still the wrong result for an account-state question.

## Spelling matters, but ranking isn't equality

Lexical search is useful for rare identifiers, domain vocabulary, phrases, and terms whose spelling matters. BM25 rewards relevant term matches, with adjustments for how common those terms are and document length.

Before scoring, an **analyzer** transforms the text into searchable terms. It can lowercase words, split punctuation, reduce words to stems, or expand terms. The example's analyzer lowercases text and splits on characters that aren't letters or digits. A hyphenated error code therefore becomes separate terms.

That distinction matters when the requirement is “contains this exact identifier.” A highly ranked document need not contain the raw string. A relevance score is not an equality check wearing a nicer hat.

Use a **keyword field**, which stores the value without text analysis, or a structured key when the raw value must match. Phrase queries serve phrase requirements. The example includes a keyword-field filter alongside its ranking function so you can inspect the difference.

I also wouldn't diagnose a search system by saying lexical search cannot handle synonyms. Its behavior depends on the analyzer, query expansion, fields, and document collection. Test the configuration you actually use.

## A lookup still needs a contract

For current tier, order state, permissions, or whether a workflow step committed, query the source that governs the fact. Select only the fields the task needs and retain the source version and **effective time**, the time from which the value applies.

The example's lookup takes tenant, account, and an as-of time. It excludes other tenants and accounts, excludes values effective after that time, and selects the remaining value with the latest effective time. It returns the tier with its version and effective time.

That is the extent of its historical claim. I would not present this small example as a complete reconstruction of everything the system knew at an earlier decision. Its selection rule is based on effective time.

In a database implementation, parameterized queries keep supplied values separate from query instructions. Row-level policy and authorization determine which records the caller may use. Transaction isolation determines what the read observes while updates occur. Those controls are part of the lookup's correctness, not benefits you get merely by choosing SQL.

Freshness still needs verification. For each result, ask which source version and effective time apply; for indexed evidence, ask which index snapshot supplied it. Calling a route authoritative doesn't answer those questions.

“Not found” should stay a lookup outcome. For this task, I'd have the assistant report that it couldn't retrieve the account's plan, rather than manufacture a tier from notes. A missing result doesn't authorize a different source to become billing.

## Combine evidence deliberately, then test the failures

A support question can need a lookup for product version, lexical search for an error code, and dense search for symptom descriptions. Choose that combination because the task needs those pieces.

Apply authorization and metadata constraints before candidate generation wherever the backend permits it. Preserve **provenance**, the record of where evidence came from: its source, retrieval version, and what its score means. BM25 scores and dense-search scores aren't directly comparable. A **fusion step** is an explicit rule for combining separate rankings; don't silently add unlike scores.

Evaluate lexical search with **judged queries**, questions whose correct results are already identified. Include rare terms, phrases, misspellings, identifier variants, and negation. Evaluate lookups with wrong-tenant, missing, stale, concurrently updated, and superseded records.

The companion tests demonstrate routing, scope, effective-time selection, and the difference between ranking and exact matching on invented data. They don't establish production reliability. Use them as a starting point for tests against your own sources and access rules.

## Guidelines

1. **Route before retrieving.** Require a scoped lookup for authoritative account facts; use search for evidence candidates.
2. **Derive scope from authenticated task state.** Establish the account and tenant before querying; don't let model-generated text supply access boundaries.
3. **Use keyword fields or structured keys for exact values.** Check the analyzer before relying on a lexical match.
4. **Verify lookup freshness and authority.** Retain the source version and effective time, and check authorization before using the result.
5. **Preserve missing results.** Report an unsuccessful lookup instead of answering the same authority question from search.
6. **Keep provenance with candidates.** Preserve source, score meaning, and retrieval version through any combination of results.
7. **Test each route's failures.** Include identifier variants for lexical search and wrong-tenant, stale, concurrent, and superseded records for lookups.

I want the assistant to find Acme's upgrade discussion when I ask about the discussion, and fetch the governed account record when I ask about the plan. That distinction belongs in the application before either result reaches the model. Next in the [series](https://substack.com/@soypetetech): dense retrieval and the index design that keeps semantic candidates governable.
