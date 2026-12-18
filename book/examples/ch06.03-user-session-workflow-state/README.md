# State lifetimes and checkpoint conflicts

## Teaching goal and scope

Separate records show that session expiration need not erase a workflow receipt. Tests reject stale workers, changed report versions, missing receipts, and reopening terminal state. A mutex makes the in-process check/update atomic. The store is NOT durable and does not implement authentication, real submission, or crash recovery.

All data is invented.

## Run and validate

From this directory:

```sh
go run main.go
go test ./...
go vet ./...
gofmt -l *.go
```

Go standard library only; the `go.mod` declares no dependencies.

[Companion post](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch06.03-user-session-workflow-state/post.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
