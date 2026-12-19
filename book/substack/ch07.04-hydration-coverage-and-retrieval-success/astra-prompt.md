You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch07.04-hydration-coverage-and-retrieval-success/post.md. The only other file you may
edit is book/substack/ch07.04-hydration-coverage-and-retrieval-success/diagram-1.mmd, and only if the diagram must change.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch07.04-hydration-coverage-and-retrieval-success/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch07.04-hydration-coverage-and-retrieval-success/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is
   empty on purpose: there are no author notes for this post, and the author has
   approved rewriting without them. Apply the reviewers' suggested edits that fit
   the post's single argument (retrieval success counts calls and only says
   dependencies are up; hydration coverage measures readiness instead by declaring
   required and optional slots before retrieval, counting a slot only when its
   contract passes, keeping a typed reason for every empty slot, computing coverage
   from the assembly manifest as required/optional pairs, and letting a policy gate
   stop or degrade the request) and GUIDELINES.md.
   Skip edits that would widen the post beyond that argument, and do not add any
   claim, number, citation, or example that is absent from the module.
4. book/substack/ch07.04-hydration-coverage-and-retrieval-success/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch07-context-is-a-query/modules/ch07.04-hydration-coverage-and-retrieval-success.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where
reviewers disagree, prefer the change that makes the post more concrete, as long
as it stays within what the module supports.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit book/substack/ch07.04-hydration-coverage-and-retrieval-success/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch07.04-hydration-coverage-and-retrieval-success/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.04-hydration-coverage-and-retrieval-success for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Every Call Succeeded. The Context Didn't.
subtitle: <one sentence>
module: ch07.04-hydration-coverage-and-retrieval-success
mood: confused
scheduled: 2027-01-11
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.

Second-pass instructions (these override anything above that conflicts):
- post.md already exists from an earlier rewrite. Rewrite from it and keep what works;
  improve the argument, concreteness and voice rather than rewording for its own sake.
- The series is being published out of book order. The post readers saw immediately
  before this one is "Fast Is Not Fresh" (book/substack/ch07.03-freshness-consistency-and-partial-failure/post.md) and the next one is
  "An Extracted Fact Is Only a Proposal" (book/substack/ch07.06-information-extraction-pipelines/post.md). Read both. Fix the series
  bridge near the top and the "Next in the series" line at the end to match them, and
  remove any "last time"/"previous post" reference to a different post. Define any term
  that an earlier version assumed from a post readers have not seen yet.
- Keep the title, the existing image link, and the image itself unchanged.
- Edit only book/substack/ch07.04-hydration-coverage-and-retrieval-success/post.md. Do not edit examples, images or
  other posts, and do not run git commands.
