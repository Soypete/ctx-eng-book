# Absence Is Not a "No"

Companion code for the Substack post *The Graph Is Not the Point* (Context
Engineering series, post 28).

A vendor-compliance question ("which vendors have a signed data-processing
agreement?") is answered from a small semantic store. Each relationship keeps
its source document and the interval it applies to, and the store records
which vendors' sources were actually processed. That lets the answer be
three-valued:

| situation | answer |
|---|---|
| validated assertion in force at the asked time | `yes`, with its source |
| vendor processed, assertion expired or never found | `no`, with any expired evidence |
| vendor's source never processed | `unknown` |

A bare `vendor -> has_signed_dpa` edge can only say "edge" or "no edge", and
"no edge" gets read as "no". The tests prove the store does not make that
mistake. All data is invented. No model, graph database, or network is used:
the point is the shape of the context, not the storage.

```sh
go test ./...
go run .
```
