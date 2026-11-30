# Full-stack engineer review — A Diagram Is Not a Contract

**Would I finish it?** yes. The empty-list-on-timeout opening is a bug I have shipped, so I wanted to see the fix.
**Would I share it?** yes. With my team's backend channel, before the next time someone says "it implements the interface, we're fine."

## What lands
- The opening. "An empty list means something else downstream: 'I searched and found nothing.'" A null-vs-error bug that turns into a confident wrong answer is the kind of prod failure I actually get paged for.
- The contract test output block. Three implementations, one suite, and the violations spelled out. I can copy that shape for my own retriever tests.
- The `ErrDeadline` snippet is short and makes the point well.
- "Do one thing means one coherent reason to change. It does not mean one function per service." That one is worth quoting in design reviews.
- The diagram's three separate failure edges into one fail-closed box. I stopped there, as the post intended.

## Where I got lost or rolled my eyes
- "They were articulated in McIlroy, Pinson, and Tague's 1978 foreword..." I skimmed the whole UNIX section. Two sentences of citation before I get anything I can use.
- "version skew (components quietly running incompatible versions of a shared format)" is defined twice, once in "Composition moves complexity" and again, word for word, in "The model is a stage." The second time made it feel like filler.
- "The fix was not a new interface. It was an adapter..." This is the Monday change, and it is the one thing the post describes instead of showing.
- `slow.Budget = time.Millisecond`: in my Go services, deadlines come in on `context.Context`. A request-struct budget field makes me wonder whether the contract holds when the caller cancels the context.
- The metrics list in "The model is a stage" is abstract. "Contract violations per component": counted where, and by what?

## Missing for me
- A 10–15 line adapter snippet: normalize the score, filter by `req.Sources`, wrap the timeout as `ErrDeadline`.
- The written contract itself, as a Go doc comment on the interface or a short table. The post lists seven properties but never shows what a team would check into the repo.
- Partial results: if one of two backends times out, is that an error or a degraded success? Here the post's own rule is unclear.

## Top 3 edits (ranked)
1. Show the `vector-contract` adapter code right after "The fix was not a new interface." It is the payoff, and it is the code I would copy.
2. Cut the UNIX section to two sentences and delete the duplicate version-skew definition.
3. Add a short example contract (a doc comment on `Retrieve`) and say how context cancellation and partial results map to it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
