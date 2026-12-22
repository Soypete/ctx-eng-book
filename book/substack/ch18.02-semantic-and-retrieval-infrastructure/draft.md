---
title: Half the Search Was Down. The List Looked Fine.
subtitle: A retrieval service should report what it couldn't check, because a list of results has nowhere to say it.
module: ch18.02-semantic-and-retrieval-infrastructure
mood: confused
scheduled: 2027-05-10
---

A customer wants to send back a kettle. The support assistant searches and gets three results: the order, the return policy, and a returns FAQ. It tells the customer to put the kettle in a box and ship it.

There was a safety notice on that kettle. The notice says the base can overheat and nobody should mail it.

The search that would have found the notice had timed out. The other searches worked, the results got merged, and the FAQ moved up to fill the empty spot. Three results, same as always.

I made up the kettle. I didn't make up the design. Merge whatever came back, return the top few, and you've built a service that can lose half of itself without anyone downstream noticing.

![Two situations side by side. A result list shows the same three documents when no safety notice exists and when the search that would find one timed out. An evidence manifest shows not_found and proceed for the first, timeout and defer for the second, and flags the policy as found by only one of two searches.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.02-semantic-and-retrieval-infrastructure/visual-1.png)

*The two lists on the left are identical. Only one of them is safe to act on.*

The previous post in my [context engineering series](https://substack.com/@soypetetech) was about keeping a search index in agreement with the systems it copies from. Say you did that perfectly. The notice is in there, it's current, and support is allowed to read it. You can still miss it.

**Retrieval** is the step that finds information for a model to use. My argument: **a retrieval service should return a record of what it looked for and what happened, not just what it found.**

## A list can't tell you what's missing

Think about what a caller can do with `[order, policy, FAQ]`. It can read three documents. It can't ask, "Did you check for a safety notice?"

That list is also the right answer sometimes. If no notice is on file, you'd get exactly the same three documents. So one list covers two situations:

- We searched everywhere we planned to, and no notice turned up.
- We didn't finish looking.

A bigger list won't fix it. Neither will better ranking.

## Say what you need before you search

The fix starts before the search does. I write a **plan**: the pieces of evidence this task needs. Each piece is a **slot**. For the kettle there are three:

| Slot | Who owns the answer | Where to look | If nothing turns up |
|---|---|---|---|
| Order | Order database | Look it up by ID | Stop |
| Return policy | Policy folder | Search by words and by meaning | Stop |
| Safety notice | Safety team | Search by words and by meaning | Fine, if we really looked |

Each way of searching is a **route**. Searching by words finds documents that share the customer's vocabulary. Searching by meaning can connect "send it back" with a notice that never uses those words. That's why one route going down matters: here, it was the only one that could find the notice.

The plan also sets limits, such as how old the evidence may be and which sources this person may read. Check those permissions before searching. If support can't read a source, don't search it and hide the results later. A hidden result can still leak through a count, a score, or how long the search took.

A model can help suggest the plan. Regular code should approve it. This works best for tasks with a known checklist, like a return. For an open question like "why is my bill higher?" nobody can list every slot up front.

## Return a manifest

What comes back is a **manifest**: one entry per slot, whether or not anything filled it. Here's what the [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.02-semantic-and-retrieval-infrastructure) prints for the safety notice while search by meaning is down:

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

When a slot is filled, the entry also names the document, its version, and the route that found it.

Filling a slot takes more than showing up in the results. Search by meaning returns the nearest things it has, even when none of them are any good. So a result counts only if it's the right kind of document, from the right source, about the right product, and above a minimum score for that route. Without that rule you'd almost never see `not_found`. Test the minimum score on your own questions. The one in the example is made up.

These are the outcomes I'd start with:

- `found`: evidence that fits the slot and is recent enough to use.
- `not_found`: every planned route finished, and nothing fit. That covers the index as of the time shown. It doesn't prove no notice exists.
- `unauthorized`: this person can't read the source the slot needs.
- `stale`: we found it, but it's too old for this task.
- `timeout`: we didn't finish looking.
- `invalid`: a route answered with something broken.
- `conflict`: two sources disagree.

Each one leads somewhere different. You retry a timeout. You refresh something stale. You ask a person about a conflict. Retrying `unauthorized` just gets you the same "no" faster.

## A filled slot can hide a dead search

Look at the policy in the picture. Search by words found it, so the slot says `found`. Search by meaning was down for that slot too. If you only record the winner, you've rebuilt the opening bug one level down.

So every entry lists every planned route, even when another one filled the slot. Then the plan decides how much that matters. The example turns each entry into one of four decisions. **Proceed** means the evidence is complete, not that the answer is yes. **Degrade** means answer, but say what wasn't checked. **Defer** means stop until the search can be finished. **Fail** means a retry won't help. Here `s` is the slot and `e` is its manifest entry:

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

`EveryRoute` is set on the safety slot. One notice in hand doesn't rule out a second, so that slot waits for both searches. The policy slot can live with one, as long as the answer says so. The worst decision in the manifest wins, so here the whole question is deferred.

The customer is still in the chat, so defer needs words: "I can't confirm yet that the kettle is safe to mail. Please don't ship it. I'll follow up." The plain list gives the assistant no reason to say that.

The example is small. The routes are fixed lookups with no real index or model, the timeout is injected, and it doesn't handle `conflict`. It reports how old the index is but doesn't act on it. It shows what the two return types can express, and nothing about how good any search is.

## Keep the scores in their lane

The manifest is also where I'd keep a score, labeled with the route that produced it. In the example, the policy scores 7.2 in the word search and 0.79 in the meaning search. Those numbers come from different scales, so 7.2 isn't nine times better. If you merge routes, write down the rule, including what happens when one is missing.

"Use whatever came back" is a rule too. It's just one nobody chose.

A score also can't tell you the source is right, current, or allowed. Those checks belong to the slot. So I'd track how often each required slot gets filled, not only how good the results look.

## Guidelines

1. **List the slots before you search.** For each one, name the source that owns the answer and whether "nothing" is acceptable.
2. **Decide what fills a slot.** Feed it the wrong product and a weak match, and check that you get `not_found`.
3. **Record every route, even on a filled slot.** Turn one route off and check that every slot that uses it says so.
4. **Check permission before the route runs.** Count the calls in a test. An unauthorized source should get zero.
5. **Decide what each outcome leads to.** Write down which ones retry, refresh, ask a person, or stop.
6. **Measure slots as well as results.** Track how often required slots get filled, next to search quality.

Try rule 3 this week. Turn off one of your search routes in a test environment and ask your assistant a question. If nothing in the response says so, your users will find the outage before you do.

Next in the [series](https://substack.com/@soypetetech): the evidence is in hand and the assistant wants to act on it. I'll look at who gets to say yes, and where that decision is kept when the conversation is gone.
