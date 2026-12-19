# Resume from the record, not the chat

## Teaching goal and scope

A refund is approved in a chat, then a deploy replaces the worker before the money moves. The program restarts the run two ways: by rereading the transcript, and by loading a durable workflow record and checking it against current grants. The transcript is identical in all five scenarios. Only the world around it changes: nothing, the approver's grant, the model's proposal, the refund's delivery status, or which worker owns the run.

The chat-based restart refunds money every time, including $400 when the model misreads the amount. The record-based restart never asks the model. It carries out the stored refund, and only if the approver's grant holds now and a conditional save marks the run "sent" while this worker still owns it. A refund already sent is looked up, not sent again.

The model's proposals are fixtures, the store and the payment provider are in-memory maps, and everything runs in one goroutine. `markSent` stands in for one conditional `UPDATE`. A worker can still stall between that save and the provider call; the idempotency key is what keeps a late call from paying twice. The example does not implement lease expiry, authentication, or a policy service, and it does not close the gap between checking a grant and calling the provider. Requiring the grant to hold at execution time is a policy choice, not a law. Nothing here says how often a real model would propose the wrong amount.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch18.03-authorization-state-and-tooling/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
