# AI engineer review — Price the Answer, Not the Prompt

**Would I finish it?** yes — short, correct, and the admission-boundary section is the part I would steal for a design review.
**Would I share it?** yes — with the PM or finance partner who keeps asking me to "just shrink the prompt", less so with my team, who already know most of it.

## What lands
- "A call is not a unit of value. A completed task is." Cost per resolved task isn't new (support orgs have priced per ticket for decades), but applying it to token spend is the right correction, and I rarely see it done.
- "required evidence does not fit ends the request; it does not quietly become a shorter prompt." Silent truncation is a real bug I have shipped. Naming it and testing for it is the most useful idea in the post.
- Recording the pricing version with each cost observation. Small and practical, and nobody does it.

## Where I got lost or rolled my eyes
- "answered correctly, refused correctly, escalated, or failed." Which of these count as success in the denominator? A correct refusal, probably. An escalation, probably not, though it is a kind of correct behavior. The formula depends on the answer, and the post never gives it.
- "fail validation and go to a person." Cost per success depends entirely on how you label success, and the post says nothing about that: a validator, an LLM judge, human labels, or downstream signals? Each one costs money and adds its own error rate. As written, the hard part of the number is assumed away.
- "Some serving stacks can reuse a prompt prefix." Every major hosted API now prices cached input tokens at a steep discount. That changes the trade more than anything else in the post: a long, stable prefix can cost less than a short, changing one. Calling it a side note undersells it, and a pricing config without cache rates is incomplete.
- "lands in a poor position". This is the lost-in-the-middle result, and it has a citation. Name it or link it, or a skeptical reader will treat it as folklore.

## Missing for me
- Output reserve for reasoning models: thinking tokens are billed as output and come out of the window. How big is the reserve, and what happens when the model hits it partway through an answer?
- What happens after an explicit failure? Route to a model with a bigger window, split the task, or ask the user? "Refuse" isn't a product answer.
- A real number, even a rough one. The example is invented, so it shows the lean policy losing because the setup makes it lose.

## Top 3 edits (ranked)
1. Define success for the denominator: list which terminal outcomes count, and say how you label them (validator, judge, or human) and what that labeling costs.
2. Make prompt caching a main point. Add cached-input rates to the versioned price config and explain how they affect where stable content goes and how much the assembler compacts.
3. Add a sentence on output reserve for reasoning models and one on what an explicit failure should do next.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
