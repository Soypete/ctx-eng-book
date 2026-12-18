# Guardrails for extraction validation

## Teaching goal and scope

Extracted graph statements are proposals. This example runs each proposal through six named gates (structural, semantic, source, identity, authority, promotion) and keeps a decision record with every gate's result. The tests show that:

- a well-formed, high-confidence but negated claim is rejected at the source gate;
- a span the source never contained is rejected;
- an unknown predicate or wrong endpoint type is rejected before evidence is checked;
- an endpoint that resolves only in another tenant is rejected, and an ambiguous one goes to review;
- a support ticket cannot support an access-granting relation, and even an authoritative access log routes that relation to review;
- the extractor's confidence never changes a decision.

The negation check is a keyword list, which is deliberately crude: it stands in for a real entailment check and will miss paraphrased negation. Persistence, ontology reasoning, conflict/supersession handling, and calibration are outside this example.

All data is invented. No model is called.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.09-guardrails-for-extraction-validation/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
