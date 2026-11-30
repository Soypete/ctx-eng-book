---
title: Cited Is Not the Same as Traceable
module: ch10.05-provenance-coverage-metrics
scheduled: 2027-02-12
mood: confused
---

A customer asks you to delete their account record. Easy: you delete the row. Then someone asks the harder question: which cached summaries and generated answers were built from that row? Every one of them has a citation. None of them can tell you.

This is an invented scenario, but the gap is real. "Has a source" is the check most teams run on the material they feed a model, and it passes almost everything. A URL, a document title, the word "billing" in a metadata field. It feels like traceability. It isn't.

This is post 49 in my [context engineering series](https://substack.com/@soypetetech). Last time I argued that being allowed to read a user's data doesn't license every use of it, and that anything you derive from it, like a summary or a preference, needs a record of where it came from. This post is about checking whether that record actually survived.

## A citation is a pointer, not a lineage

Some vocabulary first. A **context item** is one piece of material the application puts in front of the model for a task: a database row, an API response, a passage from a document, a path through a knowledge graph, or something derived from those, like a summary. **Provenance** is the record of where an item came from and what happened to it on the way. **Lineage** is the chain of those records, back to the original source.

Here is why "has a citation" breaks. Different item types need different evidence before you can audit them, replay them (rerun an old request exactly as it ran), correct them, or delete them.

- A database row needs a stable record key and the snapshot or version you read, not a URL.
- A document passage needs the revision and a locator for the passage. A citation to the whole document can hide many unsupported claims.
- A graph path needs the dataset version and the sources that asserted each relationship.
- A derived summary needs its parent IDs, the version of the transformation that produced it, the policy decision that allowed it, and a lifecycle rule (for example, "delete when the parent is deleted").

That last one is the deletion problem from the opening. The summary pointed at "billing." It didn't record which row, which snapshot, or that it should die with its parent.

So the fix is a **provenance contract**: for each item type, the list of lineage fields it must carry. Write it down. Don't add fields to look rigorous. An authoritative record doesn't need a confidence score. Confidence belongs on items that actually represent uncertainty, like an extracted fact or a model inference.

Keep governance fields like owner, purpose, and authorization decision next to lineage, but don't merge them into it. "Where did this come from?" and "were we allowed to use it?" are different questions with different owners.

## Measure by item and by field

Once you have contracts, coverage is arithmetic:

```text
item provenance coverage = conforming included items / included items
field coverage(f)        = included items with field f / items that require f
```

Always report the numerator and denominator, the item type, the contract version, and the task. Not one blended percentage. A single average can look healthy while every graph path is missing its assertion sources, because the passages and records around them are complete.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.05-provenance-coverage-metrics) runs both checks over six invented items. The naive "has a citation" check passes six out of six. The contract check passes two. Field coverage tells you exactly where to look:

```text
naive "has a citation": 6/6
item provenance coverage: 2/6
  derived.policy_decision        0/1
  graph_path.assertion_sources   0/2
  passage.published_at           1/2
```

That `0/2` is the line I care about. No blended score would have pointed me at the code that fetches graph paths.

## Check before inclusion, decide by consequence

Coverage dashboards are useful, but by the time a gap shows up there, the model already saw the item. The better place to check is assembly: the step where the application picks items and builds the model's input. Validate each item against its contract there, and record the result in the **assembly manifest**, the log of what went into this request and why.

What you do with a nonconforming item should depend on what it's for. I call that the item's **role**: background, evidence the answer will cite, or input to an action. A missing publication date on optional background text lowers quality. A summary that's about to drive an action with no policy decision on record is a governance incident. Same metric, very different consequences.

![A candidate item is checked against its type's provenance contract, then included, degraded, excluded, or blocked; every outcome feeds the coverage numbers that decide a release.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.05-provenance-coverage-metrics/diagram-1.png)

*Notice that excluded and blocked items still feed the coverage numbers. A gap you dropped silently is a gap you can't fix.*

A **gate** is a check that decides what happens next. At assembly time it decides what happens to one item. In the example, that gate is a small switch on the item's role:

```go
// Gate picks an outcome by consequence, not by a single threshold.
func Gate(it Item) Outcome {
	if len(Missing(it)) == 0 {
		return Include
	}
	switch it.Role {
	case "background":
		return Degrade // usable, but labeled
	case "action":
		return Block // an action with no lineage is an incident
	default:
		return Exclude // evidence the answer can't cite
	}
}
```

The tests assert that every sample item looks cited while only two conform, that graph paths score `0/2` on assertion sources, that a record with no confidence score still conforms, and that the action-bearing summary is blocked while undated background text is only degraded.

Track the results by **adapter** (the code that fetches from one source) and by transformation version. When someone changes an adapter or a summarizer and a field quietly stops flowing through, that breakdown is where you'll see it. Then add a **release gate**: a deploy fails when the per-type numbers regress.

One more thing: protect the provenance itself. Source names, query fingerprints, graph paths, and policy attributes can be sensitive. An audit trail that leaks is its own incident.

## What this metric does not tell you

Provenance coverage tells you whether you can trace an item. It doesn't tell you the source is true, the interpretation is right, the access was authorized, the item was relevant, or the final answer is correct. A perfectly traceable item can still be wrong.

The closest thing to "is the answer supported?" is a separate metric: **claim-support coverage**, the share of claims in a generated answer that need outside support and have a valid evidence path to it. That takes splitting the answer into claims and having someone review whether the evidence actually supports each one. Links alone don't count. An answer can cite a passage that says something else.

Keep these metrics separate. The moment provenance coverage becomes a proxy for "the answer is right," it stops being useful for the thing it's good at.

## Test the ways lineage breaks

Write tests for the failures you expect, not just a happy-path count:

- a passage that lost its offsets during chunking;
- a graph path pointing at a stale dataset version;
- a summary with several parents, where one parent is later deleted;
- a redacted audit view that still has to show lineage;
- a replay of an old request against the source and transformation versions it originally used;
- a cited claim whose source doesn't actually support it.

For each, measure conformance, lineage breaks, replay success, claim support, and whether deletion reached every derived item.

## Guidelines

1. **Write a provenance contract per item type.** A row, a passage, a graph path, and a summary each list their own required lineage fields.
2. **Stop counting "has a citation" as coverage.** Report item coverage and field coverage, with numerator and denominator, per type and version.
3. **Don't require confidence everywhere.** Require it only on items that represent uncertainty.
4. **Validate before inclusion and record the outcome in the assembly manifest.** Excluded and blocked items still count.
5. **Alert by consequence.** Degrade optional background; block any action whose lineage or policy decision is missing.
6. **Measure claim support separately,** with reviewed evidence paths, and never report provenance coverage as answer correctness.
7. **Test deletion propagation.** Delete a parent and assert that every derived item goes with it.

Provenance coverage makes traceability something you can measure and gate on. That's all it does, and that's enough. Next in the [series](https://substack.com/@soypetetech), I'll move from what an **agent** (a model that calls tools in a loop) can trace to what it's allowed to do: authorization as the boundary on who may use which information, or take which action, for what purpose and for how long.
