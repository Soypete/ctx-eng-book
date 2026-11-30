# Full-stack engineer review — Access Is Not Permission for Every Use

**Would I finish it?** yes — the shipping-address hook is a bug I could ship next sprint, and the `Decide` function is short enough to port in my head.
**Would I share it?** yes — with the team lead who owns our auth middleware and the PM pushing "personalized" upsells.

## What lands
- The opening. "Nothing in that story broke an access check" is the whole post in one line, and it maps to a real feature request I have seen.
- "If the model can write `purpose: marketing` into a request to one of your tools and have it believed, you don't have a policy. You have a suggestion box." Quotable, and the right rule.
- Adapters reporting *enforced / unsupported / failed* is a concrete interface I can add to my retrieval layer.
- The `Decide` snippet is small and readable. Seeing consent, version, then purpose-and-use as three early returns makes the order obvious.
- "Test the transitions" — cached context surviving logout is exactly the kind of prod bug that bites us.

## Where I got lost or rolled my eyes
- "using the framing I use throughout this series: Lexicon... Semantics... Pragmatics" — I am a new reader from a share link. This reads like a linguistics lecture, and the post works fine without it. I skimmed it.
- "The host... should bind a request contract from trusted sources" — I nodded, but where does `purpose` actually come from in my app? The route? A header my frontend sets? The session? If the frontend sends it, it is not trusted either. This is the Monday question and the post never answers it.
- The purchasing-agent paragraph is a good idea, but it is all prose: "$500 per transaction and $2,000 total, expiring in eight hours". I wanted that envelope as a struct or JSON. Right now it is a detour from the address story.
- "Then measure: purpose mismatches, unauthorized inclusions, ... revocation latency, and deletion completion." Seven metrics in one sentence, none with a how. I would not instrument any of them from this.

## Missing for me
- One line showing the binding being built in middleware: e.g. `purpose` derived from the route (`/support/*` → `shipment_support`), principal from the session, policy version from config.
- A Postgres example for "push the decision into the stores": a row-level security policy keyed on purpose, so I can see what *enforced* looks like versus *unsupported*.
- The `Use` values and a sample `FieldPolicy` for the address (support → context only; marketing → nothing). The snippet references them but I have to guess their shape.

## Top 3 edits (ranked)
1. Answer "where does purpose come from?" with a concrete host/middleware snippet that derives it from the route and session, and say plainly that a client-supplied purpose is as untrusted as a model-supplied one.
2. Show the address's `FieldPolicy` next to `Decide`, so the opening story is visibly the test case.
3. Cut or shrink the lexicon/semantics/pragmatics block to one sentence, and turn the purchasing-agent envelope into a short struct or drop it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
