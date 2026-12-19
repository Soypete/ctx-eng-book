# Full-stack engineer review — The Chat Said Approved. The Grant Was Gone.

**Would I finish it?** yes — a deploy in the middle of an approval is a normal Tuesday for me.
**Would I share it?** yes — with anyone adding an "approve" button to an agent.

## What lands
- The five-row table. "When nothing changes, the shortcut works. That's why it survives the demo."
- "'Approved' in the chat doesn't say approved *what*."
- "What this doesn't fix."

## Where I got lost or rolled my eyes
- "`rec.Status = Dispatched // recorded before the call, in case we die here`." That's an assignment to a struct field. Nothing on screen saves it. Two workers could also both pass the `epoch` check and then both write. In Postgres this has to be one conditional update that fails if the lease number moved. People will copy this line.
- The picture's red box says "what the record says: stop: approver's grant is gone." The post says the opposite: the grant is deliberately *not* in the record, because "a copy saved in the record would go stale the same way the chat did."
- "Check authority against current records at the moment of the action, every time." My product manager would ask why. If a lead approved it while allowed to, some companies would honor that after the lead changes teams. It's a policy choice, and the post presents it as a law.

## Missing for me
- The save step, as SQL or pseudocode.
- Status names that match. The prose says "not sent, sent, or confirmed"; the code says `Approved` and `Dispatched`.

## Top 3 edits (ranked)
1. After the code, add the save: one update that sets the status only where the run ID, the lease number, and the `Approved` status still match, and stops if no row changed. Say it must commit before the provider is called.
2. Change the picture's label from "what the record says" to "what a fresh check says," so it agrees with the text.
3. Add two sentences admitting that some teams let an approval outlive the approver's role. If so, write that rule down and have the harness check it. Either way, the chat isn't where it lives.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
