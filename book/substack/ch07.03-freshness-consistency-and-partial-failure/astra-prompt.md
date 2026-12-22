You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch07.03-freshness-consistency-and-partial-failure/post.md. The only other file you may
edit is book/substack/ch07.03-freshness-consistency-and-partial-failure/diagram-1.mmd, and only if the diagram must change.
Do not edit any other file (not the draft, the reviews, the code under
book/examples/, the schedule, the guidelines, or the book manuscript).

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch07.03-freshness-consistency-and-partial-failure/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch07.03-freshness-consistency-and-partial-failure/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review is
   empty on purpose: there are no author notes for this post, and the author has
   approved rewriting without them. Apply the reviewers' suggested edits that fit
   the post's single argument (freshness, consistency, and partial failure are
   policy decisions the application makes before anything is serialized into the
   prompt: it checks each input's times against a per-task freshness policy, reads
   the authority for fields that gate actions, classifies each lookup's outcome,
   retries under one deadline, degrades only optional inputs to a reduced behavior
   defined ahead of time, and resolves contradictions by the authority rule instead
   of asking the model to sort them out) and GUIDELINES.md.
   Skip edits that would widen the post beyond that argument, and do not add any
   claim, number, citation, or example that is absent from the module.
4. book/substack/ch07.03-freshness-consistency-and-partial-failure/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch07-context-is-a-query/modules/ch07.03-freshness-consistency-and-partial-failure.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.
6. book/examples/ch07.03-freshness-consistency-and-partial-failure/ (main.go, main_test.go, README.md) — the companion code.
   Any code excerpt in the post must match it exactly.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where
reviewers disagree, prefer the change that makes the post more concrete, as long
as it stays within what the module supports.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.03-freshness-consistency-and-partial-failure/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit book/substack/ch07.03-freshness-consistency-and-partial-failure/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch07.03-freshness-consistency-and-partial-failure/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.03-freshness-consistency-and-partial-failure for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. The post must
stand alone (no "as we saw in Chapter N"), keep the bridge from the previous post
(context assembly pipelines and the manifest) and to the next, and stay within
900–1,600 words.

Start the file with:
---
title: Fast Is Not Fresh
subtitle: <one sentence>
module: ch07.03-freshness-consistency-and-partial-failure
mood: confused
scheduled: 2027-01-08
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.

Second-pass instructions (these override anything above that conflicts):
- post.md already exists from an earlier rewrite. Rewrite from it and keep what works;
  improve the argument, concreteness and voice rather than rewording for its own sake.
- The series is being published out of book order. The post readers saw immediately
  before this one is "Concatenation Is Not a Pipeline" (book/substack/ch07.02-context-assembly-pipelines/post.md) and the next one is
  "Every Call Succeeded. The Context Didn't." (book/substack/ch07.04-hydration-coverage-and-retrieval-success/post.md). Read both. Fix the series
  bridge near the top and the "Next in the series" line at the end to match them, and
  remove any "last time"/"previous post" reference to a different post. Define any term
  that an earlier version assumed from a post readers have not seen yet.
- Keep the title, the existing image link, and the image itself unchanged.
- Edit only book/substack/ch07.03-freshness-consistency-and-partial-failure/post.md. Do not edit examples, images or
  other posts, and do not run git commands.
