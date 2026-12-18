# ch08.10 — Per-slice release gate for multilingual extraction

Companion code for the Substack post "Your Accuracy Score Speaks One Language"
and the book module `ch08.10 Multilingual Extraction Is an Evaluation Problem`.

A global accuracy score averages every language together. This example scores
each language/field slice separately and decides, per slice, whether extracted
facts may be promoted automatically or must go to a fallback (review,
translation with review, a specialized model, or no automation).

- `gate.go` — `Aggregate` (the single score), `Gate` (per-slice decisions)
- `main.go` — an invented review set and illustrative thresholds
- `gate_test.go` — proves the post's claims:
  - the global score clears 0.90 while code-switched English/Spanish amounts fail;
  - a perfect score on six Japanese date cases still falls back (too few cases);
  - the same 0.90 pass rate promotes a low-consequence field and blocks a high one.

No model is called. The cases are invented, and the thresholds are examples,
not recommendations: set yours from what a wrong extraction costs.

```sh
go test ./...
go run .
```

Expected output:

```
global score: 0.92 across 160 reviewed cases

de/party        29/30  promote: 0.97 meets 0.95
en+es/amount    14/24  fallback: 0.58 below 0.95
en/party        98/100 promote: 0.98 meets 0.95
ja/date          6/6   fallback: 6 reviewed cases, need 10
```
