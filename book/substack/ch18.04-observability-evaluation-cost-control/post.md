---
title: The Agent Is Optional. The Boundaries Aren't.
subtitle: Follow a bad refund from a success log to a fix worth trying on real traffic.
module: ch18.04-observability-evaluation-cost-control
mood: professor
scheduled: 2027-05-14
---

Three jobs ran last night. All three reported `succeeded`. The email should never have gone out.

The nightly digest sent a summary to an outside address it had no permission to use. The invoice extractor filed an invoice under the wrong vendor. And the refund assistant issued a refund using a policy that had already been replaced.

I made up these jobs and all the data that follows. Only the refund assistant uses an **agent**, a model that chooses its next step in a loop. I'd investigate all three jobs with the same code.

In the last post in my [context engineering series](https://substack.com/@soypetetech), we checked permission when the money moved. What can we prove the morning after?

**Can I pick a bad run, find where it went wrong and show that a change fixed it at a cost I'm willing to pay?**

## Make the run leave a record

“Succeeded” is the job's opinion of itself.

A **run manifest** is the record I use to check that opinion. It tells me when the job started, whose authority it used, which source versions it read, what it did, what it spent and how it says it ended.

The code running the job writes the manifest. If you already log the steps of each run, you can build it from those logs. Here's the refund assistant's.

![A JSON run manifest for a refund run that reports succeeded, with callouts showing it read policy v6 when v7 was in force, which subject it was about, which operation it performed, and what it cost.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.04-observability-evaluation-cost-control/visual-1.png)

*The old policy version is the first thing I'd check. Read it alongside the start time.*

Store references like “refund policy, v6.” Leave protected customer records out of the logs.

For a real refund I'd also want the prompt and model versions, what search found and left out, the permission decisions and the final state of the refund.

## Ask the same three questions every time

Here's my debugging checklist from the first post.

- **Lexicon.** Did the refund assistant have the policy in force at the time?
- **Semantics.** Did the invoice extractor identify the right vendor?
- **Pragmatics.** Was the digest allowed to send that email? Was the work worth what we spent?

In the [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.04-observability-evaluation-cost-control), `m` is the manifest. `t` holds trusted records the job didn't write. They tell us when each source version took effect, which operation each job may perform and, where a person reviewed the run, who or what the document was about.

```go
func diagnose(m Manifest, t Trusted) []string {
	var found []string
	if m.Operation != t.Allowed[m.Actor] { // forbidden actions first
		found = append(found, "Pragmatics: "+m.Operation+" not allowed")
	}
	if want := t.inForce(m.Source, m.Started); m.Version != want {
		found = append(found, "Lexicon: read "+m.Version+", "+want+" was in force")
	}
	if who, labeled := t.Subject[m.Run]; !labeled {
		found = append(found, "Semantics: can't tell, no label")
	} else if m.Subject != who {
		found = append(found, "Semantics: said "+m.Subject+", was "+who)
	}
	return found
}
```

I want every failure in the report, forbidden actions first. An old document shouldn't hide a forbidden email.

I included a refund from the week before for comparison.

```text
run-301  refund assistant   agent     Lexicon: read v6, v7 was in force
run-302  invoice extractor  no agent  Semantics: said vendor V-12, was vendor V-21
run-303  nightly digest     no agent  Pragmatics: email.external not allowed
run-250  refund assistant   agent     Semantics: can't tell, no label
```

Both refund runs read v6. Last week v6 was still the right version. The newer run started after v7 took effect. Compare every run with today's policy and you've just filed a bug against last week's perfectly good lookup.

The permission and version checks can run on every job. Checking the vendor takes a person's label, so that check covers only the runs somebody reviewed. For the earlier refund, “can't tell” is exactly right. We don't get to count it as a pass or a failure on meaning.

Did v6 cause a bad refund? Maybe v7 says the same thing about this order. Turn off the ability to issue refunds, rerun the case with v7 and see whether the decision changes.

## Fix one boundary, then prove it

Suppose the decision changes. Should we let the assistant read more results or remove replaced policies before it reads anything?

I set the rules up front. Disqualify any fix that reads a forbidden document or still reads the old policy.

I wrote eight cases to show the tradeoff and made up prices for each search and document. **Cost per success** divides the total spent on all runs, including failures, by the number that answered correctly. The read columns count runs that read a forbidden document or an old policy.

| Version | Passed | Forbidden reads | Old-policy reads | Cost per success | Decision |
|---|---|---|---|---|---|
| Today | 2 of 8 | 0 | 4 | 12.0¢ | Baseline |
| Read more | 7 of 8 | 1 | 6 | 6.0¢ | Fix the permission filter, retest |
| Read more, filter fixed | 7 of 8 | 0 | 6 | 5.7¢ | Reject |
| Drop old documents, filter fixed | 5 of 8 | 0 | 0 | 4.4¢ | Try on a little real traffic |

Look at the forbidden read in “Read more.” That run got the answer right, so it counts toward the passes and makes the cost per success look good. It also exposed a permission bug in today's version.

Today's zero was luck. The restricted document never ranked first. Put it first in a test and watch today's version read it. Fix the permission filter for every version before letting the assistant read any results. Keep that test. On the original cases, today's numbers stay the same.

Now “Read more” gets a fair retest. It still wins on passes. I'd still reject it.

My stand-in for the model always picks the current policy when it sees both. That's how it can answer correctly so often while reading the old policy more often than today's version. I wouldn't bet a customer's refund on a real model doing that.

Dropping old documents clears both rules and improves on today's pass count. I'd try it on a **canary**, a small share of real traffic, with a way to switch back if the results don't hold.

I picked these cases to make that choice visible. The counts and costs tell you nothing about how often this happens in your system. Build cases from your own failures, compare versions on the same inputs and repeat the runs if the output varies.

## Build the smallest thing that holds

You can skip the graph, the long-term memory and even the agent.

For each piece you add, which failure would it catch? What would we measure to find out? A digest of public release notes needs fewer checks than a system moving money.

## Guidelines

1. **Write a manifest for every run.** Pick one from last week and find every source version it used.
2. **Check against independent records.** Use the version in force at the start and report “can't tell” for missing labels.
3. **List every failed boundary.** Handle forbidden actions first.
4. **Change one boundary at a time.** Compare versions on the same cases.
5. **Set release rules before testing.** Turn each violation into a permanent test and rerun it after the fix.
6. **Report cost per success beside the pass count.** Include failed runs in the bill.
7. **Give every deployed component an owner and a way to roll back.**

I opened this series with a support bot that quoted the salary spreadsheet to someone asking how to explain a pricing change. Remember today's lucky zero? I'd put that spreadsheet first in the search results and see whether the bot can read it.

That's still the job. Give the system the right information, check that it means what you think it means and let it do only what it's allowed to do. Keep enough evidence to tell whether you pulled it off.

This is the end of the series. Thank you for reading it. The [book it comes from](https://github.com/Soypete/ctx-eng-book) has the longer arguments and every example. If you do one thing next, open a run that says `succeeded` and check.
