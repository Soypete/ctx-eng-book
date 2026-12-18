# Diagnosing a context trace boundary by boundary

## Teaching goal and scope

An invented support run retrieves the current refund policy, then drops it at
context assembly because of the token budget. `Diagnose` walks the trace in
pipeline order (authorize, retrieve, transform, assemble, validate) and reports
the first boundary the required source failed to cross. An unsampled run
returns "unknown" rather than "did not happen."

Spans record `id@version#hash` references, not document bodies; a test checks
that no attribute carries source text.

This is a teaching model of a trace, not an OpenTelemetry integration. There is
no model call, no span timing, no context propagation, and no span links.

All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch16.01-tracing-context-assembly/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
