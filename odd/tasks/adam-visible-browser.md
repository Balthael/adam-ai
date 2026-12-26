# Visible browser for demonstrations

Branch: detached worktree over `6e067da4f` (v0.1.6-preview.3). Commit, push, tag and release need separate owner authorization. Tests: `go -C cmd/adam-ai test ./...` (umask 0022).

## Specs

- S1 · «cuando demuestre mi herramienta quiero que use playwright, se abra una web y ver como interactua con ella»: the user browser has network access and a visible window; Adam navigates, types and clicks step by step.
- S2 · Reported result «getaddrinfo EAI_AGAIN testfire.net»: caused by the sandbox without network, not by the operator's DNS.
- S3 · Announced after the Kali validation: an explicit request with its target needs no second confirmation in the chat; **Try again** keeps the selection; focus starts on **Continue**; a full disk is named.
- S4 · «yo me conecto por ssh a la maquina linux … no me abre firefox o alguna pagina para ver la interaccion en tiempo real»: from a remote shell the browser opens on the local desktop of the same account.
- Kept: approval per call, only Adam receives the tools, no project, profile or HOME in the browser sandbox; released definitions are recognized and upgraded.

## Tasks

- T1 · S1–S3 · inline · `mcp_browser_linux.go`, contract text, small installer fixes, tests and docs.

## Log

L1 · 2026-12-25 · Owner request, verbatim:

```text
cuando demuestre mi herramienta quiero que use playwright, se abra una web y ver como interactua con ella
pero le dije esto
usa playwrigt para ver su codigo fuente
```

L2 · Kali validation of v0.1.6-preview.3 reported by the owner: five servers connected, `adam_user_burp_base64_encode` executed against a real Burp, an Interactsh session created and closed on `oast.pro`, and `build` without the Burp tool.

L3 · Checked with the real installer, OpenCode 2.4.3, the pinned Firefox and a private X display: four approvals (navigate, type, type, click) and a visible window with the form filled and submitted; `build` was offered no browser tool. A public site also loaded. Risk: item 2 (wider sandbox: network and X11).

L4 · Independent verifier: 5 blockers, one correction batch. B1: Adam performs the X11 connection setup with the cookie the browser would choose and starts without a window if it is refused, stale or remote. B2: the documents and the plan now say that a compromised browser could control the desktop, and that abstract sockets are shared even without a window. B3: Adam calls Interactsh without `server` unless the operator names one, so a configured token goes only to the configured server (confirmed in the package source). B4: a full disk is named during extraction too. B5: architecture text updated. Also: `browser_run_code_unsafe` is denied and not offered; the contract asks when a target is not in the recorded scope or breaks its window or rules; the result screen starts on **Show more** when it does not fit. Real host rerun: visible window with a valid cookie, no window without one, both complete the form. Known and unchanged from v0.1.6-preview.3: projects installed with v0.1.3-preview.1 to v0.1.5 report a conflict in `adam-document-operator`.

L5 · Recheck: B1–B5 closed, no direct regression.

L6 · 2026-12-25 · Owner authorization to publish v0.1.6-preview.4 with the same procedure (commit, annotated tag and its push, prerelease with the package and `SHA256SUMS`, public download check, normal push to `main`):

```text
si autorizo
```

L7 · v0.1.6-preview.4 published (75fd28f91, tag cb073298e; RDD review-d2f8c7cb82a1a9cf approved). CI fails only on the three inherited upstream tests.

L8 · 2026-12-26 · Owner report, verbatim:

```text
Tengo otro problema yo me conecto por ssh a la maquina linux, le dije que hiciera la prueba y el hace todo el proceso con playwright pero no me abre firefox o alguna pagina para ver la interaccion en tiempo real
```

Cause: no `DISPLAY` over SSH, and the OpenCode background service keeps the environment it started with (measured on 2.4.3: a later client with `DISPLAY` does not change it; `opencode service restart` does). Adam now falls back to a local display whose cookie the account holds. The tests use a private socket directory instead of the real one, and one covers the launched command. Risk: item 2 (chooses a display by itself).

L9 · 2026-12-26 · Owner confirmed in Kali that the window opens after `export DISPLAY=:0` and `opencode service restart`, and authorized: «si quedi todo listo, haz el commit y el push». Independent verifier: 3 blockers, one correction batch. A display found by Adam must now be a real socket served by root or the same account, with access control enabled (X11 `ListHosts`) and an own cookie; the abstract socket must belong to the same server; the search ends in three seconds; the requested `DISPLAY` is tried first with every cookie file.

L10 · Recheck: the 3 blockers are closed, with a real window over `DISPLAY=localhost:10.0`. Known limit: several silent servers with lower numbers can use up the three seconds, and the browser then runs without a window.
