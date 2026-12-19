You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch18.02-semantic-and-retrieval-infrastructure/post.md. Edit no other file.

The author approved this rewrite without notes; the notes sections are empty on purpose.
Treat the Top 3 edits from each review as the direction, except where the list below says they are done.

Already handled in the draft, the example, and the picture. Keep these points, and don't add
them a second time:
- Every entry lists every planned route, including on filled slots, and a dead route changes
  the decision. Keep the section that says so.
- What fills a slot: kind, source, product, and a tested minimum score per route.
- `not_found` covers the index as of a given time and doesn't prove nothing exists.
- One full manifest entry as JSON, and the message the customer sees on defer.
- The approach fits tasks with a known checklist, not open-ended questions.
- The limits: no `conflict`, an injected timeout, and an index age that is reported but not acted on.

Still open from the Top 3 edits:
- Optional (data engineer): one sentence linking `index_as_of` to the previous post's measure
  of how long a source change takes to reach search.

Code blocks, printed output, and numbers in the draft match the example exactly. Copy them
unchanged. Keep the post at or under 1,600 words.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch18.02-semantic-and-retrieval-infrastructure/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch18.02-semantic-and-retrieval-infrastructure/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is the
   author's direction and overrides the reviewer when they conflict.
4. book/substack/ch18.02-semantic-and-retrieval-infrastructure/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch18-building-a-context-engineering-platform/modules/ch18.02-semantic-and-retrieval-infrastructure.md — the book module the post is condensed from. Use it to check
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
book/examples/ch18.02-semantic-and-retrieval-infrastructure/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.02-semantic-and-retrieval-infrastructure for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Half the Search Was Down. The List Looked Fine.
subtitle: <one sentence>
module: ch18.02-semantic-and-retrieval-infrastructure
mood: confused
scheduled: 2027-05-10
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
