# Full-stack engineer review — Pipe Envelopes, Not Prose

**Would I finish it?** yes. The jacket refund opener is a bug I could ship next week, and the `Validate` function shows me the fix in code I can read.
**Would I share it?** yes, with the teammate who owns our RAG endpoint. I'd tell them to read up to the Go example and skim the rest.

## What lands
- The opening. "Nothing crashed. Every step did its job." That describes our retrieval service, which returns `string[]` to the prompt builder.
- The JSON envelope. It looks like a response DTO I already write, so the idea of keeping the metadata beside the payload makes sense right away.
- "A stage that times out returns an envelope that says so, not an empty string the next stage reads as 'nothing found.'" I have caused that exact bug with a `catch { return [] }`.
- Separate error types for stale, unauthorized, and partial. That maps straight onto log fields and alerts.

## Where I got lost or rolled my eyes
- "The envelope pipeline returns `ErrExpired` and makes zero model calls." Then what does the customer see? The post never says what the product does next: refetch the policy, show a fallback, or escalate. The rejection is "the whole point," but my users still need an answer.
- "Keep ... schema version beside the payload until the final assembly step." What reaches the model at the end? If assembly flattens everything to text anyway, I need to know which fields survive into the prompt, such as the expiry date.
- The mount table bullet ("backend, allowed operations, policy, consistency, how long the mount lives, and a call or token budget") is a long list with no example. The JSON helped a lot earlier, and this section has nothing like it.
- The dates got in my way. The policy "changed yesterday," but `expires_at` is 2026-08-06. I stopped to work out what "now" is supposed to be.

## Missing for me
- A Monday change for a TypeScript/Node service: the envelope as a type (or a zod schema) and one middleware-style validator between retrieval and the prompt builder.
- One example test fixture from "Test the seams," such as the timeout case written as a test, not only listed.
- Where the envelope lives on the wire. Is it my internal function return type, an HTTP response body, or a queue message?

## Top 3 edits (ranked)
1. Add two or three sentences after the `ErrExpired` result on what the product does with a typed error: refetch, fall back, or tell the user "I can't confirm the current policy."
2. Show what the final assembly step puts in the prompt. A short before/after where the expiry and source survive as text the model can see would close the loop with the opening.
3. Swap one bullet's worth of the mount-table prose for a five-line example entry. Also make the opener's "yesterday" match the timestamps, or say what `now` is.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
