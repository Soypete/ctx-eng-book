---
title: Cited Is Not the Same as Traceable
subtitle: Measure the lineage each context item needs before a citation convinces you the job is done.
module: ch10.05-provenance-coverage-metrics
mood: confused
scheduled: 2027-02-12
---

A customer asks you to delete their account record. You delete the row, then someone asks which cached summaries were built from it. Every summary has a citation; none identifies the row you just deleted.

This is an invented scenario. But it gets at the problem with treating “has a source” as proof that you can trace something. A URL, a document title, or “billing” in a metadata field can pass that check. Good luck using “billing” to find the summaries you need to delete.

Last time, I argued that access is not permission for every use: derived records need to remember what they came from. This post asks whether that evidence actually survives context assembly. My argument is simple: define what traceability requires for each kind of material, then measure whether those fields survived. A citation is a pointer, not a lineage.

## Give the check something to check

A **context item** is one piece of material an application puts in front of a model: a database row, a document passage, or a summary, for example. **Provenance** records where that item came from and what happened to it. **Lineage** connects those records back to the original sources.

Different items need different evidence:

- A database record needs its source product, stable record key, snapshot or version, and effective time.
- A document passage needs the document revision, a passage locator, and publication or effective time.
- A graph path—a sequence of relationships between entities—needs identifiers, the path, the dataset version, and the sources asserting those relationships.
- A derived summary needs parent IDs, a transformation version, the policy decision that allowed it, and a lifecycle rule describing how it is retained or removed.

A **provenance contract** is the required field list for one item type. In the [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.05-provenance-coverage-metrics), those contracts are a map from type names to field names. The summary contract is concrete:

| Required field | Question it must answer |
| --- | --- |
| `parent_ids` | Which items produced this summary? |
| `transform_version` | Which version of the transformation produced it? |
| `policy_decision` | Which decision allowed the derivation? |
| `lifecycle` | What happens when it expires or a parent is deleted? |

Here is the example's check against that map. `Item` holds the type and its metadata fields; `Contracts` holds the required lists.

```go
// Missing returns the required fields the item lacks. An item whose type has
// no contract is reported as missing the contract itself.
func Missing(it Item) []string {
	req, ok := Contracts[it.Type]
	if !ok {
		return []string{"contract"}
	}
	var out []string
	for _, f := range req {
		if it.Fields[f] == "" {
			out = append(out, f)
		}
	}
	return out
}
```

This checks presence, not validity. A populated version field still needs to identify the source version actually used. Likewise, writing a policy decision into metadata does not prove that decision was correct.

Keep governance evidence such as owner, purpose, and authorization decision distinguishable from data lineage, even when the contract requires both. And don't invent a confidence score for an authoritative record. Confidence belongs on items that represent uncertainty, such as an extracted fact or model inference.

## Name the denominator

For the items actually included in the model's input, measure:

```text
item provenance coverage = conforming included items / included items
field coverage(f) = included items with required field f / included items requiring f
```

Report the numerator, denominator, item type, policy version, and task class. I also want to know which contract was applied. One blended percentage can hide an entire item type whose lineage is broken.

The Go example runs a naive citation check and the contract check over an invented sample. Its selected output is:

```text
naive "has a citation": 6/6
item provenance coverage: 2/6
  derived.policy_decision        0/1
  graph_path.assertion_sources   0/2
  passage.published_at           1/2
```

That `0/2` tells me to inspect the code that fetches graph paths. “Some items lack provenance” doesn't give me nearly as useful a starting point.

There is a denominator trap here: the example measures the entire sample **before** applying its inclusion decisions. Its `2/6` describes that supplied sample, not the filtered model input. To measure included-item coverage in your application, pass only included items to the measurement function. Included background with missing fields still counts as nonconforming.

Keep excluded and blocked candidates in a separate outcome record. They do not belong in the included-item denominator. Otherwise, you either mislabel the metric or let improved filtering hide a broken source.

## Put the check where context is assembled

