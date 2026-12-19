---
title: Right Answers Can Still Make a Wrong Record
subtitle: Grade the questions, the answers and the stored record separately to find out where a policy turned into a payment.
module: ch17.05-qa-driven-srl-benchmarks
mood: broken
scheduled: 2027-05-03
---

“Billing may refund the deposit after an audit.”

I asked which deposits had been refunded. My query returned one, based entirely on that made-up support policy.

Apparently writing the policy was enough to move the money.

In *Your Failure Budget Can't Buy an Unauthorized Refund*, the last post in my [context engineering series](https://substack.com/@soypetetech), we caught a payment the assistant had no business making. This time the payment never happened.

If you've ever asked a model to “return the key facts as JSON,” you've built an **extractor**, software that reads text and proposes records for an application to use. You can grade every answer it gives you as correct and still ship this bug.

## Where did “may” go?

Working out who did what to whom for each verb in a sentence is called **semantic role labeling**. I like a version of it called [QA-SRL](https://aclanthology.org/D15-1076/), short for question-answer driven semantic role labeling. You ask questions about a verb using a limited set of question forms. The answers come straight out of the sentence.

Let's try it with “refund.”

- Who may refund something? *Billing*
- What may someone refund? *the deposit*
- When may someone refund something? *after an audit*

Now cover up the questions and read just the answers. Where's “may”?

**It's in every question and none of the answers.**

The next step is **conversion**, where we turn those questions and answers into a record. Give me a table with columns for who, verb and what, and I'll store `Billing, refund, the deposit`. I lost “may” from the questions and “after an audit” from an answer I went to the trouble of getting right.

![Left panel: three questions about the refund policy, each answered correctly. Right panel: the stored record keeps Billing, refund and the deposit, but has no place for "may" or "after an audit."](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.05-qa-driven-srl-benchmarks/visual-1.png)

*Follow “may” and “after an audit” across the picture. Both disappear on the way to the stored row.*

If your extractor goes straight from text to JSON, keep it that way. Write the questions by hand for a small test set. For each one, point to the field that holds the answer. Then point to the field that tells you whether you're reading about something Billing may do or something Billing did.

I would be very annoyed to switch models over a missing column.

## Fix the write. Then run the query.

I wrote a [small Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.05-qa-driven-srl-benchmarks) with five made-up sentences and hand-written extractor outputs. I planted the mistakes. Both tables show results from this invented example. No model runs here.

In the code, `r` is a record. Its `Modal` field holds “may” and `When` holds “after an audit.” The first function shows what survives a write to the three-column table. The second decides whether a row belongs in the answer to “What was refunded?”

```go
// dropQualifiers is the write-side bug: only three columns to land in.
func dropQualifiers(r Record) Record {
	return Record{Who: r.Who, Verb: r.Verb, What: r.What}
}

// happened is the read-side check: a "may" row is a policy, not an event.
func happened(r Record) bool {
	return r.Modal == ""
}
```

The complete record reads **Billing, refund, the deposit, may, after an audit**.

Run both queries against both versions. The correct refund count is zero.

| | Every refund row | Only rows that `happened` |
|---|---|---|
| Three columns | 1 | 1 |
| With "may" and "when" | 1 | **0** |

Look at the top right. I added the filter. Why am I still getting a refund?

An empty `Modal` passes `happened`. That's exactly what the old code left us. Adding a column today can't tell us which old rows lost a “may.” Go back to the source and extract those rows again.

The bottom left cell is just as easy to ship. The new record keeps everything, and the old query happily counts it. Update the readers too, or keep policies and completed events in separate tables.

This little filter only handles “may.” I'd need more than an empty field to decide what happened in a sentence with “not,” “should” or “plans to.”

## Give each mistake its own score

I grade the questions first. Take “The contractor deleted the logs and disabled the alerts.” Ask only about “deleted” and you can get every answer right while missing the disabled alerts.

To match an extracted question to one I wrote for the test, I compare the verb, the **slot** (who, what or when) and whether the question carries “may.” “Who may refund something?” and “Who refunded something?” must never match. My hand-written questions already have those fields. The program doesn't figure them out from free-form wording.

I also count invented questions separately. Consider “Northwind bought the warehouse that Contoso leased.” The extractor asks “Who sold something?” and answers “Contoso.” The sentence never identifies the seller.

Then I grade the answers to the questions that matched. In that same sentence the extractor asks who leased the warehouse and points to Northwind. Good question. Wrong company. I want both errors in the report.

Only two of the five sentences have clean questions and answers, so only those two reach the record check. Here's what changes when I swap out the conversion code.

| What I counted | Three columns | With "may" and "when" |
|---|---|---|
| Questions asked | 13 of 15 | 13 of 15 |
| Questions invented | 1 | 1 |
| Answers exactly right | 11 of 13 | 11 of 13 |
| Sentences whose record kept everything | 1 of 2 | 2 of 2 |

If I'd stopped at answer accuracy, I'd have reported a tie.

## Is “ticket” close enough?

In “Support closed the ticket,” I marked “the ticket” as the answer to “What was closed?” The extractor picked “ticket.” Exact matching counts that as a miss, right alongside picking the wrong company.

I'd accept “ticket” here. But overlapping the expected answer doesn't guarantee the text supports the claim. The program counts overlaps separately so a person can review them.

For that review, keep the original sentence and the **offsets**, the start and end positions of the answer in the text. Store the document ID and version alongside them. Edit the document and those same positions can point at different words. The Go example tracks offsets while grading but leaves them out of the stored record.

## Borrow the questions

A **benchmark** is a set of examples with reference answers you can use to evaluate a system. Alongside QA-SRL, [QAMR](https://aclanthology.org/N18-2089/) uses questions and answers to cover a broader range of relationships in a sentence. [LSOIE](https://arxiv.org/abs/2101.11177) converts QA-SRL annotations into short records. That's the step that just cost us “may.”

I'd borrow ideas from all three for my own test set. I wouldn't compare their scores directly. What people were asked to cover, where they drew the answer boundaries and what they had to produce all differ.

And I still need someone to check whether Billing is a team or a vendor, whether the policy is current and who authorized it. An extractor checking its own work can repeat the same mistake, especially when the checker shares its model, prompt or labeled examples.

## Guidelines

1. **Write questions for your own documents.** Document what reviewers should include, skip and do when they disagree.
2. **Count missed and invented questions separately.** Test that “who may” can't match “who did.”
3. **Grade answers and stored records separately.** List each error, earliest first, and report how many sentences reached conversion.
4. **Keep the document ID, version, sentence and offsets.** Review overlapping answers against the original text.
5. **Test the query after changing the table.** Re-extract old rows and verify that a policy contributes zero completed refunds.
6. **Get an independent check for consequential claims.** Use a rule or a person before acting on them.

Pick a sentence in your docs with “may” in it. How far does that word get before your application loses it?

Next in the [series](https://substack.com/@soypetetech), we'll leave the extractor alone, change only the grader and watch the score climb.
