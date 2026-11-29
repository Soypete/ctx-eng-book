# Stale candidates cannot override current state

## Teaching goal and scope

SQLite fixtures separate source records from an exact-topic candidate index. Tests cover correction, lag, reindexing, revocation, deletion, and rebuild. Scope is trusted input and allowed is a policy fixture. There is no semantic ranking, distributed consistency guarantee, or model call. Tombstones suppress reads; this does not implement physical erasure.

All data is invented.

## Run and validate

From this directory:

```sh
python3 example.py
python3 -m unittest -v
python3 -m py_compile example.py test_example.py
```

Python 3 standard library only; SQLite is included with normal Python installations. No packages or credentials are required.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch06.02-persistent-state-and-retrieval/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
