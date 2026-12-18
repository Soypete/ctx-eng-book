---
title: OAuth Is Not Least Privilege
subtitle: Agents need role checks, trusted attributes, and grants that authorize only the task in front of them.
module: ch11.02-rbac-abac-capability-based-access
mood: professor
scheduled: 2027-02-17
---

A valid access token can still open the wrong customer's report. “It's fine, the assistant uses OAuth” ends the security conversation a few minutes too early for my taste.

[OAuth 2.0](https://www.rfc-editor.org/rfc/rfc6749) is a delegation framework: an application obtains an **access token**, a credential it presents to a service holding protected resources. The token has a **scope**, a description of permitted access such as `reports.read`.

Here is an invented failure. A reporting assistant summarizes quarterly reports for analysts at Acme. An analyst asks for “the Q3 summary,” and the model proposes reading `globex/q3` instead of `acme/q3`. Globex is a different customer. The report server checks the token, finds `reports.read`, and returns Globex's numbers.

Every protocol step was correct. The authority was still wrong.

**Least privilege** means giving a component only the authority the current task needs, for only as long as it needs it. A scope string does not automatically express tenant, row, field, purpose, or task constraints. OAuth can support narrower delegation; using OAuth does not establish that you have implemented it.

## Give each layer a job

By **agent**, I mean a model that proposes actions such as tool calls, sees the results, and keeps going in a loop. The model proposes. Trusted code decides whether a proposed action is allowed.

I want three mechanisms working together around that decision:

- **Role-based access control (RBAC)** maps roles to permissions. May an analyst start a report-summary task?
- **Attribute-based access control (ABAC)** evaluates facts about the actor, resource, action, and environment. Does the report belong to the analyst's tenant? Does its classification permit this purpose?
- **A capability** is an unforgeable reference to authority. Here, a short-lived **grant** gives a caller permission to read one report for the verified task.

These mechanisms are useful for batch jobs and search services too. The protected service remains the **enforcement point**: it checks the exact resource and action on every call, regardless of who calls it.

The tenant check alone would catch the opening failure. So what does the grant add?

Suppose the task is to summarize `acme/q3`, but a later proposed call asks for another Acme report or changes the action from reading to exporting. Matching the tenant does not establish that either action belongs to this task. A grant constrained to reading `acme/q3` carries the narrower decision to the report server. The server rejects the changed call even though the caller has already passed the role and attribute checks for the original task.

## Establish the task before granting authority

The **host** is the trusted application around the model. A **broker** is a trusted component that evaluates policy and issues grants. Neither should accept the model's proposed tenant, purpose, or report as proof that the user authorized it.

For this reporting workflow, I would make the request flow explicit:

1. The host establishes the actor and tenant from authenticated session information and resolves the requested report against trusted resource information.
2. The model proposes a tool call. The host checks that proposal against the user's verified task; the proposal does not define its own permission boundary.
3. The broker evaluates the actor's role and the task's attributes, then issues a grant for the permitted report and action.
4. The host attaches the credential to the outbound call. The model sees the tool interface, never the credential.
5. The report server checks the grant against the exact call and returns the scoped result or denies access.

That first step is an implementation obligation, not something a token format solves. If the host simply copies the model's arguments into a supposedly verified task, the broker is approving an untrusted proposal with extra paperwork.

![Role and attribute checks produce a narrow grant outside the model; the report server checks the proposed call and returns a scoped result or denies it.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.02-rbac-abac-capability-based-access/diagram-1.png)

*Notice that the model proposes the read; the policy decision and grant stay outside it.*

The attributes need the same scrutiny as the request. Tenant mappings, report classifications, and stated purposes are inputs to authorization, not trustworthy facts merely because they arrived in a structured object. Trusted components must establish where those values came from and whether they are current enough for the decision. For user claims, that includes trusting their issuer, freshness, and meaning.

My governance rule is to assign responsibility for those inputs before relying on the policy. A classification check cannot rescue a decision based on an untrusted classification. The report example uses object-level permissions; it does not implement warehouse row or field enforcement. Those constraints still belong at the service protecting that data.

## Keep identity and authority separate

[OpenID Connect](https://openid.net/specs/openid-connect-core-1_0.html) adds user authentication to OAuth. Its **ID token** describes the login event and user to the application. It is not an access token to send to arbitrary resource servers as permission to act.

Knowing who logged in is an input to policy. It does not settle whether this report read is allowed.

An **audience** names the service a token is intended for. A grant intended for billing should fail at the report server. Resource, action, audience, and expiry all matter; short expiry limits exposure but does not replace revocation or audience validation.

A **reference token** is an opaque identifier the service looks up to find its authority. That supports centralized decisions and revocation, at the cost of a lookup dependency that adds latency and availability risk. A **self-contained token** carries claims the service can validate without that lookup, but makes immediate revocation and policy changes harder. Neither choice removes the need to constrain the grant.

The host handles access tokens and other credentials. The model gets the interface and scoped results. I do not want a secret in the context window doing the job of an authorization boundary.

## Check the exact call

The [runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.02-rbac-abac-capability-based-access) uses invented reports, a broker, and a report server. The broker checks roles and attributes, then stores a narrow grant behind a reference token.

This is the server's check, verbatim. In Go, each empty `case` exits the switch and reaches the deny path; only `default` returns the report.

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

The direct map access is an in-process lookup. Moving that lookup to a separate broker introduces the latency and availability dependency discussed above. The example does not measure that cost or prescribe a caching strategy.

Run `go run .`, `go test .`, and `go vet .` from the linked folder. The tests contrast a scope-only check with a constrained grant, then exercise another report in the same tenant, another action, a forged token, an ID-token-shaped substitute, wrong audience, expiry, and revocation. Role removal is tested when requesting a new grant; it does not demonstrate automatic invalidation of existing grants.

The limits matter. There is no real OAuth server, model call, or persistence. The actor and verified task are supplied as fixtures, so the example tests enforcement after verification, not how natural language becomes a verified task. On denial it returns an empty result and `ErrDenied`; it does not demonstrate the assistant's retry or user-message behavior.

The audit records contain a decision ID, policy version, subject, resource, and outcome, never the credential. That is evidence of what this implementation decided, not proof that every upstream attribute was correct.

## Guidelines

1. **Test beyond scope matching.** Try another tenant's report, another report in the same tenant, and another action with the original grant; expect denial.
2. **Verify the task outside the model.** Check proposed resources and purposes against authenticated identity and trusted task information before issuing a grant.
3. **Establish attribute provenance and freshness.** Identify the trusted source for tenant, role, purpose, and classification inputs; test stale claims and role changes.
4. **Keep credentials in the host.** Give the model an interface and scoped results; reject ID tokens offered as resource authorization.
5. **Check resource, action, audience, and expiry on every protected call.** Test revocation separately from expiry.
6. **Log decisions without secrets.** Record the example's decision ID, policy version, subject, resource, and outcome, and verify that tokens never appear in the audit record.

I want “uses OAuth” to start the review, not finish it. Roles establish which tasks may begin, trusted attributes determine whether this task is allowed, and a narrow grant carries that decision to the service protecting the resource. Next in the [context engineering series](https://substack.com/@soypetetech), I'll focus on the broker that keeps credentials out of the model's context and makes that separation practical.
