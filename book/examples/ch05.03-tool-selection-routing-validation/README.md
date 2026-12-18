# Routing without repeating committed effects

## Teaching goal and scope

The fake service demonstrates a stable operation key through a lost response; notification retries cannot re-enter transfer execution. State is in memory. Authentication, durable checkpoints, real payment APIs, and crash-atomic recovery are outside this example.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch05.03-tool-selection-routing-validation/post.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
