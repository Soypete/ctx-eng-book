You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch08.07-ontology-guided-information-extraction/post.md. The only other file you may
edit is book/substack/ch08.07-ontology-guided-information-extraction/diagram-1.mmd, and only if the diagram must change.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch08.07-ontology-guided-information-extraction/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch08.07-ontology-guided-information-extraction/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is
   intentionally empty for this post: there are no author notes. The author has
   approved rewriting without them. Apply the reviewers' edits that fit the post's
   single argument and the guidelines, and skip any that would broaden the post's
   scope. Do not add claims, numbers, or citations that are absent from the module.
4. book/substack/ch08.07-ontology-guided-information-extraction/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch08-knowledge-graphs-and-semantic-context/modules/ch08.07-ontology-guided-information-extraction.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Since there
are no author notes, where reviewers disagree prefer the change that makes the post
more concrete while staying within what the module supports.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit book/substack/ch08.07-ontology-guided-information-extraction/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch08.07-ontology-guided-information-extraction/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.07-ontology-guided-information-extraction for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Your Ontology Is Not a Prompt
subtitle: <one sentence>
module: ch08.07-ontology-guided-information-extraction
mood: professor
scheduled: 2027-01-15
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.

Second-pass instructions (these override anything above that conflicts):
- post.md already exists from an earlier rewrite. Rewrite from it and keep what works;
  improve the argument, concreteness and voice rather than rewording for its own sake.
- The series is being published out of book order. The post readers saw immediately
  before this one is "An Extracted Fact Is Only a Proposal" (book/substack/ch07.06-information-extraction-pipelines/post.md) and the next one is
  "Pick an Extractor per Field, Not per Fashion" (book/substack/ch08.08-knowledge-extraction-methods/post.md). Read both. Fix the series
  bridge near the top and the "Next in the series" line at the end to match them, and
  remove any "last time"/"previous post" reference to a different post. Define any term
  that an earlier version assumed from a post readers have not seen yet.
- Keep the title, the existing image link, and the image itself unchanged.
- Edit only book/substack/ch08.07-ontology-guided-information-extraction/post.md. Do not edit examples, images or
  other posts, and do not run git commands.
