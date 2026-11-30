# Full-stack engineer review — A Green Span Is Not a Receipt

**Would I finish it?** yes — the refund incident is a bug I have literally shipped, and the five-reasons list kept me reading.
**Would I share it?** yes — with the backend lead who owns our support-bot tool handlers, and in the #incidents channel after our next "the bot said it did X" ticket.

## What lands
- The opening. "The trace was accurate about what happened. It just answered a different question" is exactly the argument I lose with PMs.
- The five missing-document reasons, each mapped to a different fix ("indexing problem ... permissions ... sync job ... ranker ... prompt layout"). That is a triage checklist I can paste into a runbook.
- "Keyed by operation, you see one refund that succeeded on the second try." The rolling-deploy example is real; we redeploy mid-retry constantly.
- The diagram. I stopped there, and it is the thing I'd screenshot.
- "A lineage store that duplicates production data is a second database with worse access controls." Good line, and it heads off the first thing my security team would say.

## Where I got lost or rolled my eyes
- "The OK status meant the model asked for that tool and the call into the application returned." Why would my handler return OK before the provider responded? Say plainly that the handler was fire-and-forget or wrapped the enqueue, not the charge. Otherwise it reads like the bug is just bad code, not a lineage gap.
- "Ambiguous ... reconcile by idempotency key." Reconcile how? Poll the provider by key? A background job? Who flips ambiguous to succeeded, and what does the customer see in the meantime? This is the Monday question and the post skips it.
- The `Classify` snippet. Out of context, a `switch` where one case returns and the others mutate `effect` is confusing; I can't tell there's a loop over attempts. Show the `for` line, or drop to the three-line rule.
- "Counterfactual replay" and "incident drill" feel like a different, more abstract post. I skimmed that section.

## Missing for me
- The actual shape of the manifest and the operation record: a Go struct or a Postgres table with columns (`operation_id`, `idempotency_key`, `state`, `provider_receipt`, `template_version`, ...). I want to know what to migrate.
- Cost: how many rows per request, and does writing this sit on my latency path or go async?
- Where the five outcomes get recorded in a typical RAG search box: inside the retriever, or in the prompt builder?

## Top 3 edits (ranked)
1. Add a small schema (struct or table) for the per-call manifest and the per-operation record, right after "So for each model call I want a small record." That turns the post into Monday work.
2. Spell out reconciliation of an ambiguous call in two or three sentences: who checks the provider, by which key, and what the user is told until it resolves.
3. Fix the `Classify` snippet so the loop over attempts is visible, and clarify in the opener why the tool handler returned OK without a receipt.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
