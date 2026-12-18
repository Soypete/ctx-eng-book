You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch08.04-knowledge-graph-tradeoffs/post.md. The only other file you may
edit is book/substack/ch08.04-knowledge-graph-tradeoffs/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file, and do not run git commit or push.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
the three reviews are empty on purpose: the author approved rewriting without her notes.
Instead, apply the reviewers' edits that fit the post's single argument and
book/substack/GUIDELINES.md. Skip reviewer suggestions that would broaden the post into a
second argument, and do not add any claim, number, citation, or example that is absent
from the book module named below.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch08.04-knowledge-graph-tradeoffs/draft.md — the current draft and the
   reference for Miriah's voice.
3. book/substack/ch08.04-knowledge-graph-tradeoffs/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews (their Miriah's notes sections are empty; see
   above).
4. book/substack/ch08.04-knowledge-graph-tradeoffs/editor-review.md — flow and cohesion
   findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch08-knowledge-graphs-and-semantic-context/modules/ch08.04-knowledge-graph-tradeoffs.md
   (and its .outline.md alongside) — the book module the post is condensed from. Use it
   to check facts; do not copy it wholesale.
6. book/examples/ch08.04-knowledge-graph-tradeoffs/ — the companion Go program the code
   excerpt must come from.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete, provided it stays within
the module's claims.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.04-knowledge-graph-tradeoffs/diagram-1.png),
never a ```mermaid block, with a one-line caption; if you change what the diagram shows,
edit book/substack/ch08.04-knowledge-graph-tradeoffs/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch08.04-knowledge-graph-tradeoffs/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.04-knowledge-graph-tradeoffs
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules, each traceable to something the post argues. Keep any numbers and
citations exactly as the module supports them; do not add new ones. Use absolute URLs
only. The post must stand alone (no "as we saw in Chapter N") and stay within
900–1,600 words of body text.

Start the file with:
---
title: Make Your Knowledge Graph Earn Its Keep
subtitle: <one sentence>
module: ch08.04-knowledge-graph-tradeoffs
mood: professor
scheduled: 2027-01-04
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
