# A release gate that a better average cannot talk past

## Teaching goal and scope

A candidate system and a baseline run the same versioned eval cases, several trials each. Every trial records five checkpoints in diagnostic order: lexical (right, authoritative, authorized sources), semantic (meaning preserved), pragmatic (response or operation permitted and valid), model (answer quality against the rubric), and outcome (the result actually happened). `Decide` applies a policy written before the run:

- too few repeated trials → `investigate` (variation is not characterized);
- any candidate failure at a hard-constraint checkpoint → `reject`, naming the case and slice;
- paired outcome wins minus losses below the predefined margin → `reject`;
- otherwise → `release`.

The fixture is invented. The candidate's model-checkpoint pass rate rises from 0.40 to 1.00, and the gate still rejects it because one security case answered from a source the user was not authorized to see. The tests prove that, plus the release path, the margin, the trial minimum, and that an earlier-boundary failure invalidates a later "pass".

Out of scope: statistics beyond counts (confidence intervals, effect sizes), LLM-judge calibration, real model calls, and production rollout. The checkpoint results are given, not computed.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch17.01-evals-and-benchmarks/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
