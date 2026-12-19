You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch17.04-reliability-metrics-and-failure-budgets/post.md. Do not edit any other file.
The visual source is book/substack/ch17.04-reliability-metrics-and-failure-budgets/visual-1.html; leave it and visual-1.png alone.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch17.04-reliability-metrics-and-failure-budgets/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch17.04-reliability-metrics-and-failure-budgets/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is the
   author's direction and overrides the reviewer when they conflict.
4. book/substack/ch17.04-reliability-metrics-and-failure-budgets/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch17-evaluating-ai-systems/modules/ch17.04-reliability-metrics-and-failure-budgets.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

The author approved this rewrite without notes; the notes sections are empty on purpose. Treat the Top 3 edits from each review as the direction.

Review points already handled in the draft, example and picture. Don't undo or repeat them:
- `decide` returns every alarm that fired. Don't describe it as first-match or ordered.
- Day 3's refund is found by comparing the payment log with the permission records, separate from the check that let it through.
- Day 6 had 8 confirmed failures and 16 unjudged requests. The text admits the alarm depends on the 16, says why restoring is still reasonable, and gives the later labels (18, 1.8 times the pace, 6 back in the budget).
- The judging deadline, comparing versions at the same age, restating the day, judge error, `o.Rate(d)` and `o.FastRate` are all explained.
Top 3 edits still open: none. What's left is flow, voice and tightening.

Keep the post between 900 and 1,600 words, counting code and tables.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Apply every
item in Miriah's notes. Where reviewers disagree and Miriah's notes are silent,
prefer the change that makes the post more concrete.

The post must keep: at least one visual (see book/substack/GUIDELINES.md, "Visual")
embedded as a Markdown image link to its absolute raw GitHub URL (never a ```mermaid
block) with a one-line caption. It is an illustrated board: keep its form and leave the image alone.
If what it shows should change, say so in your summary. Also keep a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch17.04-reliability-metrics-and-failure-budgets/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.04-reliability-metrics-and-failure-budgets for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones.
Numbers printed by the companion example may stay if the post says they come from an invented example. Use absolute URLs only.

Start the file with:
---
title: Your Failure Budget Can't Buy an Unauthorized Refund
subtitle: <one sentence>
module: ch17.04-reliability-metrics-and-failure-budgets
mood: mean
scheduled: 2027-04-30
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
