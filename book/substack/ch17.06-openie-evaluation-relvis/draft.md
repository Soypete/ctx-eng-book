---
title: Same Output, Better Score. Blame the Grader.
subtitle: Version your matching rules, freeze the output, and read every pair that flips before you celebrate.
module: ch17.06-openie-evaluation-relvis
mood: professor
scheduled: 2027-05-05
---

The score went from 0.20 to 0.80. Nobody touched the model, the prompt, or the data. We changed the code that decides whether an answer counts as correct.

One of the answers it now counts as correct says the vendor stores card numbers. The document says the vendor does *not* store card numbers.

This is an invented example with five sentences, and I planted the bug. But the setup should feel familiar. You ask a model to read documents and return facts. You compare those facts to a set you wrote by hand. The comparison is too picky, so somebody makes it more forgiving. The number goes up, and now it's in a slide.

In my last post in the [context engineering series](https://substack.com/@soypetetech), I graded an extractor, the software that turns text into records, one step at a time. This post is about the code doing the grading. My argument: **the grader is part of the experiment.** If it changes, you have a new measurement. You don't have a better extractor.

## Why the comparison is hard

Say you're reviewing vendor security documents, and you want every claim pulled out so you can search it. You don't know ahead of time which claims you'll find, so you can't hand the model a fixed list of fields.

That job has a name: **open information extraction**, or **OpenIE**. "Open" means you don't define the allowed relationships first. The output is a list of **tuples**, which are short ordered facts like this one:

`(The vendor | deletes | closed accounts | within 30 days)`

Who, the relationship, what, and sometimes an extra detail. Asking a model to "list all the claims in this document" is the same kind of job.

The trouble starts when you grade it. One sentence can be written as a tuple in several reasonable ways. Is it "the backups" or "backups"? Is "within 30 days" its own piece, or part of the relationship? Two careful people will disagree, and both will be right. So before you can compute a score, you need a **matching rule**: the code that decides when an extracted tuple counts as the same fact as one in your **reference set**, the facts you wrote by hand.

Once you have that rule, you can count two things. **Precision** is the share of extracted facts that match. **Recall** is the share of reference facts that were found. Both depend completely on the word "match."

## Three graders, one frozen output

In my [Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.06-openie-evaluation-relvis), the extractor's output and the reference set are both fixed. Only the grader changes.

The exact grader wants identical text. It accepts 1 of 5 facts. That's unfair: it rejects "vendor encrypts backups" because the reference says "the vendor" and "the backups."

So somebody writes the lenient one. Here it is with its replacement. `drop` removes the listed words, and `want` and `got` are the reference and extracted tuples:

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

I don't think anyone would write those bugs maliciously. Ignoring small words is an old text-search habit, and it's a reasonable one when you're looking for documents. For comparing claims, "not" is the most important word in the sentence. The sorting is just as bad. "Northwind audits Contoso" and "Contoso audits Northwind" become the same fact, and I wouldn't want to explain that to either company.

All three graders scored the same five facts. I also gave each one two pairs that should never match: the card-number claim with and without its "not," and the swapped companies.

| Grader | Precision and recall | Fooled by opposites |
|---|---|---|
| `exact-v1` | 0.20 | 0 of 2 |
| `lenient-v2` | 0.80 | 2 of 2 |
| `repaired-v3` | 0.40 | 0 of 2 |

Precision and recall are equal here only because there are five extracted facts and five reference facts.

So the score I'd report is 0.40. It's better than the exact grader claimed, and it's half of what went in the slide.

## Read the flips

The score can't tell you which of the new matches you deserved. The pairs can. I call a pair that one grader rejects and the other accepts a **flip**. The example prints each one with its source sentence, the reference fact, and the extracted fact.

![Program output: the same frozen output scores 0.20, 0.80 and 0.40 with three graders. Of the lenient grader's three new matches, the repaired grader keeps one and rejects two that lost "not" and "may."](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.06-openie-evaluation-relvis/visual-1.png)

*Three new matches, but only one of them earned it.*

The backups pair is fair. Losing "the" changed nothing. The other two changed the claim. "Does not store card numbers" became "store card numbers." "Support may share logs" became "Support share logs."

Flips have a blind spot. If both graders accept the same bad pair, it never shows up. Read a sample of the pairs they agree on too. The repaired grader isn't finished either: it would still reject a fair rewording like "keeps" for "stores."

## If your grader is a model

Maybe your matching rule is a prompt that asks another model, "Do these mean the same thing?" My example doesn't include one, so I can't show you a score. I'd treat it with the same suspicion. Its version is the prompt, the model, and the settings together. Grade the same frozen output twice and see whether any pair flips by itself. Then give it the opposites.

## Count how it failed

The idea of looking past the score isn't mine. In [a 2017 paper](https://arxiv.org/abs/1707.07499), Schneider and coauthors used a toolkit called **RelVis** to compare several OpenIE systems, and they analyzed the types of errors as well as the scores. Those systems, datasets, and languages belong to their time. I wouldn't use the results to predict how a current model reads your vendor contracts. I would absolutely steal the habit.

You can start with a handful of failure types:

- **Missing or wrong piece:** the fact lost its "every quarter," or names the wrong company.
- **Wrong relationship:** the document says "reviews," and the tuple says "approves."
- **Different boundaries:** the same fact, cut in a different place.
- **Repeat:** the same fact extracted twice. Decide whether a reference fact can be matched more than once. In my example it can't, so repeats don't earn points.
- **Unsupported:** the source never said it.

I'd add one for changed claims: lost "not," lost "may," lost dates, and lost attribution, like "the vendor *says* it encrypts backups." A boundary problem is annoying. A lost "not" ends up in your security review. They shouldn't cost the same.

## A match is not permission to save it

Even an honest score only covers sentences you labeled. In production there's a new document and a tuple that looks plausible. Treat it as a proposal. Before your assistant can answer from it, check that you can point to its sentence, that the document is official and current, that "the vendor" is the company you think it is, and that the "not" survived. If you can't, send it to review.

## Guidelines

1. **Print the grader version, the reference set version, and the output ID beside every score.** Fixing two reference facts moves the number too.
2. **Change one thing at a time.** Freeze the extractor's output and the reference set when you change the grader.
3. **Read every flipped pair beside its source sentence.** Sample the pairs both graders accepted, too.
4. **Test the grader with opposites.** "Stores" and "does not store" must never match. Neither should a swapped who and whom.
5. **Keep a disputed pile.** Record who decided each one and the rule they used.
6. **Count failures by type.** Report lost "not" and "may" separately from boundary mismatches.
7. **Require a source, a qualifier check, and an undo path before saving a fact.**

This week, find the function that decides whether your model got it right, and hand it two sentences that mean opposite things. If it says they match, your score has been lying to you, and the fix is probably small.

We keep coming back to the source: which document, which version, which sentence. Next in the [series](https://substack.com/@soypetetech), we'll build from that end, with how documents get into the system in the first place.
