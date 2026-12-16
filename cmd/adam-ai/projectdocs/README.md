# Approve one synthetic project document locally

`projectdocs` is a Linux backend for a trusted human UI adapter. It does not
register a host tool. A model proposal should be a request to open the human
dialog, with **no arguments** and no backend call. It grants no filesystem,
execution, or memory access.

## Try the fixture in a scratch project

1. Use a private, existing project and HOME. In the project root, place
   `inventory.txt` containing exactly `Synthetic inventory card. Local demonstration only.`
   followed by one LF. This is the U7 inventory fixture; there is no inbox or
   copy to prepare.
2. Open the service with trusted absolute `Config{Workspace, Home, Data, State}`
   values. Pass empty `Data` or `State` to use the corresponding XDG default
   under HOME. Call `InitializeDemo()` explicitly once in the scratch project.
   This registers a real `core.Engagement` (`demo`, `draft`, authorization
   `absent`); it does not create evidence or authorize activity.
3. After the person chooses **Inventory** and **demo**, call `Select`. Display
   the returned selection, project key, planned evidence ID, size and SHA-256
   in the operator dialog. A valid selection produces no persistent writes.

```go
svc, err := projectdocs.Open(config) // trusted paths, not proposal fields
// Handle err; defer svc.Close() after a successful Open.
ui := projectdocs.NewSession()
plan, review, err := svc.Select(ui, projectdocs.Selection{
    Document: projectdocs.Inventory, EngagementID: projectdocs.DemoEngagement,
})
// Handle err; hold plan and review in the same trusted helper.
// Call svc.Cancel(ui, plan) on cancel, or only on the human confirm event:
receipt, err := svc.Confirm(ui, plan, review)
// Keep reference from the receipt for the operator.
checked, integrity := svc.Verify(receipt.Reference)
```

Keep the original `Session`, `Plan` and `Review` values in the helper, not in
model-visible JSON. Confirmation consumes the addressed plan, including on
failure. A plan expires at `ExpiresAt` (two minutes after selection); at that
instant or later it cannot publish. `Cancel` never writes. Passing the original
plan to `Cancel` consumes it even if the session does not match and `Cancel`
returns `ErrPlan`. Dropping the helper or closing the service releases a pending
plan.
After reopening the same project, `Verify` accepts the retained `Reference`
and returns the receipt only when integrity is intact. If `Confirm` returns
`ErrDurability` **with a receipt**, verify that receipt before retrying.

## Storage and limits

| Data | Location |
| --- | --- |
| Engagement | `$XDG_STATE_HOME/adam-ai/projects/<project-key>/engagements/demo.json` |
| Evidence | `$XDG_DATA_HOME/adam-ai/projects/<project-key>/engagements/demo/evidence/<evidence-id>/{artifact,metadata.json}` |

The key is `managedownership.Hash` of the checked absolute project path.
Managed directories are `0700`, files are `0600`, and existing unsafe
directories are rejected, not repaired. Projects under HOME are allowed; HOME
itself and its ancestors are not projects. XDG storage must be outside the
workspace and Git trees. For a custom XDG directory outside HOME, its parent
must already exist. Safe missing XDG descendants of HOME may be initialized
by the respective approved write.

The system path `/home` may be a separate mount. The mounted directory must
have the same trusted owner as `/` and must not be writable by the group or
others. The backend also needs the kernel to report a mount ID for that
directory, so revalidation can distinguish different mounts of the same
inode. This exception does not apply to per-user home mounts, submounts in
the source or evidence tree, or arbitrary XDG partitions. The existing
system scratch anchors (`/tmp` and `/var/tmp`) remain separate exceptions;
unrelated mounts such as `/proc` are not admitted as project or storage paths.
Symlinks remain disallowed.

The receipt exposes the project/engagement/evidence identifiers, SHA-256, size
and import time, not bytes or absolute paths. Verification checks the local
copy and expected fixture; SHA-256 is **not** proof of authenticity, origin
or time. The filesystem checks do not isolate an adversary already running as
the same OS user or with greater privileges. No host integration, model
context, memory access, operational authorization or role delivery is wired
here.

## Reproduce the mount boundary

In `cmd/adam-ai`, use a private scratch directory (`scratch`), with isolated
`HOME` and `TMPDIR`, and supply the absolute path to `bwrap`. This probe
requires unprivileged user namespaces; no root access or host mounts are needed.

```sh
CGO_ENABLED=0 go test -mod=readonly -c -o "$scratch/roundtrip.test" ./projectdocs
ADAM_DOC_TEST_BWRAP=/usr/bin/bwrap "$scratch/roundtrip.test" \
  -test.v -test.run '^TestProjectDocumentMountNamespace$'
```

The runner compares one synthetic round trip with `/home` on the namespace
root filesystem and one with `/home` on its own tmpfs. It also checks that a
group-writable `/home`, a bind-mounted source file, and a mounted evidence
directory are rejected without writing.
