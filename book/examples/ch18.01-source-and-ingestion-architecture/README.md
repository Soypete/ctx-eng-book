# An ingestion contract versus a text hash

## Teaching goal and scope

Two jobs sync the same five invented documents into two in-memory search indexes, once at 09:00 and again at 10:00. In between, the source corrects a price, deletes a promo, moves one document from `support` to `hr` without touching its text, and exports one document with empty text.

- `syncByHash` hashes the text and writes what changed. It reports `OK` while three documents in its index disagree with the source.
- `syncByContract` also compares the processing versions (parser, schema, embedding model), tenant, and readers, removes documents that disappeared from a complete listing, and quarantines empty text. It ends with one known problem and reports `NEEDS ATTENTION`.

`check` reports the text and the readers separately. If one run both moves a document and breaks its export, the old text stays but the new readers still apply; `TestBrokenExportCannotHideNewReaders` covers it. Each document has two searchable rows, a chunk and a summary, and a permission change updates both.

`drift` compares every row of an index with the source and ignores what either job said about itself.

With an hourly run, the contract job still leaves the moved document readable for 30 minutes. The last block of output shows a check against the source's readers at search time closing that gap.

Left out: real sources, stores, and embeddings (the summary is a copy of the text), concurrent runs, retention deadlines, and rejecting an older source version that arrives late. The caller says whether a listing is complete; the example does not detect it. The clock times are part of the made-up data, not a measurement.

## Run and validate

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only.
