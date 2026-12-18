---
title: OAuth Is Not Least Privilege
module: ch11.02-rbac-abac-capability-based-access
scheduled: 2027-02-17
mood: professor
---

"It's fine, the assistant uses OAuth." I have heard some version of that sentence in a lot of design reviews, and it usually ends the security conversation a few minutes too early.

Here is the invented version. A reporting assistant summarizes quarterly reports for analysts at Acme. It calls the report server with an OAuth access token, the credential an app gets when a user delegates access to it, and that token carries the scope `reports.read`. When an analyst asks for "the Q3 summary," the model proposes a read of `globex/q3` instead of `acme/q3`. Globex is a different customer. The report server checks the token, finds `reports.read`, and returns Globex's numbers. Every protocol step was correct. The authority was still wrong.

This is part of my [context engineering series](https://substack.com/@soypetetech). The last post argued that authorization is part of context: who may use which information, for what purpose, and for how long. This one is about the mechanisms people reach for to enforce that, and why a protocol name, a token format, or a broad scope string is not the same thing as least privilege.

## Name what each mechanism actually decides

**Least privilege** means a component gets only the authority the current task needs, for only as long as it needs it. Four mechanisms show up in almost every conversation about it, and each answers a different question.

- **RBAC (role-based access control)** maps roles to permissions. It answers "may an analyst start a report summary at all?"
- **ABAC (attribute-based access control)** evaluates attributes of the subject, resource, action, and environment. It answers "is this report in the analyst's tenant, is it restricted, and what is the stated purpose?"
- **Relationship-based policy** follows governed relationships, like "this user owns this folder."
- **Capabilities** are unforgeable references to authority. Holding one is what lets you act, so the reference itself has to be narrow.

None of these is sufficient on its own, and none of them is specific to AI. A search service, a batch job, and an agent all need the same answers. By **agent** I mean a model that proposes actions such as tool calls, sees the results, and keeps going in a loop. The model is the part that proposes. It is not the part that should decide.

A production system usually composes them. RBAC decides which task classes an actor can initiate. ABAC adds tenant and classification conditions. Then a short-lived **grant**, authority handed to one caller for one operation, covers exactly that call. The **enforcement point**, the service that owns the protected data, still checks the exact resource and action on every call, whoever the caller is.

![RBAC and ABAC feed one policy decision outside the model; the decision yields a short-lived grant; the report server checks the model's proposed read against that grant and denies anything outside it.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.02-rbac-abac-capability-based-access/diagram-1.png)

*Notice that the model's arrow only reaches the report server. It never touches the policy decision or the grant.*

## OAuth delegates. It does not narrow.

[OAuth 2.0](https://www.rfc-editor.org/rfc/rfc6749) is a delegation framework. A **client** obtains an **access token** and uses it to call a **resource server** under a granted **scope**, which is a string describing what the token may do.

That is genuinely useful, and it is also where the confusion starts. A scope like `reports.read` does not say which tenant, which rows, which fields, which purpose, or which task. In my opening example, the token was valid and the scope matched. Nothing in OAuth itself told the report server that this read belonged to a different customer.

You can narrow delegation further. An **audience** names the service a token is meant for, so a token minted for billing should fail at the report server. Audience checks, server-side policy, and OAuth extensions such as resource indicators and token exchange all help, depending on your system. Short expiry helps too, but it reduces exposure without replacing revocation or audience checks.

One more rule belongs here: the model should never handle authorization codes, refresh tokens, client secrets, or raw access tokens. The trusted code around the model does it instead: the **host** application, or a **broker**, a service that holds credentials and issues narrow grants. It runs the protocol and attaches credentials to outbound calls. The model sees an interface and a scoped result.

## An ID token is not a key

[OpenID Connect](https://openid.net/specs/openid-connect-core-1_0.html) sits on top of OAuth and authenticates the user to the client. It produces an **ID token** that describes the login event and the user.

That token is for the client. It is not an access token, and it should not be sent to arbitrary resource servers as proof of permission. "We know who logged in" and "this call is allowed" are separate facts. User claims from an ID token can inform policy only when you trust their issuer, their freshness, and what they mean.

## A capability is only as good as its constraints

A capability can be a protected object reference or a cryptographically verifiable token. Either way, its value comes from the constraints attached to it: resource, action, audience, expiry, task or transaction ID, delegation depth, and quantitative bounds.

There are real tradeoffs. A **self-contained token** carries its own claims, so the resource server can validate it without a lookup. That makes immediate revocation and policy changes harder. A **reference token** is an opaque ID the server looks up, which allows centralized decisions and instant revocation but adds a latency and availability dependency. A **bearer token** works for whoever holds it, so a leaked one can be replayed. Sender-constrained designs, which bind a token to the client it was issued to, reduce that risk.

And JWT (JSON Web Token) is a token format. It is not proof that a token is least-privilege or capability-safe. A JWT carrying `reports.read` has the same problem as any other string carrying `reports.read`.

## Derive the grant outside the model, enforce it at the resource

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.02-rbac-abac-capability-based-access) builds the diagram with invented data. A broker runs an RBAC check and an ABAC check, then mints a two-minute reference token for one report and one action. The report server is the enforcement point:

```go
func (s *ReportServer) Read(token, reportID, action string) (string, error) {
	g, ok := s.Broker.grants[token] // unknown, forged, or revoked: no authority
	switch {
	case !ok:
	case g.Audience != s.Audience: // minted for another service
	case !s.Broker.Now().Before(g.Expires): // short-lived means expired, eventually
	case g.Resource != reportID || g.Action != action: // task widening
	default:
		s.Broker.Log = append(s.Broker.Log, Audit{newID(), policyVersion, g.Subject, reportID, "allow"})
		return s.Reports[reportID].Body, nil
	}
	s.Broker.Log = append(s.Broker.Log, Audit{newID(), policyVersion, g.Subject, reportID, "deny"})
	return "", ErrDenied
}
```

Each empty `case` exits the switch and lands on the deny path, so the only way to `allow` is to pass every check. The tests show a scope-only check approving the Globex read while the grant rejects it. They also cover a forged token, an ID token offered as authorization, the wrong audience, expiry, revocation, a role change, a different report, and a different action. The audit log records the policy version, subject, resource, and outcome, and never the token.

This is a teaching example, not an OAuth server. There is no real identity provider, no model call, and no persistence. What it does prove is the property I care about: the grant is derived by trusted code from an authenticated actor and a verified task, and the protected call fails outside that envelope.

## Guidelines

1. **Never treat a scope string as least privilege.** Test that a valid token for one tenant cannot read another tenant's record.
2. **Compose your policy layers.** Use roles for which tasks may start, attributes for tenant, purpose, and classification, and a per-operation grant for the call itself.
3. **Keep tokens and secrets out of the model's context.** The host or broker runs the protocol; the model gets an interface and a scoped result.
4. **Reject ID tokens at resource servers.** Add a test that sends one as authorization and expects a deny.
5. **Validate audience, expiry, resource, and action on every protected call.** Check the exact call at the enforcement point, whoever the caller is.
6. **Choose reference or self-contained tokens on purpose.** If you need instant revocation, test that a revoked grant fails on the next call.
7. **Log the decision, not the credential.** Record issuer, subject, audience, scope, policy version, decision ID, and outcome.

The reliability property is not "uses OAuth." It is that every protected call carries authority no broader than the verified task, and gets rejected outside it. Next in the [series](https://substack.com/@soypetetech), I'll look at the component that makes that practical: a trusted broker that keeps credentials out of the model's context entirely and hands out narrow, purpose-bound authority instead.
