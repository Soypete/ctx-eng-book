# A preference survives a connection, then changes

## Teaching goal and scope

SQLite retains a scoped, versioned preference across a connection reopen. Tests cover supersession, stale-writer rejection, scope isolation, and local deletion. Trusted scope is a fixture, not authentication. Deleting a row does not securely erase backups or SQLite storage pages; no index, backup, or model is implemented.

All data is invented.

## Run and validate

From this directory:

```sh
python3 example.py
python3 -m unittest -v
python3 -m py_compile example.py test_example.py
```

Python 3 standard library only; SQLite is included with normal Python installations. No packages or credentials are required.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch06.01-the-myth-of-model-memory/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
