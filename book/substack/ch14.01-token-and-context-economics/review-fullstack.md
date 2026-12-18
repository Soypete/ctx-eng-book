# Full-stack engineer review — Price the Answer, Not the Prompt

**Would I finish it?** yes — the opening hit a dashboard argument I have had, and the Go admission check is something I could port to my prompt builder this week.
**Would I share it?** yes — with my team lead and whoever owns the LLM line item, because "cost per call is the wrong unit" is the argument I keep losing in budget meetings.

## What lands
- The opening: "The invoice and the review queue live on different dashboards." That is exactly why nobody connects the two.
- "Fail explicitly when required evidence doesn't fit." I have shipped silent truncation (slice the history array until it fits). Calling it "answers a different question than the one you asked, and nothing in your logs says so" made me want to go check.
- The Go snippet is short and readable, and the caption under the diagram tells me the one thing to notice.
- Guideline 3 (record a pricing version with every cost observation) is cheap to do and I had never thought of it.

## Where I got lost or rolled my eyes
- "The lean policy is cheaper per call and ... much more expensive per success." Show me the numbers. The example has them, but the post makes me click through to see "much." One small table would make the whole argument stick.
- "divided by the tasks that reached a successful terminal outcome." How does my service know a task succeeded? In a chat feature I get a thumbs-up at best. The post assumes outcome labels exist, and for most product teams that is the hard part.
- "Some serving stacks can reuse a prompt prefix." If you mean prompt caching on the hosted APIs, say so. That is the most concrete money-saving change in the post and it reads like an aside.
- "admission boundary" plus "assembler" plus "terminal outcome" is three new terms in a row. I followed, but "assembler" is just "the function that builds the prompt."

## Missing for me
- What to log per request so I can compute this later: task ID, attempt number, input/output tokens, pricing version, outcome, whether a human touched it. A five-field log line would be my Monday change.
- How to put a dollar figure on human review (minutes per ticket times loaded hourly rate?) so it can sit in the same numerator as tokens.
- The optional-item loop. The post describes it but only shows the required loop, and the drop reporting is the part I would actually wire into my logs.

## Top 3 edits (ranked)
1. Put the example's lean vs. full results in a small table: cost per call, failures, review cost, cost per success. Turns "much more expensive" into a number.
2. Add a short "what to record per request" block (the log fields above) and one sentence on where outcome labels come from when you don't have a validator.
3. Name prompt caching explicitly in "Fit is not usefulness" and say what to do: keep stable instructions first so the cached prefix actually hits.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
