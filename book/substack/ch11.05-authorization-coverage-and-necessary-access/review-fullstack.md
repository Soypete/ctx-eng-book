# Full-stack engineer review — Allowed Is Not the Same as Needed

**Would I finish it?** yes. The refund/`SELECT *` opening is a bug I have probably shipped, and the three-row output table hooked me.
**Would I share it?** yes. I'd send it to the backend lead on our support-chat feature, but I'd tell them to skip to the table and the Guidelines.

## What lands
- The opening: "Every one of those fields was authorized. The task needed three numbers." It names a real failure that no alarm catches.
- `order_totals(customer, last_n)` vs `SELECT *`. This is the one line that tells me what to change: give the agent narrow tools.
- The three-run table (select-star / plan-bounded / starved) makes the trade-off concrete in a few seconds.
- "Report unauthorized inclusion separately" is a rule I can put in CI today.
- The diagram's separate incident exit is clear. I stopped there, as promised.

## Where I got lost or rolled my eyes
- "You can get the first one perfect and still ship 197 fields of exposure per request." The 197 shows up before the 50x4 = 200 setup, so the first time I read it, it seemed to come from nowhere.
- "A task plan: a reviewed, versioned statement of what a task type needs." Okay, but what is it? YAML? A Go struct? A row in a table? Where does it live next to my route handlers? The post repeats "the plan" a dozen times and never shows me one.
- "Inside the scorer, `p` is the policy, `plan` is the task plan, and `r` is the report." The only code is the *evaluation* loop. The thing I'd actually ship (the gate plus projection in the tool) has no code.
- "When the scope changes materially... ask the user before widening it." What does "materially" mean in code, and what does that look like in a chat UI? It's a whole UX and latency question, and it gets one sentence.
- "That is fine for the claim it tests." This is professor voice. I don't need the caveat defended. Just tell me what's out of scope.

## Missing for me
- A 10-line task plan example (required slots, projection, row limit) and the tool signature that enforces it.
- How this relates to what I already have: Postgres column grants, views, row-level security, and the auth middleware that sets the actor. Is the "policy gate" a layer I add, or my existing RBAC?
- How to count "included items" in production logs, not just in a fixture. Do I log field names per prompt?
- A note on cost and latency: does progressive retrieval mean extra round trips per chat turn?

## Top 3 edits (ranked)
1. Replace or add to the scorer snippet with the Monday change: a small task-plan struct and an `order_totals` tool that applies its projection and row limit, with the policy gate in front of it. Keep the scorer as the second snippet.
2. Move the 197 number after the 50-orders-by-4-fields setup, or state the math where it first appears.
3. Add two sentences that place the policy gate against things readers already run (Postgres RLS/column grants, auth middleware), so "policy" isn't abstract.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
