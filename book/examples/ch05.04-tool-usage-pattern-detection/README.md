# Sequence measures with honest denominators

## Teaching goal and scope

Synthetic executed-call events are grouped within runs and contract versions. Tests protect run boundaries, ordering, incomplete-run exclusion, and zero-call denominators. This is not an evaluation of real tool behavior or a causal experiment.

All data is invented.

## Run and validate

From this directory:

```sh
python3 example.py
python3 -m unittest -v
python3 -m py_compile example.py test_example.py
```

Python 3 standard library only; SQLite is included with normal Python installations. No packages or credentials are required.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch05.04-tool-usage-pattern-detection/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
