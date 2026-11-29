# Routing without repeating committed effects

## Teaching goal and scope

The fake service demonstrates a stable operation key through a lost response; notification retries cannot re-enter transfer execution. State is in memory. Authentication, durable checkpoints, real payment APIs, and crash-atomic recovery are outside this example.

All data is invented.

## Run and validate

From this directory:

```sh
go run main.go
GO111MODULE=off go test ./...
GO111MODULE=off go vet ./...
gofmt -l *.go
```

Go standard library only. No application or package-manager initialization is required; `GO111MODULE=off` runs this isolated example without a go.mod file.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch05.03-tool-selection-routing-validation/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
