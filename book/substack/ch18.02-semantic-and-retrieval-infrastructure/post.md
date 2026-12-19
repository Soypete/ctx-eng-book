---
title: Half the Search Was Down. The List Looked Fine.
subtitle: A retrieval service should tell the caller which checks finished, even when the result list is full.
module: ch18.02-semantic-and-retrieval-infrastructure
mood: confused
scheduled: 2027-05-10
---

A customer wants to send back a kettle. The support assistant pulls up the order, the return policy and a returns FAQ. It tells the customer to put the kettle in a box and ship it.

There's a safety notice on that kettle. The base can overheat. Nobody should mail it.

The search that would've found the notice timed out. The service merged whatever came back from the other searches, and the FAQ moved up to fill the empty spot. Three results, same as always. I'd get exactly the same list, `[order, policy, FAQ]`, if there were no notice on file.

In the last post in my [context engineering series](https://substack.com/@soypetetech), we checked whether the search index agreed with its sources. In this made-up example, the index has the current notice and support can read it. We still managed to miss it.

**Retrieval** finds evidence for a model to use. I want the application calling my retrieval service to be able to ask, “Did you finish looking for a safety notice?”

## What would count as a complete search?

A **retrieval plan** is a checklist of the evidence a task needs. Each item gets a **slot**, and each way I can look for it is a **route**.

| Slot | Who owns the answer | Where to look | If nothing turns up |
|---|---|---|---|
| Order | Order database | Look it up by ID | Stop |
| Return policy | Policy folder | Search by words and by meaning | Stop |
| Safety notice | Safety team | Search by words and by meaning | Fine, if we really looked |

A word search looks for shared vocabulary. Search by meaning can connect “send it back” to a safety notice that never says “return.” Here it's the only route that finds the notice.

Look at the last column. I need the policy to handle a return. I'd be pretty surprised if every product had a safety notice. **Checking for a notice is required. Finding one is optional.**

A model can suggest a plan. Application code approves the sources, the routes, how old the evidence can be and how long we'll wait. Check permissions before running a route. If support can't read a source, searching it and hiding the documents afterward can still leak information through counts, scores or timing.

This approach fits tasks with a known checklist. Ask “Why is my bill higher?” and I can't give you a complete list of everything we'll need up front.

## Give the caller the checklist back

An **evidence manifest** records what happened to each slot, even the empty ones. It tells the caller whether to proceed or wait.

![Two situations side by side. A result list shows the same three documents when no safety notice exists and when the search that would find one timed out. An evidence manifest shows not_found and proceed for the first, timeout and defer for the second, and flags the policy as found by only one of two searches.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.02-semantic-and-retrieval-infrastructure/visual-1.png)

*The lists on the left are identical. On the right, follow the safety notice from a completed search to a timeout.*

Here's the full safety entry the [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.02-semantic-and-retrieval-infrastructure) prints during the outage.

```json
{
  "slot": "safety_notice",
  "outcome": "timeout",
  "routes": {
    "meaning": "timeout",
    "words": "finished"
  },
  "index_as_of": "10:00",
  "decision": "defer"
}
```

A filled entry also names the document, its version, the route that found it and its score.

`index_as_of` tells me how current the oldest index behind the finished routes was. In the last post we measured how long a source change takes to reach search. This timestamp tells the caller where that wait could still matter.

Search by meaning can return the nearest documents it has, however lousy the match. I'd like the FAQ to stop volunteering for the job of safety notice.

A result has to be the right kind of document, come from the designated source, cover the right product and meet the minimum score for its route. It also has to be fresh enough for the task. Test those minimum scores on your own questions. Mine are made up.

- `found` means we have usable evidence for the slot.
- `not_found` means every planned route finished and nothing matched in the index as of the time shown. It can't prove no notice exists.
- `unauthorized` means the caller lacks permission to read the source.
- `stale` means the evidence we found is too old.
- `timeout` means we ran out of time to check.
- `invalid` means a route failed to return a valid response.
- `conflict` means the sources disagree.

Retry a timeout. Refresh stale evidence. Ask a person to resolve a conflict. Retrying `unauthorized` just gets you the same “no” faster.

## A filled slot can hide a dead search

Go back to the picture and look at the policy. It's `found` in both cases. If I record only the winning route, I've managed to build the opening bug all over again.

**Keep every planned route and its status in the entry, even when the slot is filled.** Then let the plan say what the caller can do.

**Proceed** means we have enough evidence to make the decision. The answer could still be no. **Degrade** means answer within limits and say what we couldn't check. **Defer** means stop for now and retry or refresh. **Fail** means trying again won't fix it.

Here's the decision for a single slot. `s` is the slot, `e` is its entry, and `allDone` checks whether every planned route finished. `NoneIsFine` allows a completed search to come up empty. `EveryRoute` requires every search to finish even if we already found something.

```go
func decide(s Slot, e Entry) Decision {
	allDone := e.finished() == len(s.Routes)
	switch {
	case e.Outcome == Found && allDone, e.Outcome == NotFound && s.NoneIsFine:
		return Proceed
	case e.Outcome == Found && s.EveryRoute:
		return Defer // we have one notice; there may be another
	case e.Outcome == Found, !s.Required:
		return Degrade // answer, and say what wasn't checked
	case e.Outcome == Timeout, e.Outcome == Stale:
		return Defer // retry or refresh first
	default:
		return Fail
	}
}
```

The policy slot gets `degrade`. The word search found the policy, but the search by meaning timed out. The safety slot has `EveryRoute` set. Even if the word search had found a notice, there might be another one. We'd still defer.

The most restrictive decision wins. For this customer, I'd defer the return and say, "I can't confirm yet that the kettle is safe to mail. Please don't ship it. I'll follow up."

The program uses fixed lookups and an injected timeout. There's no real index or model, no handling for `conflict`, and it reports the age of the index without acting on it. It doesn't measure search quality.

## Keep the route with the score

When both searches run, the policy scores 7.2 by words and 0.79 by meaning. Those scores use different scales, so 7.2 isn't nine times better.

Write down how you combine results and what happens when a route drops out. “Use whatever came back” is a rule too. It's just one nobody chose.

Alongside search quality, I'd track how often each required slot gets filled and whether its planned routes finished. The policy in our example looks great on the first measure.

## Guidelines

1. **List the slots before you search.** Name the source that owns each answer and decide when an empty result is acceptable.
2. **Test what fills a slot.** Try the wrong product and a weak match. Expect `not_found` when every route finishes without a match.
3. **Record every route on filled slots too.** Turn one off and check each affected entry and decision.
4. **Check permissions before searching.** Verify that an unauthorized source gets zero calls.
5. **Give each outcome an action.** Test what the customer sees when the application defers.
6. **Measure required slots alongside search quality.** Track incomplete searches even when the result list is full.

Try rule 3 this week. Turn off a search route in a test environment and look at what your application gets back. If you have to open the server logs to tell whether the check finished, how's the assistant supposed to know?

Next in the [series](https://substack.com/@soypetetech), the assistant has the evidence and wants to act. I'll look at who can say yes and where that decision lives after the conversation ends.
