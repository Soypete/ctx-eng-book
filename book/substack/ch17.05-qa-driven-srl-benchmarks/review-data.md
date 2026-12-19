# Data engineer review — Right Answers Can Still Make a Wrong Record

**Would I finish it?** yes — it's a lossy schema mapping, and I've shipped a few.
**Would I share it?** yes — with people landing LLM-extracted JSON in our warehouse.

## What lands
- "There's no error, because nothing failed. The data just had nowhere to go." Best line in the post.
- The picture. I got the whole argument from the two red rows.
- "I would be very annoyed to switch models over a missing column."

## Where I got lost or rolled my eyes
- "A bad conversion needs a column." Half true. Add a `Modal` column, and the query that asks "which deposits were refunded" still returns this row unless somebody filters on it. Every existing consumer is just as wrong as before.
- "Records that kept everything | 1 of 2 | 2 of 2." The rows above count questions and this one counts sentences. The note explains it, but I had to go back and reread to work out where 13 went.
- "The bug is three lines long." The bug is one assignment. I went looking for the other two.

## Missing for me
- What to do with rows already stored without "may." Adding a column leaves old rows empty, and empty looks like "no condition." They need re-extraction from the source.
- A document ID and version beside the offsets. Offsets into a file that has since been edited point at the wrong words.

## Top 3 edits (ranked)
1. After the results table, add a short paragraph: storing "may" only helps if readers use it. Show one filter that excludes "may" rows from "what was refunded," or say policies and completed events belong in separate tables.
2. In the table, label the units in the first column ("Questions asked," "Answers exactly right," "Sentences whose record kept everything") and say that 2 of the 5 sentences reached the last stage.
3. Where offsets are introduced, add the document ID and version to what gets stored, and one sentence on re-extracting old rows after you add a column.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
