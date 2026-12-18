# The model proposes, the harness commits

## Teaching goal and scope

A research workflow (search, fetch, extract, synthesize) reduced to five operational
phases. The model's output is parsed as a proposal; `transition()` is the only code that
changes state. It fails closed on invalid transitions, refuses to restart terminal
phases, rejects stale writers with an optimistic version check, and refuses completion
unless trusted code has recorded verified evidence and an approval.

State is in memory. Persisting the transition with an outbox event in one transaction,
real tools, authorization, and model calls are outside this example. All data is invented.

## Run and validate

From this directory (Python 3.10+, standard library only):

```sh
python3 harness.py
python3 -m unittest -v
python3 -m py_compile harness.py test_harness.py
```

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch13.02-harnesses-and-state-machines/draft.md).
Links target the eventual repository location; this preparation does not commit or
publish artifacts.
