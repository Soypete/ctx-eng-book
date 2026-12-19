You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch17.06-openie-evaluation-relvis/post.md. Edit no other
file. The visual source is visual-1.html, an illustrated board: leave visual-1.html and visual-1.png alone.

The author approved this rewrite without notes; the notes sections are empty on purpose. Treat the Top 3 edits from each review as the direction.

Already handled in the draft, the example and the picture after the reader reviews. Keep these;
don't undo or repeat them:
- The repaired grader fixes both bugs: it drops only "a", "an" and "the", and compares by position.
- Its real score, 0.40, and the test with two opposite pairs.
- The sorting bug is visible in the excerpt. The picture shows the reference ("want") line.
- The reference set version and output ID beside each score.
- Model graders, as a caution with no scores. Sampling pairs both graders accepted.
- "A match is not permission to save it" is already trimmed.
Still open from the Top 3 lists: none. Your job is flow, pace and voice.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch17.06-openie-evaluation-relvis/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch17.06-openie-evaluation-relvis/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is the
   author's direction and overrides the reviewer when they conflict.
4. book/substack/ch17.06-openie-evaluation-relvis/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch17-evaluating-ai-systems/modules/ch17.06-openie-evaluation-relvis.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Apply every
item in Miriah's notes. Where reviewers disagree and Miriah's notes are silent,
prefer the change that makes the post more concrete.

The post must keep: at least one visual (see book/substack/GUIDELINES.md, "Visual")
embedded as a Markdown image link to its absolute raw GitHub URL (never a ```mermaid
block) with a one-line caption. Keep its form. If what it shows must change, say in your summary what
should change and leave the image alone; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch17.06-openie-evaluation-relvis/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.06-openie-evaluation-relvis for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Same Output, Better Score. Blame the Grader.
subtitle: <one sentence>
module: ch17.06-openie-evaluation-relvis
mood: professor
scheduled: 2027-05-05
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.

Numbers printed by the example may stay only where the post says they come from a made-up
example. Do not claim the example proves anything about real models.
