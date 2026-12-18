---
title: Memory Is Not an Authorization Model
module: ch10.01-personalization-as-retrieval
scheduled: 2027-02-03
mood: confused
---

A customer asks the support assistant, "Which shipping address do you have for me?" The system prompt says, in capital letters, ONLY USE DATA THIS USER IS ALLOWED TO SEE. The assistant answers with an address that belongs to a customer of a different company on the same platform. Same internal user ID, different **tenant**, the word for one customer organization's slice of a shared system.

That failure is invented, but every piece of it is ordinary. The lookup took the user ID from the model's **tool call**, the structured request a model emits asking the application to run a function, and never asked which tenant. The prompt asked the model to be careful with data it had already been handed. A sentence in a prompt cannot un-run a query.

In my [context engineering series](https://substack.com/@soypetetech), the last post argued that a guardrail only counts when it is an enforceable check at a named boundary, not a hope written in prose. This post applies that rule to the place it gets ignored most often: personalization.

My argument is that personalization is a data-access decision before it is a generation problem. "Memory" is a fine word for the feature a user sees. It is not an authorization model.

## Personalization is retrieval with a person attached

**Personalization** is any time a system pulls user- or account-specific state into a response, recommendation, classification, workflow, or action. That covers a chat assistant remembering your preferred name, and it covers a batch job that drafts renewal emails per account. No agent is required.

**Retrieval** is the step that fetches that state from a database, search index, cache, or API before it becomes **context**: the text and data the model actually sees for this request.

Once you describe it that way, the hard questions stop being about the model. Whose data is this? Which tenant owns it? Is it a preference the user stated, or something we inferred? Is it still current? Is this use allowed?

I sort those into three layers I use across the whole series. **Lexicon** is what the data is and where it came from: whose data it is, which tenant, source, freshness, sensitivity. **Semantics** is what it means: an explicit preference versus an inference, a current address versus one that was replaced. **Pragmatics** is what you are allowed to do with it: disclose it, use it for this purpose, let it influence an action.

The model can help interpret what the user wants. It must never establish who the user is or grant itself access.

## Build the request from trusted state

An **agent** is a model that proposes tool calls and keeps going in a loop. The **host** is the application code around it that decides what actually runs. In my opening failure, the host let the model's tool call decide whose address to fetch, and the query never checked tenant.

The fix is to have the host build a retrieval **envelope** for every request: a small structured record of who is asking, on whose behalf, in which tenant, for which purpose, and for what kind of resource.

```json
{
  "principal": "user:184",
  "actor": "agent:support",
  "tenant": "acme",
  "purpose": "resolve_support_case",
  "action": "read",
  "resource_type": "shipping_address",
  "request_id": "req-91"
}
```

The **principal** is the authenticated person. The **actor** is the software acting for them. The **purpose** is the job the application declared, chosen by code, not by the model's reading of the chat.

Every field comes from the authenticated session or the task's policy. If the model's proposed call includes `"user_id": "user:207"`, the host drops it. The model may choose the resource type. It does not get to choose the person.

## Decide anywhere, enforce at every door

An **authorization decision** can come from a policy service, a database policy, or application code. That part is flexible. What is not flexible is where it is enforced: at every boundary that can return data.

"Put authorization in the database" sounds tidy until the same records also live in a search index, a cache, a graph, and three tools. Each of those is a door. Behind each door sits a **retrieval adapter**: the code that turns a request into a query against that one store. The envelope has to arrive at every adapter, and every adapter has to filter before returning anything.

![The host builds the envelope from the session and task; the model's identity fields are dropped; the adapter filters before anything reaches context.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.01-personalization-as-retrieval/diagram-1.png)

*Notice that the model's proposal never touches the identity fields the adapter checks.*

You will see **ABAC**, attribute-based access control, recommended a lot here. It evaluates attributes of the subject, the resource, the action, and sometimes the environment, so it can express tenant, purpose, classification, and time rules that coarse roles cannot. It also costs you: attributes have to be accurate, policies get complicated, and explaining a denial gets harder. Role-based or relationship-based policy may fit a given boundary better. Pick what fits. Whatever you pick, the retrieval adapter must carry trusted identity and enforce the decision before it returns context.

## Read permission is not use permission

Being allowed to read a record does not make every use of it allowed. Personal data comes with consent, retention, purpose, jurisdiction, correction, and deletion rules.

A support workflow allowed to read an address to fix a shipment is not thereby allowed to save "these two customers probably live together" for marketing. That inference is new data. It should not escape the restriction on the data it came from.

So the retrieval records the purpose and the policy version that allowed it, returns the fewest fields the task needs, and lets old context expire.

## Make the boundary executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.01-personalization-as-retrieval) is one in-memory store and invented data, no model and no real auth. The host builds the envelope from a session and a task; the store's retrieval adapter checks each candidate fact against it. In this abridged excerpt, `f` is a stored fact, `env` is the envelope, and `s.Revoked` holds withdrawn consent:

```go
// deny names the first rule a fact fails, or "" when it may become context.
switch {
case f.Tenant != env.Tenant:
	return "other tenant"
case f.Subject != env.Principal:
	return "other subject"
case !slices.Contains(f.Purposes, env.Purpose):
	return "purpose not permitted"
case s.Revoked[f.Subject+"/"+env.Purpose]:
	return "consent withdrawn"
case f.SupersededBy != "":
	return "superseded by " + f.SupersededBy
}
```

The full adapter also checks expiry. The tests run both halves of the opening failure: the same user ID in another tenant is denied, and when the model asks for `user:207`, only `user:184`'s current address comes back. They also cover a marketing-only inference requested for support, an old address replaced by a new one, consent withdrawn between two retrievals, and an expired fact. Every call returns a decision record: whose data, for which purpose, under which policy version, and why each other candidate was denied.

This proves the adapter filters correctly for one store. It does not prove your cache, your search index, or a tool with a broader service credential does the same. That is the next post.

## Guidelines

1. **Build the envelope from the session and task policy.** Test that a model-supplied user ID or tenant changes nothing about what is returned.
2. **Filter on tenant and subject together.** Test the same user ID in two tenants.
3. **Enforce at every door that returns data.** List each store, index, cache, and tool that can return user state, and give each one a denial test.
4. **Check purpose, not just read access.** Test that a fact limited to one purpose is denied when requested for another.
5. **Keep inferences under their source's restrictions.** Label them as inferred and never widen their permitted uses.
6. **Record the purpose and policy version with every retrieval.** If you can't say whose data was used and why, it isn't governed.
7. **Retest after revocation.** Withdraw consent or log out, then retrieve again, including from cached results.

Reliable personalization means you can explain whose data was used, for which permitted purpose, what it meant, under which policy, and where that decision was enforced. Next in the [series](https://substack.com/@soypetetech), I'll take this envelope across several stores at once, where caches, indexes, and service credentials quietly open side doors.
