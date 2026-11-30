You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch13.04-loops-retries-and-bounded-autonomy/post.md. The only other file you may
edit is book/substack/ch13.04-loops-retries-and-bounded-autonomy/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file, do not run git commit or push, and do not
contact any external service.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch13.04-loops-retries-and-bounded-autonomy/draft.md — the current draft (if
   post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch13.04-loops-retries-and-bounded-autonomy/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Each ends with a "## Miriah's notes" section.
   For this post those sections are intentionally empty: there are no author notes. The
   author has explicitly approved rewriting without them. Apply the reviewers' edits that
   fit the post's single argument (a production agent loop needs a definition of progress,
   a classification for every outcome, budgets, and a terminal state chosen by software,
   not the model) and that comply with GUIDELINES.md. Skip reviewer suggestions that would
   widen the post beyond that argument, and never add claims, numbers, or citations that
   are absent from the book module.
4. book/substack/ch13.04-loops-retries-and-bounded-autonomy/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch13-agents-are-workflows/modules/ch13.04-loops-retries-and-bounded-autonomy.md
   (and its .outline.md beside it) — the book module the post is condensed from. Use it to
   check facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete, as long as the module
supports it.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.04-loops-retries-and-bounded-autonomy/diagram-1.png),
never a ```mermaid block, with a one-line caption; if you change what the diagram shows,
edit diagram-1.mmd too. A short code excerpt (15 lines or fewer, fenced and
language-tagged) taken verbatim from book/examples/ch13.04-loops-retries-and-bounded-autonomy/
with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.04-loops-retries-and-bounded-autonomy
for the full program (never paste the whole program). A "## Guidelines" section of 3–7
imperative, testable rules, each traceable to something the post argues. Keep any numbers
and citations exactly as the module supports them; do not add new ones. Use absolute URLs
only. The post must stand alone (no "as we saw in Chapter N"), stay within the length
GUIDELINES.md sets, keep the bridge from the previous post (durable execution) and toward
the next, and keep Miriah's first-person voice from the draft.

Start the file with:
---
title: Your Agent Loop Needs an Exit Policy
subtitle: <one sentence>
module: ch13.04-loops-retries-and-bounded-autonomy
mood: broken
scheduled: 2027-03-15
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
