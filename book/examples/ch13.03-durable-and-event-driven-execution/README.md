# Durable reply workflow: crash windows, duplicates, and ordering

## Teaching goal and scope

A reply worker checkpoints intent and an idempotency key before it sends, marks the send as dispatched, and commits the outcome and the conversation version together. Tests crash the worker before dispatch, after the provider accepted the email, and after the commit, then redeliver the event to a fresh worker: each case sends exactly one email. Other tests cover duplicate delivery, an older message arriving after a newer one in the same conversation, independent conversations, a stale-version commit, and a replay that rebuilds state from the log without a mailer. One test shows the failure the post opens with: restart with no checkpoint and the email goes out twice.

`Store` is in memory and stands in for a database that outlives each `Worker`. `Mailer` is a fake provider that can report whether it accepted an idempotency key. Real transactions, queues, outboxes, and provider APIs are outside this example. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch13.03-durable-and-event-driven-execution/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
