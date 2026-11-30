---
title: Trace the Pipeline, Not the Model's Mind
module: ch16.01-tracing-context-assembly
scheduled: 2027-04-14
mood: confused
---

A customer asks the support assistant whether their annual plan qualifies for a refund. The assistant answers from last quarter's rules. The refund policy changed a week ago, and the incident channel fills up with one question: why did the model ignore the policy?

It didn't. In this invented run, the new policy passed the permission check, was retrieved, and then got cut when the application trimmed the input to fit its token budget, the cap it sets on how much text one request may send the model. The model never saw it. "Why did the model do that?" was the wrong question, and no amount of staring at the answer would have fixed it.

This post is part of my [context engineering series](https://substack.com/@soypetetech). **Context** is everything the application puts in front of the model for one request: instructions, retrieved documents, user state, tool results. Last time I argued that, before you fine-tune or swap a model, you should make the task observable: show which evidence was available, which was used, and where the run went wrong. This post is about the instrument that does that observing.

My argument: a trace cannot tell you why a model chose its words. It can tell you which part of your pipeline dropped, changed, or blocked the thing the answer needed. That second question is the one you can act on.

## Ask the question a trace can answer

A **trace** is a structured record of one run (one request, handled end to end), made of **spans**: named operations with a start, an end, a status, and attributes. Spans nest. A run span is the parent; authorization, retrieval, and model calls are its children.

What a trace can't do is open the model. A model call is a probabilistic step; the span around it records what went in, what came out, and which model served it. It does not record a faithful internal reason. If you want to know whether the model *could* use the refund policy, that's an experiment, not a log lookup. I'll come back to that.

What a trace can do is answer operational questions at every boundary your software controls:

- Which source was used, at which version, and was it the authoritative one?
- How was its meaning changed on the way in: which schema, normalization, or summarization step touched it?
- Which purpose, actor, and permission governed the decision?

**Context assembly** is the step that decides what actually goes into the model's input, under a token budget. It's where my refund policy died. The useful distinction is between **candidates**, what retrieval returned, and **admitted** context, what assembly let through. If your trace logs one "retrieved documents" list, you can't tell those apart, and you'll blame the model for a decision your own code made.

![A run passes through authorize, retrieve, transform, assemble, model call, and validate; assembly excludes the refund policy for budget.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.01-tracing-context-assembly/diagram-1.png)

*Notice that the failure is recorded at assembly, before the model call, as an exclusion with a reason.*

## Record the decision where the decision is made

Instrument each boundary at the point trusted software makes the call, not after the fact:

- **Authorization** records which sources were eligible for this actor and purpose.
- **Retrieval** records candidates with their versions.
- **Transformation** records which schema, normalization, translation, or summarization version changed the representation.
- **Assembly** records what was admitted and what was excluded, with a reason.
- **The model span** records the model you requested and the model that actually served the request. Those are not always the same.
- **Validation** records whether the output satisfied the task and whether any proposed action was allowed.

Keep those as separate spans. A trace that collapses the source, its transformed version, the model's proposed answer, and the action that actually executed into one event is worse than no trace, because it looks like evidence.

Work doesn't always fit one call stack. A retry, a queued job, or a fan-out to three retrievers needs a **span link**, a pointer that says "this span is causally related to that one" without pretending it's a child. When the work crosses a process boundary, carry the trace identity with it using a documented format like the [W3C Trace Context Recommendation](https://www.w3.org/TR/trace-context/).

[OpenTelemetry](https://opentelemetry.io/docs/specs/otel/) is the standard way to do that plumbing: it defines spans, attributes, links, events, and propagation. Use it. But it's plumbing, not the category. It doesn't define what an admitted-context record is, which policy decision was made, or what counts as the authoritative source. Those are your domain records. Keep them in durable systems of record and link them from telemetry. OpenTelemetry's semantic conventions are versioned and vary in stability, so record which schema your dashboards expect.

## Walk the boundaries in order

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.01-tracing-context-assembly) builds the invented refund run as a slice of spans and asks one question of it: where did the required source stop? It doesn't call a model or use OpenTelemetry; it isolates the diagnosis. Each span stores references like `refund-policy@v7#303874d7` (an ID, a version, and a short content hash), A `Sampled` flag records whether the run's trace was kept at all (more on sampling below). `Diagnose` checks the boundaries in pipeline order:

```go
func Diagnose(t Trace, ref string) string {
	// An unsampled run has no spans; that is missing evidence, not a clean run.
	if !t.Sampled {
		return "unknown: run not sampled; no trace is not evidence of no event"
	}
	// checks lists authorize, retrieve, transform, assemble, validate in order.
	for _, c := range checks {
		if !t.has(c.span, c.attr, ref) {
			return c.boundary
		}
	}
	// Every boundary carried the source; only now is the model the suspect.
	return "all boundaries carried the source; replay with a fixture to test the model"
}
```

Run it and you get `assembly: retrieved but not admitted to the model input`. The tests drop the policy at each boundary in turn and check that the diagnosis moves with it. One test retrieves the old v6 policy instead of v7 and expects a retrieval failure, because the reference includes the version. Another checks that an unsampled run comes back "unknown."

That ordering is the debugging method. If an answer omits a relevant policy, ask in sequence: was the policy eligible for this person and purpose? Did retrieval return the right version? Did transformation preserve the meaning? Did assembly admit it? Did validation check the output against it? Each answer rules out a boundary. You're testing competing hypotheses, not hunting for a villain.

Only when every boundary carried the source does the model become the suspect, and even then the trace doesn't convict it. Run a **controlled replay**: feed the same captured inputs, or an evaluation fixture (a stored test case with a known right answer), to the model and see whether it uses the policy. The trace supplies the evidence for the experiment. The experiment supports the diagnosis.

## Don't put the database in the trace

The tempting fix is to log everything: full prompts, every retrieved document, tool arguments, user messages. Those often contain secrets or regulated data. Logging all of it creates a second, weakly governed copy of production in a system that wasn't built to protect it.

Record identifiers, versions, hashes, counts, and access-controlled references instead. The example's last test checks that no span attribute contains a document body. If you need content for an investigation, capture it under an explicit policy: redaction, encryption, retention, regional placement, access logging, and deletion that propagates.

Sampling changes what you can claim, too. **Head sampling** decides at the start of a run whether to keep it, so it can throw away a failure before anyone knows it failed. **Tail sampling** decides after the run finishes, which keeps failures but needs buffering and its own policy. Either way, record the sampling decision. "No trace found" is not "it didn't happen."

## Guidelines

1. **Record candidates and admitted context as separate spans.** Test that an excluded source appears with an exclusion reason.
2. **Reference sources by ID, version, and hash.** Assert that a stale version fails the check that the current one passes.
3. **Record the model requested and the model served.** Assert both attributes exist on every model span.
4. **Keep content out of span attributes by default.** Add a test that fails if a document body or credential appears in telemetry.
5. **Record the sampling decision on every run.** Report unsampled runs as unknown, never as clean.
6. **Debug boundaries in pipeline order before blaming the model.** Replay with a fixture before claiming the model ignored context.

A trace won't make a model transparent. It makes your pipeline reconstructable, which is the part you own and can fix. Next in the [series](https://substack.com/@soypetetech), I'll get specific about the lineage records behind those spans: what to record about sources, transformations, and effects so an investigator can reconstruct a failure without copying sensitive content.
