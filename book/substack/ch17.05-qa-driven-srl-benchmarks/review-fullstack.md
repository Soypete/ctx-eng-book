# Full-stack engineer review — Right Answers Can Still Make a Wrong Record

**Would I finish it?** yes — I have shipped "return the key facts as JSON," so the opening got me. I skimmed the benchmarks section.
**Would I share it?** yes — with whoever designs our extraction schema.

## What lands
- "May" living in the questions and never in the answers. I hadn't seen that before.
- The picture: three green checks beside two red lost rows.
- "I would be very annoyed to switch models over a missing column."

## Where I got lost or rolled my eyes
- "One of them invents refunds." The other might too. Storing `Modal = "may"` doesn't help if the query for "which deposits were refunded" ignores that column. The post fixes the write and never mentions the read.
- "If you've ever prompted a model to 'return the key facts as JSON,' you've built this system." Mine has no questions in it. It goes from text to JSON in one call. I couldn't tell whether I should change my prompt to produce questions, or only write questions by hand for my test set.
- "Records that kept everything | 1 of 2 | 2 of 2." Going from 15 questions to 13 answers to 2 *sentences* switches units mid-table. The explanation comes after it, and I reread it twice.

## Missing for me
- The `qualified` record for the refund sentence. I see the broken row in detail but never the good one.
- The query that tells "may refund" apart from "refunded."

## Top 3 edits (ranked)
1. After the `flat` code, show the `qualified` record for the Billing sentence with `Modal` and `When` filled in. Add a sentence saying the reader must check `Modal` too, or the false refund comes back.
2. In "Three places to be wrong," tell people with a one-call JSON extractor what to do: write the questions by hand for a small test set, then check each answer and each stored field against them.
3. Put the unit in the table's row labels ("Questions asked," "Answers exactly right," "Sentences whose record kept everything") and move the explanation of the 2 above the table.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
