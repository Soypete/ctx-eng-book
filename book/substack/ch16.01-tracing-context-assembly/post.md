---
title: Trace the Pipeline, Not the Model's Mind
subtitle: Record where evidence enters, changes, and disappears so you can diagnose the system that builds the model's input.
module: ch16.01-tracing-context-assembly
mood: confused
scheduled: 2027-04-14
---

A customer asks a support assistant whether their annual plan qualifies for a refund. The assistant answers from an outdated policy. The incident channel fills up with one question: why did the model ignore the new policy?

In this invented failure, the application retrieved the current policy, then excluded it while fitting the input into its **token budget**, the cap on how much text it sends the model. The model never saw it. I would like us to debug that decision before we interrogate the autocomplete.

**Context** is everything the application puts in front of the model for a request: instructions, retrieved documents, user state, and tool results. **Context assembly** decides which of those pieces actually enter the input. Retrieval returning a document does not mean assembly admitted it.

Last time in this [series](https://substack.com/@soypetetech), I argued that before you fine-tune or swap a model, you should make the task observable: which evidence was available, which was used, and where the run went wrong. A trace is the instrument that does that observing.

My argument is simple: a trace cannot tell you why a model chose its words. It can show which part of your pipeline blocked, changed, or dropped the evidence the answer needed. That's a question you can act on.

## Follow the evidence across boundaries

A **run** is one request handled end to end. A **trace** records that run through **spans**: named operations with start and end times, status, and attributes describing the work. Spans can nest, with a run span as the parent and operations such as retrieval as children.

I want that record to answer three questions at each boundary: which source and version was used, what changed its meaning or representation, and which actor, purpose, and permissions governed the decision. The authoritative source is the source that governs this task, not simply whichever document search returns first.

The crucial distinction is between **candidates**, the evidence retrieval returned, and **admitted context**, the evidence assembly actually included. Collapse those into one “retrieved documents” list and an investigator sees the policy beside the model call and concludes the model ignored it. The list never established that the policy reached the model.

![The run passes through authorization, retrieval, transformation, assembly, the model call, and validation; assembly excludes the refund policy for budget.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.01-tracing-context-assembly/diagram-1.png)

*Notice that the policy's exclusion is recorded at assembly, before the model call.*

“Budget” locates the exclusion, but it doesn't fully explain the selection. Ranking determines which evidence gets priority; budget selection determines what fits. Investigate both. The invented example records the budget exclusion without recording enough to explain why the policy lost priority. That's a limit of its evidence, not permission to invent a ranking cause.

## Put the record where the decision happens

Instrument the operations inside the request handler where trusted application code makes these decisions. A span around the whole model request cannot substitute for spans around authorization, retrieval, transformation, assembly, and validation.

Authorization records which sources were eligible for the actor and purpose. Retrieval records candidates and versions. Source records should expose provenance—where the evidence came from—along with authority, freshness, jurisdiction, and sensitivity references. If retrieval returns an old policy, investigate freshness at that boundary before blaming assembly.

Transformation records which schema, normalization, translation, or summarization version changed the representation. Assembly records admitted evidence and exclusions. The model span records both the model requested and the model actually served. Validation records whether the output satisfied the task and whether any proposed operation was allowed. If an operation executes, keep that effect distinct from the model's proposal and follow it through to the outcome.

[OpenTelemetry](https://opentelemetry.io/docs/specs/otel/) supplies the tracing APIs and data models for this plumbing. It doesn't define your evidence records or authorization decisions. Keep those records in durable systems of record and reference them from telemetry, using stable run identifiers and access-controlled record references to connect the investigation. The trace should help locate the evidence, not become its only home.

Version your application-specific attributes and record which schema your dashboards expect. OpenTelemetry's naming conventions are themselves versioned and vary in stability. Across process boundaries, propagate trace identity using a documented format such as [W3C Trace Context](https://www.w3.org/TR/trace-context/). For queued, retried, or parallel work that doesn't fit a parent-child relationship, use **span links**: pointers connecting causally related spans.

## Make the boundary check executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.01-tracing-context-assembly) is a small program that constructs the invented refund trace and diagnoses where the policy disappeared. It doesn't call a model or integrate OpenTelemetry. It isolates the debugging method.

Its document reference combines an ID, version, and hash in one string. The hash covers the document's `Body` bytes. That's an example convention, not a required tracing format. The example carries the same reference through transformation; it does not demonstrate tracking changed bytes. A real transformation needs a versioned record connecting the source to the resulting representation. Finding a source ID alone doesn't establish that its relevant meaning survived.

These are the example's actual span names and attributes. Attribute values are lists of strings; “policy reference” and “FAQ reference” below stand for the document references.

| Span | Attributes | What the invented run records |
|---|---|---|
| `authorize` | `eligible` | Policy and FAQ references |
| `retrieve` | `candidates` | FAQ and policy references |
| `transform` | `outputs`, `schema` | Both references and the transformation schema |
| `assemble` | `admitted`, `excluded` | FAQ admitted; policy reference followed by `:budget` excluded |
| `model` | `requested`, `served` | Requested and served model identifiers |
| `validate` | `checked_against` | FAQ reference only |

The program's `Diagnose` function checks those lists in pipeline order. Here is its boundary table, verbatim:

```go
// checks are the boundaries, in pipeline order, that a source must cross.
var checks = []struct{ span, attr, boundary string }{
	{"authorize", "eligible", "authorization: source not eligible for this actor and purpose"},
	{"retrieve", "candidates", "retrieval: source (or this version) not returned"},
	{"transform", "outputs", "transformation: source lost while normalizing or summarizing"},
	{"assemble", "admitted", "assembly: retrieved but not admitted to the model input"},
	{"validate", "checked_against", "validation: output never checked against the source"},
}
```

Run the full program with `go run .` from its directory. It reports `assembly: retrieved but not admitted to the model input`. Its tests also check that retrieving an older version produces a retrieval failure. That distinction matters: stale evidence and excluded evidence need different fixes.

If every boundary carries the reference, the next step is a **controlled replay**: an experiment using captured observations or an **evaluation fixture**, a stored test case with an expected result. A passing reference check doesn't prove the model could use the evidence or that the answer followed it. The trace supplies evidence for the experiment; it doesn't settle the diagnosis. A model call remains probabilistic, and its trace is not a faithful record of internal reasoning.

## Keep the evidence governed

Logging full prompts, document bodies, tool arguments, and outputs can create a second, weakly governed copy of production data. Prefer identifiers, versions, hashes, counts, classifications, and access-controlled references. Capture content only under an explicit policy covering redaction, encryption, retention, regional placement, access logging, and deletion propagation.

**Sampling** selects which traces to retain. Head sampling decides at the start and can drop a failure before its outcome is known. Tail sampling decides later and can retain failures, but needs buffering and a policy; it doesn't guarantee every failure survives. Metrics provide aggregate coverage while retained traces support diagnosis.

The example records retention with a `Sampled` flag and reports an unsampled run as “unknown.” No trace found is not evidence that nothing happened. I want that distinction in the incident report, too.

## Guidelines

1. **Separate candidates from admitted context.** Verify that excluded evidence has a recorded reason, and investigate ranking as well as budget selection.
2. **Check source versions and freshness.** Verify that an older version fails the retrieval check for the authoritative one.
3. **Record transformation versions and model identity.** Preserve the connection between source and representation, plus both requested and served model identifiers.
4. **Keep document bodies out of span attributes by default.** Test that telemetry holds references and require an explicit policy for content capture.
5. **Record sampling decisions.** Report missing evidence as unknown rather than treating an unretained run as clean.
6. **Debug boundaries in order.** Use controlled replay to test model behavior after checking the evidence path.

A trace makes the pipeline you own reconstructable. That's enough to turn “the model ignored the policy” into a specific boundary to investigate, without pretending you've read the model's mind. Next in my [context engineering series](https://substack.com/@soypetetech), I'll get into the lineage records that connect sources, transformations, and effects without copying sensitive content everywhere.
