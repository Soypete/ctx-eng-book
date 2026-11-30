# Full-stack engineer review — Price the Assertion, Not the Call

**Would I finish it?** yes. The opening slide is a meeting I've sat through, and the Go snippet showed up before I lost patience.
**Would I share it?** yes, with the tech lead and the PM who keep forwarding "LLM cost per 1K tokens" spreadsheets.

## What lands
- "Comparing the cost of a ruler with the cost of a surveyor." I'll steal that line for the next planning meeting.
- The cost formula is boring like a Postgres schema is boring, which means I could turn it into a spreadsheet this afternoon.
- `Rank` returning an error when the contracts differ is the best idea in the post. It's a type check on the argument itself.
- "Anyone who gives you the crossover point without asking about your data is selling a slogan." Fair.

## Where I got lost or rolled my eyes
- "With the invented numbers, three things fall out." Which numbers? I'm told the small model loses and the LLM wins on a short pilot, but I never see a single figure. Show me the table, even if it's fake.
- "A cheap call that produces invalid, unsupported, or unreviewable output has not produced cheap context." The point is right, but I've already agreed with it twice by this paragraph.
- The evaluation section ("arguments, the direction, qualifiers, time, and provenance... slice by document type, language, length, and rare classes") reads like a research checklist. I have one supplier-PDF parser and no annotators. What's the smallest eval I can stand up?
- `if accepted == 0 { return 0 }` means a candidate that accepts nothing costs $0 per assertion. In my code review that would be a bug: a method that never works would rank first. Return `+Inf` or an error.

## Missing for me
- A small output table from the example: three candidates by two horizons, cost per accepted assertion. That one table would do more than the three bullets.
- Where `AcceptRate` and the review cost come from in a real service. Is it a column on my extraction-results table, the count of rows reviewers approved, a metric I emit?
- A concrete shape for "record which extractor version produced each assertion," like one row with `extractor_version`, `source_doc_id`, `span`. That's the Monday change and it's only one sentence now.
- Latency. It's mentioned once. For a user-facing extraction step, p95 is a hard constraint, not a column.

## Top 3 edits (ranked)
1. Add the numbers: a small table of the example's output (cost per call vs. cost per accepted assertion, pilot vs. stable horizon). The post's whole claim is "the cheap call isn't cheapest," and right now I have to take that on faith.
2. Fix or explain the `accepted == 0` → `0` return. As written, the snippet undercuts the argument it illustrates.
3. Turn guideline 6 into something I can paste: a provenance row or struct, plus a minimum viable eval ("50 real docs, label the contract, track accept and review rate").

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