**Assembly** is the application step that selects items and builds the model's input. Validate each candidate there. Record its missing fields and disposition in an **assembly manifest**, a record of what the request included, excluded, or sent for review and why.

An item's **role** describes its intended use: optional background, evidence for an answer, or input to an action. A **gate** uses the check to decide what may proceed. Missing a publication date on background can justify including it with a degraded label. Missing source or policy evidence for an action calls for blocking it for review.

Here is a compact manifest view using the example's items and outcomes:

| Item | Intended role | Missing field | Outcome |
| --- | --- | --- | --- |
| `faq#intro` | Background | `published_at` | Include, labeled degraded |
| `acct-42->owner` | Evidence | `assertion_sources` | Exclude |
| `summary-acct-42` | Action | `policy_decision` | Block for review |

A **release gate** applies evaluation results to a deployment decision. The diagram connects the item decisions to that reporting step:

![Candidates pass through type-specific provenance checks; inclusion, degradation, exclusion, and review outcomes feed reporting and a release gate.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.05-provenance-coverage-metrics/diagram-1.png)

*Read the shared reporting box as included-item coverage alongside candidate outcomes, with separate denominators.*

The sample gate demonstrates consequences, not complete action authorization. It assumes the role is already known, and its default branch excludes a nonconforming item with an unrecognized role. That is not proof that unknown roles are handled safely. Nor does a background label establish that an item is suitable for a later action. Before executing, the application still needs the source-version and policy evidence that action requires.

Excluding evidence also leaves an application decision: what to return when no usable evidence remains. The coverage check cannot choose that response or establish support for an answer produced anyway.

Track regressions by **adapter**, the code that fetches from a source, and by transformation version. For release evaluation, retain the retrieval context, keep one row per case and metric, and fingerprint the case set—record an identifier for the exact cases evaluated. Compare like cases under declared requirements. There is no universal numeric release threshold; consequence determines the gate.

Protect the manifest too. Source names, relationship paths, and policy attributes can themselves be sensitive.

## Finish the deletion story

Back to the account row. Parent IDs give you the relationship needed to find summaries derived from it; the lifecycle rule tells you what should happen to those summaries. For a summary with several parents, deleting one parent must exercise that rule. Merely storing `delete-with-parent` does not perform the deletion.

Test that propagation. Also test lost passage locators, stale graph versions, and audit views that redact sensitive metadata while preserving usable lineage. Test **replay** by reconstructing the recorded inputs and source and transformation versions; don't promise identical sampled model output.

Those tests go beyond the excerpt's nonempty-field check. They ask whether the recorded lineage can actually do the work the opening ticket requires.

One boundary matters just as much: provenance coverage does not measure truth, interpretation, authorization correctness, relevance, or final-answer correctness. **Claim-support coverage** separately measures claims with a valid evidence path divided by claims requiring external support. Split the answer into claims and review whether each source supports its claim. Include the failure where a citation exists but the source says something else. Links alone don't count.

## Guidelines

1. **Declare required fields per item type.** Require confidence only when the item represents uncertainty.
2. **Report included-item coverage by type, policy version, and task.** Preserve numerators and denominators; record which contract was checked.
3. **Validate before inclusion and retain candidate outcomes.** Keep excluded and blocked items outside the included-item denominator.
4. **Gate by consequence.** Label degraded background and block actions missing required source or policy evidence.
5. **Compare release evaluations on an identified case set.** Retain retrieval context and inspect regressions by adapter and transformation version.
6. **Test lineage operations.** Exercise deletion propagation, stale versions, redacted audit views, and input replay.
7. **Measure claim support separately.** Review whether the evidence supports each claim that needs it.

I want provenance coverage to answer a specific question: did the evidence needed to trace this item survive? That's useful enough without turning it into a correctness score. Next in my [context engineering series](https://substack.com/@soypetetech), I'll move from tracing data to limiting authority: giving an agent—a model that calls tools in a loop—only the capabilities its current task requires.
