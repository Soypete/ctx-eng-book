# AI engineer review — Right Answers Can Still Make a Wrong Record

**Would I finish it?** skim — the policy-becomes-an-event bug is real, but I stopped trusting the scoring halfway through.
**Would I share it?** no — not until it explains how a question gets graded.

## What lands
- "I would be very annoyed to switch models over a missing column."
- Right answers, wrong row. The picture makes it obvious, including where "may" lives.

## Where I got lost or rolled my eyes
- "Questions asked | 13 of 15." Matched how? "Who may refund something?" and "Who can issue refunds?" ask the same thing. Question matching is the hardest part of this method, and the post says nothing about it. It matters more here because "may" lives *only* in the question. A forgiving question match would lose it before conversion starts.
- 13 of 15 counts misses only. My extractors also invent things. A made-up question with a fluent answer doesn't show up anywhere in this table.
- "The bug is three lines long." The function shown is seven lines, and the bug is one of them.
- "If you've ever prompted a model to 'return the key facts as JSON,' you've built this system." Not quite. My system goes straight to JSON and never writes questions. Do I change my extractor, or only how I grade it?

## Missing for me
- The bridge to structured outputs. I'd reach for a schema with a required modality field first. What do the questions give me beyond that?

## Top 3 edits (ranked)
1. After the score table, add two or three sentences on how the example decides a question counts as asked, and state that "who may" and "who did" must not match.
2. Add an "invented" case to "Three places to be wrong": a question or answer the sentence doesn't support. Say the table measures missed questions, not extra ones.
3. Right after the JSON line in the opening, tell readers who extract straight to JSON how to use this: write the questions for a small test set by hand, then check whether each answer, and each "may," has a field in the schema.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
