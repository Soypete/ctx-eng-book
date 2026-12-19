# Full-stack engineer review — Same Output, Better Score. Blame the Grader.

**Would I finish it?** yes — 0.20 to 0.80 with nothing changed is a great first line.
**Would I share it?** yes — with anyone who has put an eval score in a slide.

## What lands
- `ignored = words("a an the is are does do not may")`. The bug is right there and looks harmless.
- "Flip" is a useful word, and the picture shows exactly what to print.
- The closing task: give your grader two opposite sentences. I can do that today.

## Where I got lost or rolled my eyes
- "The fix is to ignore 'a,' 'an,' and 'the,' keep words that change the meaning, and give it a new version number." That doesn't fix the hole from the section before. If `keep` still sorts the words, "Northwind audits Contoso" still equals "Contoso audits Northwind." A reader who follows this fix ships a grader that fails the post's own guideline 4.
- "`keep` also sorts the words." The second bug lives in a function I can't see. The comment in the excerpt only says "wants the same words," so I had to take it on trust.
- I never learn the honest score. The post says one of the three new matches is fair, then moves on.

## Missing for me
- The fixed grader as code, beside the broken one.
- "Count how it failed" and "A match is not permission to save it" both read like lists from a different post. I'd trim the second, since the guidelines repeat it.

## Top 3 edits (ranked)
1. Rewrite the fix to cover both bugs: drop only "a," "an," and "the," *and* compare position by position without sorting. Name the swapped-companies pair as the test that proves the second half.
2. Finish the story with the corrected score. By the post's own count, one exact match plus one fair flip makes 2 of 5, or 0.40. Confirm it with the example, then say it plainly: higher than 0.20, and nowhere near 0.80.
3. Show the line of `keep` that sorts, or add a comment to the excerpt saying it ignores word order, so both bugs are visible in the code.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
