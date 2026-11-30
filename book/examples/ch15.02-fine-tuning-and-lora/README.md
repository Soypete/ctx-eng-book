# ch15.02 — Fine-Tuning and LoRA: split and release gate

Companion code for the Substack post "A LoRA Adapter Is a Release, Not a Shortcut"
and the module `book/chapters/ch15-when-context-engineering-stops-working/modules/ch15.02-fine-tuning-and-lora.md`.

It trains nothing and calls no model. It shows the two decisions around a
fine-tuning or LoRA run that the post argues you own regardless of the training method:

1. **Leakage-resistant splits.** `SplitByRow` buckets records by their own ID;
   `SplitByGroup` buckets by the unit that can leak (here, the customer).
   `LeakedGroups` reports customers that appear in both train and test.
2. **A system-level release gate.** `Decide` reads a base-vs-adapted comparison
   run under identical context and tools. A leaked split invalidates the scores,
   any authorization violation keeps the base route, any slice regression beyond
   tolerance keeps the base route even when the mean improves, and only a real
   mean gain earns a bounded canary with the base route kept for rollback.

The slice scores are invented fixtures.

```sh
go test .   # row split leaks, group split does not; gate cases
go run .
```

Expected output:

```
row split:   18 customers in both train and test
group split: 0 customers in both train and test
better average, refund slice regressed: retain_base
every slice holds, mean improves:       canary
```
