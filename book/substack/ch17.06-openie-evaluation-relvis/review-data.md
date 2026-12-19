# Data engineer review — Same Output, Better Score. Blame the Grader.

**Would I finish it?** yes — this is a metric definition change reported as a business improvement.
**Would I share it?** yes — with anyone who puts a match rate on a slide, entity-matching people included.

## What lands
- "If it changes, you have a new measurement. You don't have a better extractor."
- Freezing the output and printing the pairs that flipped. That's how I diff a metric before and after a logic change.
- The picture works as a report format I could copy.

## Where I got lost or rolled my eyes
- "The fix is to ignore 'a,' 'an,' and 'the,' keep words that change the meaning, and give it a new version number." Earlier you showed me that `keep` sorts the words, so "Northwind audits Contoso" equals its reverse. This fix leaves that bug in place.
- I never see the fixed grader's score. The post opens with 0.20 and 0.80 and then stops, so I don't know what the honest number was.
- "Make sure a bad write can be undone." That's one clause for the hardest part. By the time I undo it, the fact is in an index and somebody's dashboard.

## Missing for me
- Versioning the reference set. Guideline 1 covers the grader only. If someone corrects two reference facts, the score moves for a third reason and nothing records it.

## Top 3 edits (ranked)
1. In the fix paragraph, add "and stop sorting the words," so both bugs shown in the post are fixed.
2. Run the repaired grader on the same frozen output and report its result in a sentence or a third row. By the post's own account it should keep the backups match and drop the two changed claims.
3. Extend guideline 1 to the reference set: print the grader version, reference-set version, and output ID beside each score. The picture already prints an output ID, so point to it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
