# Preserve empty, denied, and failed outcomes

## Teaching goal and scope

Fake adapters distinguish empty success, denial, timeout, and other errors. Required-source failure stops; optional-source failure yields a limited-answer decision. Tests cover safe error handling and decision precedence. Adapters do not implement authentication, actual deadlines, freshness, or remote queries.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch07.01-sources-of-context/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
