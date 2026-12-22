---
title: Same Output, Better Score. Blame the Grader.
subtitle: Before you celebrate a better score, read the claims your grader just started accepting.
module: ch17.06-openie-evaluation-relvis
mood: professor
scheduled: 2027-05-05
---

The score went from 0.20 to 0.80. I didn't change a single answer. I changed the grader, the code that decides which answers count as correct.

One of my newly correct answers says the vendor stores card numbers.

The document says the vendor does *not* store card numbers.

I made up the vendor, the sentences and the answers for a Go example, and I planted the bugs in the grader. No model runs here. Every score in this post comes from that example.

In the last post in my [context engineering series](https://substack.com/@soypetetech), we followed the word “may” from a refund policy to the database row where it disappeared. This time I'd like you to meet the function that gives you full credit for losing it.

## What counts as the same claim?

Say you're reviewing vendor security documents and you want to pull out every claim so you can search them later. You don't know ahead of time which relationships the documents will describe. That's the “open” in **open information extraction**, or **OpenIE**.

An **extractor** reads the text and proposes records. Each record is a **tuple**, an ordered group of values. Here's one from the example.

`(The vendor | deletes | closed accounts | within 30 days)`

I'd like to keep “within 30 days.” We could argue about whether it needs its own field.

Suppose your **reference set**, the claims we'll grade the extractor against, includes “the vendor encrypts the backups.” I get back `(vendor | encrypts | backups)`. Do I get credit?

I'd say yes. If I wrote a test that compared the text in each position for exact equality, I'd get a very confident no.

The grader's **matching rule** decides when two tuples say the same thing. It determines both scores.

- **Precision** is the share of extracted claims that match a reference claim.
- **Recall** is the share of reference claims the extractor found.

I also have to decide what happens if the extractor returns the backups claim twice. In this example, each reference claim can earn credit only once. Otherwise I could get a lot of mileage out of those backups.

## The code I'd ask to see in review

In the [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.06-openie-evaluation-relvis), the exact grader accepts only the claim about deleting closed accounts. Let's give the backups answer credit too.

Here's the lenient grader next to the repair. `want` is the reference tuple and `got` is the extractor's output. `text()` joins the fields, `drop` lowercases the text and removes the listed words, and `sorted` puts the remaining words in alphabetical order. `articles` contains just “a,” “an” and “the.”

```go
const small = "a an the is are does do not may" // bug 1: drops "not" and "may"

func lenient(want, got Tuple) bool { // bug 2: sorting forgets who did what to whom
	return sorted(drop(want.text(), small)) == sorted(drop(got.text(), small))
}

// repaired drops only "a", "an", and "the", and compares each position.
func repaired(want, got Tuple) bool {
	for i := range want {
		if drop(want[i], articles) != drop(got[i], articles) {
			return false
		}
	}
	return true
}
```

Read to the end of `small`. There's “not.” There's “may.” We just decided those words were about as important as “the.”

Take them off the list and there's still a bug. Try these claims.

- Northwind audits Contoso.
- Contoso audits Northwind.

Which company is doing the auditing? After the sort, I'd love to hear how you plan to tell.

That's why the repair also compares each position separately. The company doing the audit has to match the company in the same field.

## Read the pairs that changed

I froze the extractor's output and the reference set, meaning every grader got exactly the same inputs. I also gave each grader a separate test with two pairs that should never match. One pair drops “not” from the card-number claim. The other swaps the companies.

| Grader | Precision and recall | Fooled by opposites |
|---|---|---|
| `exact-v1` | 0.20 | 0 of 2 |
| `lenient-v2` | 0.80 | 2 of 2 |
| `repaired-v3` | 0.40 | 0 of 2 |

Precision and recall happen to be equal because the example has five extracted claims and five reference claims.

A **flip** is a pair that one grader accepts and another rejects. Run `go run .` in the example directory and look for the pairs that flipped from rejected to accepted when I switched from exact to lenient.

![Program output: the same frozen output scores 0.20, 0.80 and 0.40 with three graders. Of the lenient grader's three new matches, the repaired grader keeps one and rejects two that lost "not" and "may."](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.06-openie-evaluation-relvis/visual-1.png)

*Read each `want` and `got` beside the source sentence. Of the three new matches, only the backups claim survives the repair.*

The top line identifies the frozen output and the reference set version. Keep both IDs beside each score. If somebody corrects the reference set, I want to know that before I go looking for a change in the model.

Now I can account for the increase. Dropping “the” from the backups claim was fine. Losing “not” reversed what the vendor said about card numbers. And “Support may share logs with Contoso” tells me what Support has permission to do. It doesn't tell me Support shares logs.

**I'd report 0.40 with `repaired-v3`.** That's the original exact match plus the backups claim, 2 of 5. The extractor did exactly as well as it did when I reported 0.20. I got better at counting.

## What the flips won't show you

If both graders accept the same bad pair, it won't appear in that list. Sample some pairs they both accepted. Look at the ones they both rejected, too. My repaired grader would still reject a perfectly reasonable rewording like “keeps” for “stores.”

And if your grader is another model answering “Do these mean the same thing?”, version the prompt, model and settings together. Run the same frozen inputs through it twice and see whether any decisions flip all by themselves. Then give it the opposite pairs. My example doesn't score a model grader.

## Give the errors names

In [their 2017 paper](https://arxiv.org/abs/1707.07499), Schneider and coauthors used a toolkit called **RelVis** to compare several OpenIE systems and analyze how they failed. I'd borrow that habit. Their results describe the systems and datasets they studied. How a current model reads your vendor documents is still an open question.

Start with the claim every grader rejected. “Auditors review access every quarter” came back as “Auditors review access.” The extractor dropped the schedule. That's a different problem from keeping “every quarter” and putting it in a different field.

I'd separate those errors in the report. I'd also count wrong companies, wrong relationships, repeated claims and claims the document never made. Give lost words like “not” and “may” their own counts. I want to know which errors could change the outcome of a security review.

Before your assistant relies on a new claim, check the exact passage, whether the document is official and current, which company “the vendor” refers to and whether the claim kept its meaning. Send disputed cases to review and keep a way to undo a bad write.

## Guidelines

1. **Freeze both inputs.** Print the output ID, reference set version and grader version beside every score.
2. **Write down the matching rules.** Include which words you remove, which positions must match and how you count duplicates.
3. **Test opposite claims.** Drop a “not” and swap who did what to whom. Reject both pairs.
4. **Read every flip beside its source.** Sample pairs both graders accepted, too.
5. **Report errors by type.** Keep disputed pairs and record who settled each one and which rule they used.

This week, find the function that decides whether your extractor got it right. Hand it “Northwind audits Contoso” and the reverse. If it gives you a match, I'd hold off on putting that score in a slide.

Next in the [series](https://substack.com/@soypetetech), we'll follow the source document into the system, starting with how it got there and which version we kept.
