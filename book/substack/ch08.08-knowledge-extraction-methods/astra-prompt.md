You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch08.08-knowledge-extraction-methods/post.md. The only other file you may
edit is book/substack/ch08.08-knowledge-extraction-methods/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch08.08-knowledge-extraction-methods/draft.md — the current draft and
   the reference for Miriah's voice.
3. book/substack/ch08.08-knowledge-extraction-methods/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews.
4. book/substack/ch08.08-knowledge-extraction-methods/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch08-knowledge-graphs-and-semantic-context/modules/ch08.08-knowledge-extraction-methods.md
   (and its .outline.md alongside it) — the book module the post is condensed from. Use
   it to check facts; do not copy it wholesale.

There are no author notes for this post: the "## Miriah's notes" sections at the end of
each review are empty on purpose, and the author has approved rewriting without them.
Apply the reviewers' edits that fit the post's single argument (choose an extractor per
field rather than one fashionable extractor for everything) and the guidelines. Do not
add any claim, number, or citation that is absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit
book/substack/ch08.08-knowledge-extraction-methods/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch08.08-knowledge-extraction-methods/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.08-knowledge-extraction-methods
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Pick an Extractor per Field, Not per Fashion
subtitle: <one sentence>
module: ch08.08-knowledge-extraction-methods
mood: professor
scheduled: 2027-01-18
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.

Second-pass instructions (these override anything above that conflicts):
- post.md already exists from an earlier rewrite. Rewrite from it and keep what works;
  improve the argument, concreteness and voice rather than rewording for its own sake.
- The series is being published out of book order. The post readers saw immediately
  before this one is "Your Ontology Is Not a Prompt" (book/substack/ch08.07-ontology-guided-information-extraction/post.md) and the next one is
  "Validated Is Not the Same as True" (book/substack/ch08.09-guardrails-for-extraction-validation/post.md). Read both. Fix the series
  bridge near the top and the "Next in the series" line at the end to match them, and
  remove any "last time"/"previous post" reference to a different post. Define any term
  that an earlier version assumed from a post readers have not seen yet.
- Keep the title, the existing image link, and the image itself unchanged.
- Edit only book/substack/ch08.08-knowledge-extraction-methods/post.md. Do not edit examples, images or
  other posts, and do not run git commands.
