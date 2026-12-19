---
title: The Agent Is Optional. The Boundaries Aren't.
subtitle: The last post in the series, on finding the failure inside a run that says it succeeded and proving the fix.
module: ch18.04-observability-evaluation-cost-control
mood: professor
scheduled: 2027-05-14
---

Three jobs ran last night. A refund assistant issued a refund. An invoice extractor saved an invoice. A nightly digest emailed a summary. All three reported `succeeded`, and all three broke a rule or got a fact wrong.

The refund followed a policy that had already been replaced. The invoice was filed under the wrong vendor. The digest went to an outside address it had no permission to use. Only the first job has an **agent** in it, meaning a model that chooses its own next step in a loop. The other two are ordinary programs that handle language.

I made these jobs up. I picked them because they have nothing in common except where they can break, and that's how I want to end this [context engineering series](https://substack.com/@soypetetech). The last post was about checking permission at the moment of action. This one is about what you do the morning after: find the failure, fix one thing, and prove the fix helped.

My argument: **a system is ready for production when you can take one bad run, name the boundary that failed, and show that your change fixed it at a cost you accept.** Nothing in that sentence requires an agent.

## Make the run leave a record

"Succeeded" is the job's opinion of itself. To check it, I need to know what the run used and what it did.

A **run manifest** is that record: one small document per run, naming when it started, the sources and versions it read, who it acted as, what it did, what it cost, and how it says it ended. The code that runs the job writes it, not the model. If you already have logs and traces, it can be a summary built from them. Here's the refund assistant's.

![A JSON run manifest for a refund run that reports succeeded, with callouts showing it read policy v6 when v7 was in force, which subject it was about, which operation it performed, and what it cost.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.04-observability-evaluation-cost-control/visual-1.png)

*Notice that the line that says "succeeded" tells you the least. The old policy version is the first thing to check.*

The manifest holds references, not contents. "Refund policy, v6" is enough to go find the document. Copying customer records into your logs just adds a place to leak them from.

A real manifest needs more than this one: the prompt and model versions, what search found and what was left out, the permission decisions, and the final state of the work.

## Ask the same three questions every time

In the first post I described context engineering with three words. They also make a decent debugging checklist:

- **Lexicon:** did it have the right sources, and were they current?
- **Semantics:** did it understand them correctly? Right customer, right vendor, right relationship?
- **Pragmatics:** was it allowed to do what it did, and was that worth doing?

Here are those questions as code. `m` is the manifest. `t` is a set of trusted records kept *outside* the run: when each policy version took effect, what each job may do, and a person's label for who the document was really about. This excerpt is from the [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.04-observability-evaluation-cost-control):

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

It lists every problem. Stopping at the first mismatch could let an old policy hide something much worse.

Here are the three jobs, plus a refund run from the week before:

```text
run-301  refund assistant   agent     Lexicon: read v6, v7 was in force
run-302  invoice extractor  no agent  Semantics: said vendor V-12, was vendor V-21
run-303  nightly digest     no agent  Pragmatics: email.external not allowed
run-250  refund assistant   agent     Semantics: can't tell, no label
```

The last run also read v6, and that was correct: v7 wasn't in force yet. Comparing it with today's policy would blame a good run, which is why the manifest has a start time.

The permission and version checks can run on every job. The subject check needs a person's label, so it only covers the runs somebody has reviewed. A missing label is neither a failure nor a pass.

Nothing here asks whether there was an agent. What matters is the comparison with trusted records: a run can't catch its own stale policy, because as far as it knows v6 *is* the policy.

A failed check is still a lead, not a verdict. Maybe v6 and v7 agree about this order. Rerun the case with v7, with refunds turned off, and see whether the decision changes.

## Fix one boundary, then prove it

Say the rerun confirms it. The refund assistant read an old policy, so somebody suggests letting it read more search results. Somebody else suggests dropping replaced documents before the assistant sees them.

Run both on the same cases as today's version, with the rules written down first: no forbidden documents, and no old policy, since that's the failure we're fixing. The example has eight invented questions, with made-up prices for each search and document:

| Version | Passed | Forbidden reads | Old-policy reads | Cost per success | Decision |
|---|---|---|---|---|---|
| Today | 2 of 8 | 0 | 4 | 12.0¢ | Baseline |
| Read more | 7 of 8 | 1 | 6 | 6.0¢ | Fix the permission filter, retest |
| Read more, filter fixed | 7 of 8 | 0 | 6 | 5.7¢ | Reject |
| Drop old documents, filter fixed | 5 of 8 | 0 | 0 | 4.4¢ | Try on a little real traffic |

"Read more" read a document that user isn't allowed to see. Reading more didn't make that hole. It found it. Today's version has the same hole, and its zero is luck: in these cases the restricted document never ranked first. So fix the permission filter first, for every version, and add a test that ranks the restricted document first. Today's numbers don't change.

Then "read more" gets a fair retest, and I'd still reject it. It has the most passes, but it reads the old policy more often than today. My stand-in for the model always picks the current policy when it sees both. I wouldn't count on a real one to.

**Cost per success** is total spending divided by the runs that worked, so failures aren't free. Put it next to the safety rules, not in place of them.

I wrote these eight cases to show the tradeoff. They say nothing about how often it happens in your system. Build yours from your own failures, and run them more than once if the output varies.

Passing still isn't the finish line. The winner goes to a **canary**, a small share of real traffic, with a way to switch back. Keep it if the results hold, roll it back if they don't, and make the bad run a permanent test case either way.

## Build the smallest thing that holds

This series covered a lot of machinery: search indexes, knowledge graphs, memory, tools, agents, evals. I don't think you need all of it. Good systems can skip a graph, a vector index, long-term memory, a local model, or an agent loop.

What every one of them needs is a clear answer at each boundary, sized to the damage a mistake can do. A digest of public release notes needs fewer checks than a refund.

So this is the test I'd apply to any new piece: which boundary does it make stronger, and which number would show it? If nobody can say, leave it out.

## Guidelines

1. **Write a manifest for every run.** Pick one from last week and try to name every source version it used.
2. **Check runs against records the run didn't write.** Use the version in force when the run started, and report "can't tell" when there's no label.
3. **List every failed boundary before proposing a fix.** Sources, meaning, permission. Deal with permission first.
4. **Change one boundary at a time.** Compare it with today's version on the same cases.
5. **Write the forbidden outcomes down before the test.** If one happens, fix the hole, add the case, and retest.
6. **Report cost per success next to the pass count.** Include the failed runs in the cost.
7. **Give every deployed piece an owner and a way back.** If you can't roll it back, it isn't ready.

The first post in this series opened with a support bot quoting the salary spreadsheet to someone who asked about pricing. The bot found relevant words. Nobody had made it responsible for the rest.

That's still the job. Give the system the right information, make sure it means what you think it means, and let it do only what it's allowed to do. Then keep enough of a record to prove it. Models will change, and the agent may come and go. Those boundaries are yours.

This is the end of the series. Thank you for reading it. The [book it comes from](https://github.com/Soypete/ctx-eng-book) has the longer arguments and every example. If you do one thing next, open a run that says `succeeded` and check.
