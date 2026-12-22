You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch18.04-observability-evaluation-cost-control/post.md. Do not edit any
other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch18.04-observability-evaluation-cost-control/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch18.04-observability-evaluation-cost-control/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is the
   author's direction and overrides the reviewer when they conflict.
4. book/substack/ch18.04-observability-evaluation-cost-control/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch18-building-a-context-engineering-platform/modules/ch18.04-observability-evaluation-cost-control.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Apply every
item in Miriah's notes. Where reviewers disagree and Miriah's notes are silent,
prefer the change that makes the post more concrete.

The author approved this rewrite without notes; the notes sections are empty on purpose.
Treat the Top 3 edits from each review as the direction.

Already handled in the draft; don't undo or repeat these:
- The start time, and the comparison with the version in force when the run started.
- "Can't tell" for unlabeled runs, and which checks need a person.
- Listing every failed boundary, forbidden actions first.
- Fixing the permission filter before retesting "Read more," and the old-policy column.
- The caption calling the old version the first thing to check, and the rerun with v7.
- Who writes the manifest.
Still open from the Top 3 edits: none. Work on flow, voice and length. The draft is near the
1,600-word limit, so don't add sections.

This is the last post in the series. Keep the series close at the end (the return to the
first post's support bot, the thank-you, and the link to the book) and do not point to a
next post. Keep the statements that the cases were written to show the tradeoff.

The post must keep: at least one visual (see book/substack/GUIDELINES.md, "Visual")
embedded as a Markdown image link to its absolute raw GitHub URL (never a ```mermaid
block) with a one-line caption. The visual source is
book/substack/ch18.04-observability-evaluation-cost-control/visual-1.html, an
illustrated board. Leave the image and its source alone; if it should change, say so in
your summary. The post must also keep a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch18.04-observability-evaluation-cost-control/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.04-observability-evaluation-cost-control for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. The draft's numbers are printed by the made-up example; keep them
unchanged and keep saying they are made up. Use absolute URLs only.

Start the file with:
---
title: The Agent Is Optional. The Boundaries Aren't.
subtitle: <one sentence>
module: ch18.04-observability-evaluation-cost-control
mood: professor
scheduled: 2027-05-14
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
