# Regrading frozen extractor output

## Teaching goal and scope

Three graders score the same frozen set of extracted facts against the same reference facts.

- `exact-v1` wants identical text: 1 of 5.
- `lenient-v2` drops small words, including "not" and "may", and sorts what is left: 4 of 5.
- `repaired-v3` drops only "a", "an", and "the" and compares each position: 2 of 5.

The output and reference never change, so every move in the score belongs to the grader. Each grader also faces two pairs of opposite claims (a lost "not", and swapped companies). The lenient grader accepts both; the other two accept neither.

The program prints the pairs the lenient grader newly accepts, with the source, the reference fact, the extracted fact, and what the repaired grader says. One is fair. Two lost "not" or "may".

All sentences, reference facts, and extractor outputs are invented, and the lenient grader's bugs are planted. This is not the RelVis toolkit or any published OpenIE scorer, and the scores say nothing about a real extractor. The repaired grader still rejects fair rewordings and has no model judge.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.
