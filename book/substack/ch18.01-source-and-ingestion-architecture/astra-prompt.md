You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch18.01-source-and-ingestion-architecture/post.md. Edit no other file.

The author approved this rewrite without notes; the notes sections are empty on purpose.
Treat the Top 3 edits from each review as the direction, except where the list below says they are done.

Already handled in the draft, the example, and the picture. Keep these points, and don't add
them a second time:
- A document that moves to HR and exports empty in the same run still gets its new readers.
  `check` reports text and readers separately; keep the paragraph that explains it.
- The embedding model is in the contract, and changing it forces a rebuild.
- Reader changes reach every chunk and summary, and `drift` checks them.
- The search-time permission check is the recommendation for sensitive sources.
- How to tell a listing finished, and that the example is only told.
- The store list was cut on purpose. Don't bring it back.
- The limits: no deletion deadlines, and the source version isn't used to reject older copies.

Still open from the Top 3 edits:
- None. A separate chunking version was rejected because the module doesn't name one.

Code blocks, printed output, and numbers in the draft match the example exactly. Copy them
unchanged. Keep the post at or under 1,600 words.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch18.01-source-and-ingestion-architecture/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch18.01-source-and-ingestion-architecture/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is the
   author's direction and overrides the reviewer when they conflict.
4. book/substack/ch18.01-source-and-ingestion-architecture/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch18-building-a-context-engineering-platform/modules/ch18.01-source-and-ingestion-architecture.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers disagree,
prefer the change that makes the post more concrete.

The post must keep: at least one visual (see book/substack/GUIDELINES.md, "Visual")
embedded as a Markdown image link to its absolute raw GitHub URL (never a ```mermaid
block) with a one-line caption. The visual is visual-1.png, built from visual-1.html. Leave the
image and its source alone; if what it shows should change, say so in your summary.
The post must also keep a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch18.01-source-and-ingestion-architecture/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.01-source-and-ingestion-architecture for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: The File Didn't Change. Who Can Read It Did.
subtitle: <one sentence>
module: ch18.01-source-and-ingestion-architecture
mood: broken
scheduled: 2027-05-07
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
