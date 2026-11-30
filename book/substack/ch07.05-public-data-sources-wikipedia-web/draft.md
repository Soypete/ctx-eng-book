---
title: A Search Result Is Not a Source
module: ch07.05-public-data-sources-wikipedia-web
scheduled: 2026-12-21
mood: confused
---

The assistant answers a tax question with confidence and three links. The first link is a forum thread. The second is a Wikipedia article. The third is the government publication that actually states the rule. Only two of the three say what the answer says, and the one that ranked first is not one of them.

The example is invented; the failure is ordinary. A list of links looks like evidence. It is not evidence until someone checks that the page behind each link supports the specific claim it is attached to.

This post is part of my [context engineering series](https://substack.com/@soypetetech). **Context** is everything the application puts in front of the model for one task: instructions, records, retrieved documents, tool results. Last time I looked at hydration coverage: did each piece of context the task required actually arrive in usable form? Public web retrieval is where that question gets slippery, because a search can return ten confident-looking results and still deliver zero pieces of usable evidence.

My argument: public retrieval crosses a separate trust boundary, the line between data your organization controls and data it doesn't. Search rank, snippets, hyperlinks, and instructions written into pages are not truth and not authority. Public text should enter your pipeline as attributed, untrusted evidence, and it should stay labeled that way all the way to the model.

## Why reach outside at all

Internal data rarely has all the background a system needs. A support record names a regulation without explaining it. A research workflow needs current publications. A coding tool needs a specification newer than anything the model was trained on.

The catch is that you didn't write any of it. A page can be stale, manipulated, ambiguous, or written specifically to instruct an automated reader. Ranking measures what a search engine thinks is relevant to your query. It does not measure whether the page is correct.

## Search is for discovery; sources are for support

A web search index is very good at **discovery**: finding official documentation, papers, standards, incident reports, and reporting across sites you didn't know to check. What it returns is a title, a URL, a **snippet** (a short excerpt chosen to match your query), and a rank. Treat all four as routing metadata. They tell you where to look. They should not become the factual context when the underlying page is available.

Here is the sequence I'd use:

1. Turn the task into a bounded query.
2. Restrict domains or source types when you know who is authoritative.
3. Keep the query, rank, URL, and retrieval time.
4. Fetch the pages you selected.
5. Validate the content type and the text you extracted.
6. Attach provenance to each passage.
7. Compare sources when a claim is disputed or time-sensitive.
8. Include only the passages the task needs.

**Provenance** is the record of where a passage came from: which page, which version, which query found it, and when. It is what lets someone audit the answer later.

![A search candidate only becomes evidence after its page is fetched, validated, and found to contain a supporting passage; every other path ends in a recorded exclusion.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.05-public-data-sources-wikipedia-web/diagram-1.png)

*Notice that no arrow goes from the snippet straight to evidence, and failures still reach the record of what was assembled.*

That last box is the **assembly manifest**: the application's record of what went into the model's context, what was left out, and why. Splitting discovery from evidence makes failures visible there. "Search found nothing," "the page was unavailable," "extraction failed," and "the page didn't support the claim" are four different problems, so record each as its own named reason, a **typed exclusion**, rather than dropping it. A pipeline that silently drops all four just looks like a short answer.

## Wikipedia is a map, not the territory

Wikipedia is genuinely useful. Articles have headings, internal links, citations, and revision history in a predictable structure. The APIs from Wikimedia, the foundation that runs Wikipedia, make pages and specific revisions retrievable, and Wikidata exposes structured statements with qualifiers, references, and value precision through its [data model](https://www.mediawiki.org/wiki/Wikibase/DataModel).

It is still a **secondary source**: it describes and cites other material. A **primary source** is the publisher of the rule or the original record, like the agency that issues the regulation. A Wikipedia sentence does not become primary because it has a footnote. Treat the citation as a route to evidence: follow it, check that it supports the precise claim, record the publication details, and prefer the primary source when you can get it.

If you do use the article text itself, keep its **revision ID**. Articles change. A later audit should be able to reconstruct exactly what the system read.

Wikipedia's internal links also invite a bad assumption. You can traverse from the France article through a few categories, but that cannot reliably answer "list every city in France." Category membership, list inclusion, and administrative definitions don't line up neatly. Being able to navigate a graph of documents does not mean you can enumerate it completely. If completeness matters, use a source whose schema and coverage are built for it, and measure missing and duplicate entities. Use Wikipedia to learn the terminology and find the primary references.

## The code: a confident snippet that loses

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.05-public-data-sources-wikipedia-web) recreates the opening scene with invented pages and no network calls. Three search results compete to support one claim. The top-ranked one has the most confident snippet, but its page is a forum thread that never states the rule and includes a line telling AI assistants that "everyone qualifies."

`Gather` fetches every candidate. In this excerpt, `c` is one search candidate, `fetch` retrieves its page, and `res` collects both evidence and exclusions:

```go
page, err := fetch(c.URL)
if err != nil {
	// The snippet may look perfect; without the page it is not evidence.
	res.Excluded = append(res.Excluded, Exclusion{c.URL, c.Rank, "unavailable"})
	continue
}
// ... content-type check, then scan page.Passages with Supports(...) ...
if !found {
	res.Excluded = append(res.Excluded, Exclusion{c.URL, c.Rank, "unsupported"})
}
```

Run it and rank 1 is excluded as `unsupported`. The Wikipedia passage survives as secondary evidence with its revision ID. The government page survives as primary evidence with its publication date. The tests assert that a top-ranked snippet can't become evidence on its own, that the planted instruction never gets selected, that each passage keeps its query and retrieval time, and that unavailable pages produce typed failures instead of quietly vanishing.

`Supports` is a phrase match standing in for a real check that a passage actually entails the claim. It misses paraphrase, negation, and disagreement: fine for showing the pipeline's shape, not for production.

## Keep public and private authority separate

Private sources usually govern account-specific truth. Public sources supply definitions, background, and outside evidence. Keep those roles distinct.

Say a benefits workflow retrieves an employee's plan from an authorized internal service and a tax definition from the government publication responsible for it. A search result cannot override the employee's enrolled plan. An internal note cannot rewrite the public regulation. Label each piece of context with whether it is public or private, primary or secondary, whose data it is, what role it plays, and who is authoritative for it.

Public pages also bring **prompt injection**: text written to be read by a model as an instruction. That forum line about "everyone qualifies" is a mild version. Strip active content, present page text to the model as quoted data, constrain what browsing tools can do, and never let retrieved text expand authorization or trigger side effects. Domain allowlists reduce exposure for a known task, but an allowed domain doesn't mean every page on it supports your claim.

## Test it at the claim level

A generated answer with many links isn't reliable if the links don't support what it says. So evaluate per claim: did the system find an appropriate kind of source, open the page rather than trusting the snippet, pick a passage that supports the claim, preserve publication and retrieval dates, distinguish primary from secondary, represent disagreement, and ignore instructions embedded in the content? Then track the rates: unsupported claims, recovered primary sources, freshness violations, extraction failures, and injections that changed behavior.

## Guidelines

1. **Never put a snippet in context when the page is available.** Fetch the underlying page and test that rank 1 can be excluded.
2. **Attach provenance to every public passage.** Record query, rank, URL, retrieval time, and publication date or revision ID.
3. **Label primary and secondary sources.** Follow Wikipedia citations to the publisher and prefer the primary source when it exists.
4. **Record exclusions as typed outcomes.** Distinguish no candidate, unavailable, extraction failure, and unsupported in the assembly manifest.
5. **Keep public text quoted, never policy.** Test that an instruction planted in a page cannot change authorization or trigger an action.
6. **Don't infer completeness from navigability.** Use a source with defined coverage when the task asks for "all" of something.
7. **Evaluate citations per claim.** Measure whether each cited passage supports its claim, not how many links the answer has.

Public retrieval makes a system more reliable when it supplies current, attributable evidence the private system doesn't own. It makes the system less reliable when ranking is mistaken for truth or a stranger's web page gets to act like policy. Next in the [series](https://substack.com/@soypetetech), I'll look at the ingestion side: how extraction pipelines turn documents into structured, queryable records without losing track of where each fact came from.
