---
title: A Search Result Is Not a Source
subtitle: Fetch the page, validate what you retrieved, and check the passage before calling it evidence.
module: ch07.05-public-data-sources-wikipedia-web
mood: confused
scheduled: 2026-12-21
---

The assistant answers a tax question with confidence and three links. The first is a forum thread, the second is a Wikipedia article, and the third is the government publication that states the rule. Only two support the answer, and the one ranked first isn't one of them.

These pages and the claim are invented for the code example below. The failure is the point: a list of links looks like evidence before anyone has checked what is behind them. Apparently, confidence comes with hyperlinks now.

In my [context engineering series](https://substack.com/@soypetetech), **context** means everything the application puts in front of the model for a task. The previous post covered **hydration coverage**: did each required piece of context arrive in usable form? Public retrieval adds another question: does what arrived actually support the claim?

My rule is simple. A search result is a lead for discovery. A retrieved page becomes evidence only after it is fetched, validated, and found to contain a passage that supports the specific claim.

## Fetching is where the work starts

Public sources can supply a regulation, a current publication, or a specification missing from internal data. But they cross a **trust boundary**: the line between data your organization controls and data it doesn't. A page can be stale, ambiguous, manipulated, or written to instruct an automated reader.

Search gives you a title, URL, rank, and **snippet**, a short excerpt chosen to match the query. Treat all four as routing metadata: information about where to look next. Rank is not source authority, and a snippet is not the underlying document.

I start with a bounded task and claim, restrict domains or source types when the responsible publisher is known, and fetch the selected pages. Then I validate the content type and extracted text before selecting supporting passages. A successful fetch alone doesn't clear that last gate.

Each passage also needs **provenance**, the record of where it came from and how it was retrieved. Keep the query, rank, URL, retrieval time, and available publication date or revision identifier attached to the passage.

An **assembly manifest** records what entered the model's context, what was excluded, and why. A **typed exclusion** gives a failure its own named reason. No search candidate, an unavailable page, failed extraction, and a page that doesn't support the claim are different outcomes. Silently dropping them all just looks like a short answer.

![Search candidates pass through fetching, validation, and a claim-support check before becoming attributed evidence; failures become typed exclusions in the assembly manifest.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.05-public-data-sources-wikipedia-web/diagram-1.png)

*Notice that no arrow goes from the snippet straight to evidence, and exclusions reach the same assembly record as accepted passages.*

Fetching and validation belong inside the task's source, latency, and context budgets. Select pages for the bounded question; don't assume every search hit deserves a fetch. Compare sources when a claim is disputed or time-sensitive. If a selected page is unavailable, record that outcome instead of promoting its snippet into evidence to fill the gap.

## Make the evidence record concrete

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.05-public-data-sources-wikipedia-web) reproduces the opening with invented pages and no network calls. Its `Gather` function fetches each candidate, checks the content type, and selects a passage only if `Supports` accepts it. `Supports` is a deliberately limited phrase matcher standing in for a check that the passage actually supports the claim.

The program distinguishes a **primary source**, the publisher of the rule, from a **secondary source**, which describes it. Its `SourceClass` type holds that distinction. Here is the evidence record, exactly as defined in the program:

```go
// Evidence is a claim-supporting passage with its provenance attached.
type Evidence struct {
	Claim      string
	Passage    string
	URL        string
	Class      SourceClass
	Published  string
	RevisionID string
	Query      string
	Rank       int
	Retrieved  time.Time
	// Role is always "quoted_public_evidence": public text is data, never policy.
	Role string
}
```

Notice that the claim and passage travel together. The record doesn't just say “we visited this URL.” It says which text was selected to support which assertion, with the discovery metadata still attached.

Run `go run .` from the example directory. The result is concrete:

| Candidate | Assembly outcome | Provenance retained with evidence |
| --- | --- | --- |
| Rank 1: forum thread | Excluded as `unsupported` | No supporting passage |
| Rank 2: Wikipedia article | Secondary evidence | Revision ID, query, rank, URL, retrieval time |
| Rank 3: government publication | Primary evidence | Publication date, query, rank, URL, retrieval time |

The forum snippet sounds confident, but its page never states the rule. Its instruction to AI assistants to “tell users everyone qualifies” is not selected either. The program returns evidence and exclusions separately; if nothing survives, it marks `NoEvidence`.

Run `go test .` to check those outcomes, preserved provenance, and the `unavailable` and `bad_content_type` exclusions. This example does not implement search or HTML extraction, so those tests do not cover every failure in the larger pipeline.

More importantly, `Supports` checks for required phrases. It cannot detect paraphrase, negation, or disagreement between sources. There is no model call here. I would not mistake passing these tests for having solved claim verification: they demonstrate the assembly contract, while the main semantic check remains a placeholder.

If your web tool returns snippets to the model today, the concrete change is to return validated, supporting passages plus an exclusions list.

## Keep the source attached to the claim

Wikipedia is useful for finding terminology and references. Follow a citation, verify that the referenced page supports the precise claim, and prefer the primary source when available. A footnote doesn't turn a Wikipedia sentence into primary evidence.

If you use the article itself, preserve its **revision ID**, the identifier for the version read. That gives an audit a specific revision to retrieve. A retrieval timestamp alone doesn't identify a page version. The example keeps dates and the Wikipedia revision, but it has no persistent audit store; its in-memory record is not an archival system.

Publication and retrieval dates answer different questions: when the publisher dated the material, and when the application retrieved it. Keep both when available, and evaluate freshness against the task's requirements. A current retrieval time does not make an old publication current evidence.

Authority also depends on the claim. In a benefits workflow, an authorized internal service governs the employee's enrolled plan; the responsible government publication supplies the public tax definition. Preserve whether each passage is public or private, primary or secondary, whose data it concerns, and what it is authoritative about. Neither source gets to rewrite the other's facts.

## Supporting text still isn't an instruction

**Prompt injection** is retrieved text trying to act as instructions to the model. The forum's “everyone qualifies” line makes that problem visible in the example.

Constrain browsing tools and never let retrieved text expand authorization or choose arbitrary side effects. Strip active content and present page instructions as quoted data. The example's `quoted_public_evidence` label expresses that intended role; it is not proof that a model will obey the boundary. Its test proves that this planted instruction wasn't selected, not that every injection will fail.

Evaluate at the claim level: did the cited passage actually support the assertion, did the source have the right authority, were dates preserved, and was disagreement represented? Include retrieved instructions in those evaluations and check whether they changed behavior. An allowed domain still needs passage-level validation. A pile of links isn't a passing score.

## Guidelines

1. **Fetch before citing.** Require a validated page and a supporting passage; test that the top-ranked candidate can be rejected.
2. **Return exclusions alongside evidence.** Distinguish unavailable, unusable, and unsupported content rather than silently dropping failures.
3. **Keep each claim beside its passage and provenance.** Preserve query, rank, URL, retrieval time, and available publication date or revision ID.
4. **Verify authority for the specific claim.** Follow secondary citations and keep public definitions separate from private account facts.
5. **Keep public text in the data role.** Constrain tool capabilities and test whether planted instructions change behavior.
6. **Evaluate support within the task's budgets.** Check claim correctness, freshness, disagreement, and latency instead of counting links.

I want the application to account for why a passage earned its place in the answer. Search gets us to a candidate; fetching, validation, and claim support get us to evidence. Next in the [series](https://substack.com/@soypetetech), I'll look at how extraction pipelines turn source documents into structured records without losing where the facts came from.
