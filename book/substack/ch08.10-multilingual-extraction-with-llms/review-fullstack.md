# Full-stack engineer review — Your Accuracy Score Speaks One Language

**Would I finish it?** yes. The "$1.200" refund opener is a bug I could actually ship, and the Go gate is short enough to read in one go.
**Would I share it?** yes, with the teammate who owns our support-ticket triage feature and the PM who quotes one accuracy number in planning.

## What lands
- The opener. A valid number that passes the schema and is still wrong by a factor of 1,000 is exactly the kind of prod bug that gets past type checks.
- "Notice that 'too few cases' takes the same fallback path as 'failed.'" I would not have built it that way by default, and now I will.
- The Japanese dates case, six out of six and still a fallback, is the most memorable line in the post.
- The `switch` excerpt reads like a release gate I could put in CI.

## Where I got lost or rolled my eyes
- "Pick the route by measurement." Every option is listed and none is shown. I don't know what "language-aware preprocessing" would mean in my request handler.
- "Let the detector return several language tags or 'unknown.'" Which detector? What does my code do when it gets `["en","es"]`? Do I split the message, or route the whole thing to review?
- The opener never gets fixed. Is the fix a per-slice gate, or locale-aware number parsing before the value reaches the schema? I suspect it's both, and the post only argues for the first.
- "What to measure in each slice" and "Watch it drift" turn into long lists. "Push those corrections through to every index that copied the fact" is a whole project packed into one clause.
- `group(cases)` and `policy` are undefined in the excerpt. Fine since there's a repo link, but one line showing the `policy` map with its two thresholds would make the excerpt stand on its own.

## Missing for me
- Where the reviewed cases come from. Who labels 160 tickets, in which languages, and how long does that take? That's the real Monday cost and the post skips it.
- The runtime side of "fallback." In my service, does a failed slice mean the refund amount goes to a review queue instead of auto-approving? Spell out one concrete request path.
- A small sample of the gate's output (the per-slice table) so I can see what I'd paste into a release note.

## Top 3 edits (ranked)
1. Close the loop on the opener: show the code-switched ticket-amount slice failing the gate, and say what happens to that refund in production (held for human review, not auto-paid). Mention locale-aware parsing as the field-level fix.
2. Add two sentences on building the review set: how many cases per slice, who labels them, and that it's a recurring cost.
3. Cut "What to measure" down to the three metrics that matter most and move the rest to the repo README; show the gate's printed output instead.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
