# Personalization as governed retrieval

## Teaching goal and scope

The host builds a retrieval envelope (principal, actor, tenant, purpose, action,
resource type, request ID, policy version) from the authenticated session and the
task the application is running. The model's tool arguments contribute only the
resource type; a `user_id` the model supplies is dropped. The store adapter then
enforces tenant, subject, purpose, consent, supersession, and expiry before any fact
can become model context, and returns a decision record naming whose data was used,
for which purpose, under which policy version.

The tests cover a model-supplied user ID, the same user ID in another tenant, an
inferred fact limited to a different purpose, a superseded fact, consent withdrawn
between two retrievals, an expired fact, and the decision record.

Out of scope: real authentication, a policy service, multiple stores, caches,
indexes, and deletion. Everything is in memory. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch10.01-personalization-as-retrieval/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
