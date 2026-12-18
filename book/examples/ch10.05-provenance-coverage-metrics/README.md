# ch10.05 Provenance Coverage Metrics

Companion code for the Substack post "Cited Is Not the Same as Traceable."

The example checks invented context items against a **provenance contract** per
item type (database record, API result, document passage, graph path, derived
artifact) and reports:

- the naive "has some citation" rate (every sample item passes it);
- item provenance coverage = conforming items / included items, overall and by type;
- field coverage per `type.field`, with numerator and denominator;
- an assembly outcome per item chosen by consequence: include, include-degraded
  (optional background), exclude (evidence), or block-for-review (an action).

Confidence is not a required field: an authoritative record does not need an
invented score.

What it does not measure: whether a source is true, whether an answer's claims are
supported by their evidence, or whether access was authorized. Claim-support
coverage needs claim segmentation and reviewed entailment, which this example
does not attempt.

## Run

```sh
go test ./...
go run .
```

The tests assert that every item looks cited while only 2 of 6 conform, that
`graph_path.assertion_sources` is 0/2 while passages carry their document IDs,
that a record without a confidence score conforms, and that the gate blocks an
action-bearing summary missing its policy decision but only degrades background
text missing a publication date.
