# Grading questions, answers, and records separately

## Teaching goal and scope

An extractor reads a sentence and produces a record. This example grades that in three places: did it ask the right questions, did it point at the right words, and did the stored record keep what the answers said. Each sentence lists every question and answer problem; its record is graded only when those are clean.

Five invented support sentences carry planted failures: two missed questions, one invented question, one wrong answer, one disputed answer boundary, and one lossy conversion. On "Billing may refund the deposit after an audit." every question is asked and every answer is exact, but the `flat` converter has no place for "may" or "after an audit". The `qualified` converter keeps both. Swapping converters moves only the record score (1/2 to 2/2); questions asked (13/15), questions invented (1), and answers (11/13) stay put.

Keeping "may" is half the fix. The program counts refund rows four ways: only the `qualified` record read through the `happened` filter correctly reports zero refunds.

Questions match on verb, slot, and modal, never on wording, so "Who may refund something?" does not match "Who refunded something?". The extractor outputs are fixtures that already carry those fields; mapping free-form questions onto them is not attempted.

Known limits: one record per verb per sentence, "may" is the only modal, negation is not modeled, and offsets are tracked while grading but not stored in the record. The converters and filter are real code. The questions are written in the style of QA-SRL, but this is not the QA-SRL grammar, dataset, or scorer. Source authority, entity resolution, and authorization are outside the example.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.
