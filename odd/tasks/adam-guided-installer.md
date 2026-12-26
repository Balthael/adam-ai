# Guided installer with arrows and Enter

Branch: detached worktree over `bafedb07e`. Delivery: ask-on-risk; commit, push, tag and release need separate owner authorization. Tests: `go -C cmd/adam-ai test ./...` (umask 0022).

## Specs

- S1 · «no me instalaron los mcps»: one approved run installs Adam, the selected MCP servers and, optionally, drafts for the current project, and says what failed and why.
- S2 · «el instalador un confuso, usa letras y yo quiero usar las fechlas y enter»: every product screen works with arrows and Enter; no letter is shown as an action.
- S3 · «observa como se instala gentle-ai y alieneate a esa forma»: select components → review and confirm → progress → result with next steps.
- Kept: human approval of the exact plan, no overwritten settings, single-use plans, laboratory screens unchanged.

## Tasks

- T1 · S1–S3 · inline · guided flow, choices for the remaining product screens, permission repair, tests and docs.

## Log

L1 · 2026-12-25 · Owner request, verbatim:

```text
no me instalaron los mcps, el instalador un confuso, usa letras y yo quiero usar las fechlas y enter, observa como se instala gentle-ai y alieneate a esa forma
```

L2 · Causes reproduced in v0.1.6-preview.2: (1) below about 36 rows the global plan does not fit and the confirmation only shows «Resize to confirm», so it can never be approved; (2) only `Y` approves, Enter does nothing; (3) the **P** project route never registers the MCP servers; (4) with `umask 0002`, an existing `~/.config/opencode` (0775) or `opencode.json` (0664) blocks Core and MCP; (5) without bubblewrap not even Burp is registered; (6) a 90-second limit per archive and 8 minutes in total for about 900 MB.

L3 · Implemented inline: `wizard.go` (flow), `choices.go` (arrows and Enter on every product screen; the laboratory keeps its keys), `projectpaths/narrow_linux.go` (approved removal of group write). A project plan expired once the user plan created shared state directories; it is planned again and accepted only if every line had been approved. Checks: arrows-only tests at 80×24, PTY test with the built binary, and a real run (umask 0002, real downloads, 891 MB, 23 s) after which OpenCode 2.4.3 reported the five servers connected (Burp simulated). Risk: items 2 and 5.

L4 · Independent verifier: 5 blockers, one correction batch. Cancelling now stops before the next step and registers nothing (`wizard.stop`); permission and server plans are approvable only after their last row, and a resize restarts reading; product home and reading pages show arrows only; the laboratory title is back. Also: a resource changed after an «up to date» review is reported, shared Git repositories are excluded with their contents, next steps follow the result. Accepted limit: a project directory replaced at the same path by the same user between review and Install is planned again and accepted if every line was approved. Each has a test. Full suite with the real OpenCode host passes. Real upgrades with the published v0.1.6-preview.1 and v0.1.6-preview.2 executables were exercised.

L5 · Recheck: the 5 blockers are closed. Two notices fixed with tests: a project with a saved explicit model no longer stops the update when OpenCode is not running (unchanged preferences are not a new selection; a new model still needs the catalog), and the Burp step appears only if Burp was registered.

L6 · 2026-12-25 · Owner authorization to publish v0.1.6-preview.3 with the same procedure (commit, annotated tag and its push, prerelease with the package and `SHA256SUMS`, public download check, normal push to `main`):

```text
si autorizo
```
