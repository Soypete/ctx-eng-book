# Full-stack engineer review — An Empty Result Is Not a Failed Query

**Would I finish it?** yes — collapsing an upstream timeout into an empty result is a recognizable service bug.
**Would I share it?** yes — with the engineer implementing our context builder and its API responses.

## What lands
- The source inventory turns context collection into a manageable integration contract.
- The Go switch is small enough to adopt, and preserving denied, timeout, error, and empty outcomes is useful beyond LLM features.
- The distinction between scoped empty results and a universal claim about orders is especially valuable.

## Where I got lost or rolled my eyes
- “The example's order-status policy stops when the required order source fails and allows an explicitly limited answer when only optional history fails.” This policy is the decisive boundary, but the visible code ends before it. I see how to label an error, not how the handler prevents the model from making the opening false claim.
- “For failure, distinguish empty, denied, stale, timed out, malformed, and unavailable.” The switch collapses several of those into `error`. The later limitations explain that this is partial, but a short mapping would make the intended implementation much clearer.

## Missing for me
- A compact policy branch after the adapter: which outcomes skip the model call, which allow it, and what limitation enters its input.
- Two sample user responses: required orders unavailable, and orders available with optional history unavailable.

## Top 3 edits (ranked)
1. Show the required/optional policy check immediately after the switch, including the decision to call or skip the model.
2. Add the two resulting user-facing responses so typed outcomes connect to actual product behavior.
3. Map the full status vocabulary to the reduced example and identify where stale or malformed results would be classified.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
