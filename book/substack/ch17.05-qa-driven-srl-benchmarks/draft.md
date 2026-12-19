---
title: Right Answers Can Still Make a Wrong Record
subtitle: Turn each sentence into questions, then grade the question, the answer, and the stored record separately.
module: ch17.05-qa-driven-srl-benchmarks
mood: broken
scheduled: 2027-05-03
---

Here's a sentence from an invented support policy: "Billing may refund the deposit after an audit."

We ask a model to pull the facts out of it. It finds who: Billing. It finds what: the deposit. It finds when: after an audit. Every answer is right. Then we save it to a table with three columns, and the row says **Billing, refund, the deposit**.

Next week somebody asks the assistant which deposits were refunded. It finds that row and reports a refund. There was no refund. There was a policy that said one *might* happen.

If you've ever prompted a model to "return the key facts as JSON," you've built an **extractor**: anything that reads text and returns records other software will trust. My last post in the [context engineering series](https://substack.com/@soypetetech) was about deciding how much failure a system can afford. This one is about finding out where the failure happened.

You don't have to change your extractor to use this. If yours goes straight to JSON, write questions by hand for a small test set. Then check each answer, and each "may," against a field in your output.

My argument: **grade the question, the answer, and the record separately.** A correct answer doesn't mean you stored a correct fact.

## Reading a sentence as questions

How do you check whether a model understood a sentence? Researchers have worked on this for a long time under the name **semantic role labeling**. It means working out who did what to whom, for each verb. The classic approach tags each piece of the sentence with a label from a fixed list, so you have to learn the labels before you can spot a wrong one.

I like the version that skips them. [QA-SRL](https://aclanthology.org/D15-1076/), short for question-answer driven semantic role labeling, takes each verb and asks plain questions about it. The answers are words from the sentence. In that style, our policy becomes:

- Who may refund something? *Billing*
- What may someone refund? *the deposit*
- When may someone refund something? *after an audit*

You don't need a linguistics degree to review that. A support lead can tell you whether those answers are right. So can the engineer on call.

Look at where the word "may" went. It isn't in any of the answers. It's in the questions.

## Three places to be wrong

That's three jobs, and each one fails differently.

1. **Ask the question.** "The contractor deleted the logs and disabled the alerts" has two verbs. Skip "disabled," and nobody ever learns the alerts are off. Everything you did extract looks fine.
2. **Point at the answer.** "Northwind bought the warehouse that Contoso leased." Who leased it? Answer "Northwind," and you have a good question attached to the wrong company.
3. **Build the record.** This is **conversion**, turning questions and answers into the row or JSON you store. Our refund policy fails here, after everything before it passed.

Extractors also make things up. Ask "Who sold something?" about the warehouse sentence and you may get a fluent answer, even though the sentence never mentions a sale. Count invented questions separately from missed ones. They're opposite problems.

One accuracy number mixes these together, and they don't have the same fix. A missed question might need a better prompt. A wrong answer might need a better model. A bad conversion needs a column. I would be very annoyed to switch models over a missing column.

![Left panel: three questions about the refund policy, each answered correctly. Right panel: the stored record keeps Billing, refund and the deposit, but has no place for "may" or "after an audit."](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.05-qa-driven-srl-benchmarks/visual-1.png)

*Every answer on the left is correct. Notice which two pieces never reach the right.*

## The fix has two halves

I wrote a [small Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.05-qa-driven-srl-benchmarks) with five made-up sentences and planted mistakes. No model runs in it. I typed in the extractor's answers by hand, so it tests only the grading, the conversion, and the lookup.

`Modal` is the column for words like "may." The first function is what a three-column table does to our record. The second is a check for whoever reads it later:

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

There's no error, because nothing failed. The data just had nowhere to go. With two more columns, the record becomes **Billing, refund, the deposit, may, after an audit**.

That alone doesn't fix the assistant. Ask for refunds in each version and count the rows you get back. The right answer is zero:

| | Every refund row | Only rows that `happened` |
|---|---|---|
| Three columns | 1 | 1 |
| With "may" and "when" | 1 | **0** |

The column helps only when the query reads it, and the filter helps only when the column was filled in. You need both, or separate tables for policies and events. Old rows are a trap too: their "may" is empty, which looks exactly like "it happened." Extract those again from the source.

My check only knows about "may." It would need more work for "not," "should," or "plans to."

## Grade each step

Here's how the two versions score. Five sentences go in. Only two have clean questions and answers, so only those two get their records graded:

| What I counted | Three columns | With "may" and "when" |
|---|---|---|
| Questions asked | 13 of 15 | 13 of 15 |
| Questions invented | 1 | 1 |
| Answers exactly right | 11 of 13 | 11 of 13 |
| Sentences whose record kept everything | 1 of 2 | 2 of 2 |

If you only graded the answers, these two systems would look identical.

How do I decide a question was asked? I don't compare wording. Each question is stored as a verb, a slot (who, what, or when), and a "may" if it has one. All three must match. So "Who may refund something?" and "Who refunded something?" are different questions. That matters, because the question is the only place "may" lives. A real extractor will phrase things in ways my hand-typed ones don't. Sorting those into slots is hard, and my example doesn't attempt it.

## An exact match is a choice

One of those wrong answers isn't really wrong. The extractor said "ticket" and the reference answer was "the ticket." Exact matching calls that a miss.

You could accept anything close, but loose matching can also give credit to an answer the text doesn't support. In the example, an answer that overlaps the reference is counted on its own line and sent to a person.

To do that, you need to know where each answer came from. Store the document's ID and version, the sentence, and the **offsets**, the start and end positions of the answer in the text. Without the version, an edit to the document leaves your offsets pointing at the wrong words. My example tracks offsets while grading but doesn't store them in the record. Yours should.

## What the public benchmarks can tell you

A **benchmark** is a shared set of examples with reference answers. QA-SRL has relatives. [QAMR](https://aclanthology.org/N18-2089/) collects question-answer pairs meant to cover more of the relationships in a sentence. [LSOIE](https://arxiv.org/abs/2101.11177) converts QA-SRL's questions and answers into short fact records, which is the same step that just bit us.

These are good for testing whether a model can read sentences like theirs. But their annotators were asked to do different things, so a score on one doesn't compare to a score on another.

They also can't tell you whether the policy is current, whether it's the official copy, or whether "Billing" is a team or a vendor. Those checks come later and need their own tests.

One more trap: asking the same model to check its own work. If the extractor and the checker share a model, a prompt, or the same labeled examples, they can share the same mistake. For anything that moves money, get a second opinion from something independent, like a rule or a person.

## Guidelines

1. **Write facts as questions before you design the table.** If a question carries "may" or "not," or asks when or if, give that a column, and make every query that needs it read it.
2. **Score questions, answers, and records separately.** Count invented questions too.
3. **List every stage that failed, earliest first.** Fix the earliest before you shop for a model.
4. **Store the document version, sentence, and offsets with every record.** When you add a column, go back and extract the old rows again.
5. **List near-miss answers for review.**
6. **Build a small test set from your own documents.** Write down what annotators should include, skip, and do when they disagree.
7. **Don't let an extractor be its own only checker.** Use a rule or a person for consequential facts.

Pick one sentence from your own docs with the word "may" in it. Write the questions, then look for the answers in your database. If "may" isn't there, you've found a bug your accuracy score can't see.

That near-miss list raises a fair question: who decides what counts as a match? Next in the [series](https://substack.com/@soypetetech), we'll leave the extractor alone, change only the grader, and watch the score climb.
