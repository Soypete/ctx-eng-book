# Full-stack engineer review — Concatenation Is Not a Pipeline

**Would I finish it?** yes. The refund-policy-lost-to-tickets opener is a bug I have probably shipped, and the sections are short enough to keep moving.
**Would I share it?** yes. I'd send it to the teammate who owns our RAG search box and the "build prompt" function nobody wants to touch.

## What lands
- "a failed lookup looks exactly like a lookup that found nothing." That's my `catch { return [] }`, exactly. The typed-outcome list (`ok`, `empty`, `timeout`...) is something I can turn into a TS union type on Monday.
- "four different bugs with four different owners." That framing will win the argument with my PM.
- The budgeting loop is short and the comment "A source can only spend its own reservation, never the policy's" says what the code does.
- The manifest JSON is small enough to read at a glance, and the Guidelines are written as tests, which is how I'd actually adopt this.

## Where I got lost or rolled my eyes
- "if spent + cost > spec.token_budget or used + cost > limit" uses `spent`, `used`, and `limit`, but the post defines only `res`, `spec`, and `entry`. I had to guess that `limit` is the global budget and `used` is the running total across sources.
- "Each line of the plan names:" is followed by a bullet list, but I never see a plan line. I'd want one literal object (source, tenant, required, timeout_ms, max_tokens, on_failure) more than the prose.
- "Sometimes the reliable output is no prompt at all." Fine, but what does my endpoint return then? A 503? A canned "I can't check refunds right now"? The user-facing side of `stop` gets one sentence.
- "its timeout and freshness limit" — per-source timeouts are mentioned, but not whether sources run concurrently or how they fit under the request's total latency budget. In my service that's the first thing that breaks.

## Missing for me
- A plan line written out as code or JSON, next to the manifest.
- Where the manifest goes: a log line, a table, a trace span? How big is it per request, and does it hold PII from tickets? Without that, "emit a manifest" isn't something I can implement yet.
- Why the context hash matters (replay? cache key? diffing?). It's listed but never explained.
- A note that the pattern isn't Python-specific. Most of my stack is TS and Go.

## Top 3 edits (ranked)
1. Define `spent`, `used`, and `limit` in the sentence before the loop (or rename them, e.g. `source_spent`, `total_used`, `total_limit`) so the snippet reads without guessing.
2. Show one retrieval-plan entry as a literal object beside the manifest example, so the plan feels as concrete as the output.
3. Add two sentences on operating it: what the caller receives on `stop`, and where the manifest is stored (trace span or log, with ticket text redacted).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
