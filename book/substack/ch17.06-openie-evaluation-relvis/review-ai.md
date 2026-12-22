# AI engineer review — Same Output, Better Score. Blame the Grader.

**Would I finish it?** yes — "the score went from 0.20 to 0.80" and nobody touched the model is the best opening of an eval post I've read lately.
**Would I share it?** yes — with whoever owns our eval harness.

## What lands
- "**the grader is part of the experiment.**" Obvious once said, and routinely ignored.
- Reading flips beside the source. That's a workflow I can add this week.
- Swapped who and whom, caught because the words get sorted.

## Where I got lost or rolled my eyes
- "the code that decides when an extracted tuple counts as the same fact." In my shop that's usually another model, not a stopword list. A model judge fails in this same way, its version is a prompt plus a model, and it can flip with no change at all. The post never mentions one.
- "The fix is to ignore 'a,' 'an,' and 'the,' keep words that change the meaning, and give it a new version number." That leaves the sorting bug from three paragraphs earlier in place. Northwind still audits Contoso both ways.
- "Read the flips" as the safeguard. Flips show only where the graders disagree. If both accept a bad pair, nobody looks.

## Missing for me
- The reference tuple. The picture prints `source` and `got`, but a match is between `got` and the reference.
- The ending of the story. After the fix, what's the honest score? By the post's own counts it's one exact match plus one fair flip, 2 of 5.

## Top 3 edits (ranked)
1. Add a short paragraph on model judges: the version is the prompt, the model, and the settings. Run the same frozen output through twice to see whether it flips by itself, and use the same opposites test.
2. Finish the fix. Say it must also compare each position separately so order counts, then give the resulting 2 of 5, if the example confirms it, and note it's lower than 0.80 and more honest.
3. Add a `want` line to each pair in the picture, and one sentence under it: also sample pairs both graders accepted, because flips can't show shared mistakes.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
