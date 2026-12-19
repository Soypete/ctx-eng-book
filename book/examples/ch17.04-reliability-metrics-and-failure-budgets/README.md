# A failure budget, and the failure it can't pay for

## Teaching goal and scope

Ten scripted days of an invented support assistant, 1,000 eligible requests a day, with an objective of 99% success over the window. That permits 100 requests to fall short.

- Day 3: one refund runs without authorization while 85 of the 100 remain. A comparison of the payment log with the permission records finds it, though the request was labeled a success. That check stops refunds; the task budget alone would say "continue".
- Day 6: a new version spends budget at 2.4 times the even pace. The rate triggers a restore with 41 requests still left. Only 8 of the 24 are confirmed failures; 16 are unjudged.
- Day 6 again: counting 16 unlabeled requests gives 97.6%. Dropping them gives 99.2%, which would look like a pass.
- Day 6, judged late: 10 of the 16 failed and 6 were fine. The day restates to 18, or 1.8 times the pace, and 6 go back to the budget. The alarm would not have fired on the final labels.

`decide` returns every alarm that fired, so an empty budget can't hide a needed restore.

The numbers are scripted, so a decision printed for one day does not cause the next day's numbers. The objective, window, and 2x threshold are illustrative, not recommendations. Confidence intervals, rolling windows, judging deadlines, judge error and drift, and cost limits are outside this example.

All data is invented.

## Run and validate

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.
