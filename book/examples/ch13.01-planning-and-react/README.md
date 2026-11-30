# Planning and ReAct: the model proposes, the harness decides

Companion code for the Substack post *Your Agent Is a Workflow in a Trench Coat*
(module `ch13.01-planning-and-react`).

A ReAct loop alternates a model proposal, an action, and an observation. Here the
"model" is a scripted list of proposals, so the run is deterministic. Each proposal
is a typed struct (`Proposal`), and the harness (`Harness.Handle`) checks it before
any tool runs:

1. step budget (bounds the loop),
2. plan version (a proposal against an old plan is stale),
3. tool allowlist,
4. the step exists and that tool is the one that performs it,
5. idempotency key (a retry replays the recorded observation instead of re-executing),
6. dependencies are complete,
7. required approvals are granted.

Only then does a trusted tool execute. The harness records a typed `Observation`,
marks the step complete, and attaches the observation as evidence in the plan.

The plan itself (`ContractPlan`) is versioned state stored outside the model context:
retrieval is complete, comparison is ready, and publishing depends on the comparison
and a human approval. The model's `Rationale` is logged and never used to authorize.

## Run

```sh
go run .
go test ./...
```

Expected output of `go run .`:

```text
refused publish/publish_summary: dependency not complete: compare
recorded obs-1 for compare
replayed obs-1 for compare (no new execution)
refused publish/publish_summary: required approval missing: human-approval
refused compare/diff_docs: proposal targets a stale plan version
refused publish/delete_contract: tool not in allowlist
recorded obs-2 for publish
tool executions=2 published=1
```

The tests prove the post's claims: a confident rationale does not get a side effect
past a missing dependency or approval; a retry does not execute twice; stale,
unknown, and mismatched proposals never execute; and the budget stops a loop that
keeps proposing the same refused action.

## Limits

No real model, no policy engine, no persistence. The plan lives in memory, and
approvals are a map. The point is the order of the checks and where they live:
outside the model, in code you can test.
