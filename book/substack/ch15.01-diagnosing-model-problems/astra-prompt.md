You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch15.01-diagnosing-model-problems/post.md. The only other file you may
edit is book/substack/ch15.01-diagnosing-model-problems/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository (not GUIDELINES.md,
not SCHEDULE.md, not other modules, not the book manuscript, not the example code).

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch15.01-diagnosing-model-problems/draft.md — the current draft and
   the reference for Miriah's voice.
3. book/substack/ch15.01-diagnosing-model-problems/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews (full-stack, AI, and data engineer personas).
4. book/substack/ch15.01-diagnosing-model-problems/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch15-when-context-engineering-stops-working/modules/ch15.01-diagnosing-model-problems.md
   (and its .outline.md beside it) — the book module the post is condensed from. Use it
   to check facts; do not copy it wholesale.
6. book/examples/ch15.01-diagnosing-model-problems/ — the companion Go program the
   code excerpt must come from.

There are no author notes for this post: the "## Miriah's notes" sections at the end of
the reviews are empty on purpose, and the author has approved rewriting without them.
Apply the reviewers' edits that fit the post's single argument (prove the failure
belongs to the model, by testing the system's boundaries in order with a reproduced
failure and a run manifest, before you fine-tune or swap models) and GUIDELINES.md.
Skip reviewer suggestions that would widen the post into a second argument or that
would require claims, numbers, or citations that do not appear in the module. Do not
add any claim absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete. The post must stand
alone for a reader who has not seen the book or the previous post (no "as we saw in
Chapter N"), while keeping a one-line bridge from the previous post and to the next.
Keep it within the length range GUIDELINES.md sets.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.01-diagnosing-model-problems/diagram-1.png
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit book/substack/ch15.01-diagnosing-model-problems/diagram-1.mmd too; a short
code excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch15.01-diagnosing-model-problems/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.01-diagnosing-model-problems
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative, testable rules, each traceable to something the post argues.
Keep any numbers and citations exactly as the module supports them; do not add new
ones. Use absolute URLs only.

Start the file with:
---
title: Prove It's the Model Before You Fine-Tune
subtitle: <one sentence>
module: ch15.01-diagnosing-model-problems
mood: confused
scheduled: 2027-04-05
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
