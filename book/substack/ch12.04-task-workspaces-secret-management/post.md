---
title: Handles, Not Secrets
subtitle: A task workspace should expose the context and tool references a run needs while keeping credentials and their revocation under trusted control.
module: ch12.04-task-workspaces-secret-management
mood: professor
scheduled: 2027-03-05
---

Imagine asking an agent—a model that proposes tool calls in a loop—why last night's ticket sync failed. It runs `env` to inspect its configuration, and the ticket API token lands in the model's context: the information available to it for this task. That token can now travel through logs and diagnostics long after the debugging is done.

Then cleanup deletes the working directory, and everyone feels tidy. The token is still valid. Deleting a folder did not take back any authority.

My rule is simple: put tool descriptions in the workspace, keep credentials at a trusted boundary, and give revocation its own lifecycle.

This part of my [context engineering series](https://substack.com/@soypetetech) borrows UNIX ideas about files, processes, and isolation. The previous post's premise stands on its own: a directory layout names things; it does not isolate them. Here, that distinction decides what a task may read and what it may cause.

## Build a workspace for one execution

The **host** is the application code around the model that decides which proposed calls actually run. A **task workspace** is the directory and state the host builds for one execution. I want its folders to tell me what belongs there and what happens to it afterward:

```text
/workspace/
  task/       validated inputs and plan version
  evidence/   authorized context and its provenance
  tools/      tool descriptions and handles
  output/     proposed and committed artifacts
  scratch/    quota-limited temporary state
  audit/      protected event references
```

A **handle** is a reference the code running a tool can use to request credential-backed work without receiving the credential itself. I'll show that boundary below. Notice what the tree doesn't contain: `/secrets`. Anything the model can read here must be eligible for this task, with secret material kept out.

That does not make everything in the workspace permission to act. Evidence is input; the host still controls what the task can cause. A workspace is a bounded view of context, not model memory or a replacement for authorization at the database or API.

Create it from authenticated task state, with an unpredictable execution identifier, an explicit owner, and quotas. Record a **policy version**, the revision of the access rules used for the run, and a **mount manifest**, the inventory of data sources attached as scoped views. A scoped view exposes only the data the task is allowed to use; a folder name does not enforce that restriction. Database and API controls must still enforce access at those resources.

For `evidence/`, preserve provenance—where the evidence came from—along with its authority and freshness. Record mount versions so recovery has a record of what was attached. Reconstructing a workspace from durable workflow state does not, by itself, promise an identical snapshot of live data. I would not call a rerun reproducible merely because it recreated the same directories.

Ownership matters during retries, too. Concurrent workers need rules that prevent them from overwriting each other's state. A recycled workspace or stale mount can mix tasks' data even when their prompts are separate. Separate prompts are not separate state.

## Put the credential at the outbound boundary

The **executor** is the process that performs a tool call. A **broker** is trusted code that holds the credential, checks the handle, and attaches the credential when making the outbound call. A **credential lease** represents the task's grant to use that credential, with a lifecycle separate from the workspace files.

For the ticket API, I'd start with a trusted proxy acting as the broker: the executor requests the call through it, and the proxy attaches the credential. That gives the secret a clear home outside the model-facing workspace. The model needs to request work, not inspect the token that authorizes it.

Environment variables and credential files are convenient process interfaces. They also leak through child processes, crash dumps, logs, diagnostics, and accidental reads. If a tool requires either interface, expose the credential only to the smallest executor process that needs it. Restrict inheritance, lifetime, file permissions, and diagnostics; rotate and revoke it independently of directory deletion.

A handle still represents access to a capability: an action the task may cause. Keeping the secret out of context does not replace policy checks on tool use. The workspace's owner, purpose, and capabilities must constrain those actions, and restrictions at the underlying resource still apply.

![The model reads the workspace and proposes calls; the broker receives secrets and attaches credentials at the external API boundary; cleanup revokes handles before deleting the workspace.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.04-task-workspaces-secret-management/diagram-1.png)

*Notice that the secret store connects only to the broker, never to the model-facing workspace.*

## Read the checks before copying the pattern

The [full Go program and tests](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.04-task-workspaces-secret-management) demonstrate this boundary with an in-process broker. Its tool description contains the fields `tool` and `handle`: a name such as `list_tickets` and an opaque reference beginning with `h_`. The credential value stays out of that file.

This excerpt comes from `Broker.Invoke`, with locking trimmed. Here `b` is the broker, `h` the supplied handle, `task` the calling task's identifier, and `l` its credential lease:

```go
l, ok := b.leases[h]
if !ok {
	return "", ErrUnknownHandle
}
if l.revoked {
	return "", ErrRevoked
}
if l.task != task { // a handle copied into another workspace is inert
	return "", ErrWrongTask
}
cred := b.secrets[l.secret]
return b.upstream(cred, tool, args) // secret attached at the outbound edge
```

The order matters: reject an unknown, revoked, or wrong-task handle before looking up the secret. If one user's run copies another run's handle, the task comparison rejects that mismatch.

That comparison depends on authenticated task state. The host must supply the task identity from that state; accepting whatever identifier the model supplies would defeat the ownership check. This teaching function accepts a string and does not implement an authentication layer.

It also does not implement automatic lease expiry or per-operation authorization. Its leases remain usable until revoked. If cleanup never runs, this example has no timer that rescues you. The lifecycle must therefore cover crashes, timeouts, and orphaned workspaces, not just successful completion. Test recovery and revocation rather than assuming the word “lease” provides them.

Finally, this broker shares a process with the executor. It demonstrates the handle contract, not process containment; there is no real secret manager, sandbox, network call, or model. A production boundary must keep the credential in the trusted proxy or executor that is meant to hold it.

## Cleanup must retire authority, too

**Promotion** means moving declared outputs from the temporary workspace into durable storage. The example copies only declared regular files to a destination directory. An undeclared `debug-dump.txt` stays behind to expire. Retain audit evidence about the run and its outputs without copying secrets or unnecessary personal data.

Keep durable checkpoints—the saved workflow state needed for recovery—separate from scratch. On completion, promote declared outputs, expire temporary context under policy, revoke handles, and record cleanup. On a crash or timeout, recover or quarantine the work and still account for its handles. Deleting the tree cannot clean up authority or data retained in logs, caches, snapshots, or checkpoints.

I would start validation with these concrete checks from the example:

- **Search workspace files and audit events for the test credential.** The existing scan checks the literal value; it is evidence about that fixture, not proof against every possible disclosure.
- **Revoke while the tool file still exists, then attempt another call.** It must fail. The wrong-task test separately checks that copying a handle does not transfer ownership.
- **Put a symbolic link in scratch pointing outside the workspace, then clean up.** The outside file must survive. A separate test refuses deletion when the workspace root has moved outside its allowed base.

For governance, connect those outcomes to the run's recorded policy decisions, mount versions, output events, and cleanup records. Test output promotion after policy revocation, too: an output's presence on disk is not evidence that publishing it is still allowed.

## Guidelines

1. **Keep credentials out of model-readable workspaces.** Scan workspace files and audit events for test secret values.
2. **Bind handles to authenticated task state.** Test wrong-task rejection; keep task identity under host control.
3. **Revoke independently of deletion.** Test denial while files remain, and exercise recovery when normal cleanup never runs.
4. **Record ownership, policy, and evidence provenance.** Include mount versions and freshness information when reconstructing a run.
5. **Promote only declared outputs under current policy.** Test promotion after policy revocation and retain audit evidence of what was committed.
6. **Constrain cleanup to the validated workspace root.** Test that symbolic links cannot make cleanup delete outside files.

The UNIX lesson I want to keep is explicit ownership, isolation, and lifecycle. Files help organize a run; trusted code and resource authorization decide what it can do, and revocation decides when that authority ends. Next in the [series](https://substack.com/@soypetetech), I'll apply the same discipline to the run itself: treating supervised execution as a durable workflow.
