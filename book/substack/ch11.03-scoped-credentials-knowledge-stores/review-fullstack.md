# Full-stack engineer review — Your Agent Doesn't Need the API Key

**Would I finish it?** yes — the 401-leaks-the-header opener is a bug I could ship next sprint, and the diagram plus the redemption code kept me going.
**Would I share it?** yes — with the teammate who wired our support chatbot's tool calls, though with a caveat about third-party APIs.

## What lands
- The opener. "The error message includes the request headers" is exactly how this happens in real code: someone returns `err.Error()` as the tool result.
- "The model does not need to read a secret to ask for an authorized operation. It needs to say 'read ticket 42.'" One line, and the whole design follows from it.
- The diagram caption, "the model's only arrows are in and out of the host", is a picture I can redraw on a whiteboard.
- "A one-time token that the API happily accepts twice is a two-time token." Memorable and true.
- The test list (secret never in results or the audit log, the 50-goroutine race, outage returns no data) is something I could copy into a ticket.

## Where I got lost or rolled my eyes
- "That is the product promise: engineered context, not credential memory." That's a slogan, not a sentence. Cut it.
- "It is tempting to call this component a 'knowledge store.' That name is a trap." I have never called a vault a knowledge store. This answers a question I didn't ask.
- `strings.HasPrefix(resource, g.Resource)`: a grant for `tickets/4` also matches `tickets/42`. Either that's a bug in the example or it needs a comment saying why it's safe. I'd notice it, so readers will too.
- "Prefer handles over handing out the secret itself... A grant the resource server does not check is documentation." Most of my calls go to Stripe, Zendesk, or GitHub, and they only accept their own static key. I can't make them honor broker handles. The post never says what to do then.

## Missing for me
- A "Monday" section: today my backend reads `ZENDESK_TOKEN` from env and the tool handler calls the API. What's the smallest change? Probably: the tool handler maps the proposal to a call, injects the key server side, and scrubs errors before they go back to the model. That's 80% of the value, and the post jumps straight to a broker.
- Build or buy: is the broker Vault, a cloud STS, or a sidecar I write myself?
- One line on error sanitization at the tool boundary, since that was the opening bug.

## Top 3 edits (ranked)
1. Add a short "if you don't control the resource server" path: keep static keys in the executor, scope them per integration, and sanitize tool results and errors. Close the loop on the opening 401.
2. Fix or explain the `HasPrefix` resource check (match on a path segment boundary, or say the resources are exact IDs).
3. Cut the "product promise" line and the "knowledge store" paragraph. Spend those words on the build-vs-buy sentence.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
