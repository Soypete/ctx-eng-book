# Context assembly with a plan, role budgets, and a manifest

## Teaching goal and scope

`assembly.py` compares naive concatenation with a small assembly pipeline. The
host writes a retrieval plan (`SourceSpec`: source, required or optional, token
reservation). Each source returns a typed outcome (`ok`, `empty`, `denied`,
`stale`, `timeout`, `invalid`, `error`). The assembler decides `proceed`,
`degrade`, or `stop`, ranks records only inside each source's own reservation,
serializes retrieved text as delimited, labeled data from a metadata allowlist,
and returns both the model context and a manifest of what was included,
excluded, and missing.

The tests in `test_assembly.py` show that:

- naive concatenation lets six search hits push the required refund policy past the cut, and makes a timeout look identical to an empty result;
- role budgets keep the policy in context and record every trimmed ticket in the manifest;
- empty and timed-out optional sources stay distinct (`proceed` versus `degrade`);
- a required source that times out, is denied, or is stale stops assembly with no context;
- access lists and raw relevance scores never reach the model-facing text;
- an instruction embedded in a retrieved ticket arrives inside a labeled `<document>` block;
- the same plan and snapshot produce the same manifest.

Not covered: authentication, real deadlines or retries, a tokenizer (tokens are
approximated as words), duplicate resolution, or prompt-injection defense beyond
labeling. Delimiting is not an enforcement boundary; tool permissions must be
enforced by the host.

All data is invented.

## Run and validate

From this directory, with Python 3.10 or newer and no dependencies:

```sh
python3 assembly.py
python3 -B -m unittest -v
python3 -m py_compile assembly.py test_assembly.py
```

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch07.02-context-assembly-pipelines/draft.md).
