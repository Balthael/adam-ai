# Web testing skills

Branch: detached worktree `adam-ai-worktrees/web-skills`, based on `729c3de34`. Commit, push, tag and release need separate owner authorization. Tests: `go -C cmd/adam-ai test ./...` (umask 0022).

## Specs

- S1 · «Si empecemos por web, debe ser muy robusta, un experto eh hacking web»: Adam plans, tests, proves and reports a web assessment at expert depth, with the tools it really has.
- S2 · «ahora debemos empezar a probar las skills, para cada area»: the web skills can be tried from ordinary requests; other areas follow.
- Design source: `adam-ai.md` §24 (skills are procedures, not giant prompts) and §25 (Web Assessment). Kept: approval per call, scope, evidence, findings decided by the operator, reserved Exploitation phase.

## Tasks

- T1 · S1, S2 · inline · ten skills, contract section, permissions, upgrade from released generations, tests and docs.
- T2 · S2 · operator · behavior with a real model in Kali.

## Log

L1 · 2026-12-26 · Owner requests, verbatim:

```text
si quedi todo listo, haz el commit y el push, ahora debemos empezar a probar las skills, para cada area
```

```text
Si empecemos por web, debe ser muy robusta, un experto eh hacking web
```

L2 · Differs from the names listed in `adam-ai.md` §24 (web-recon, content-discovery, auth-analysis, authorization-analysis, jwt-analysis): they are covered and extended to injection, server side, client side and business logic, with a lead procedure. Sources: OWASP WSTG checklist (main), OWASP Top 10:2025, PortSwigger `mcp-server` `Tools.kt`, and the tool lists of the pinned Playwright and Interactsh servers. WSTG IDs are not cited because they changed between versions.

L3 · Each skill stays under the 1000-token limit of `docs/skill-style-guide.md`. OpenCode 2.4.3 loaded them from a project and from the user installation. Loading a skill grants no tool: other agents can also read them, as with the previous ones. Not verified: how well a real model applies them. Risk: item 3 (changes the agent contract).

L4 · Independent verifier (technical review): 6 blockers, one correction batch. Injection probes stay on reads or own records and cannot widen a write; the path pair compares a real with a false directory; cache tests need a proven key; another person's object is **Prove**; CORS and CSRF require the credential to travel cross-site; signature tests change a claim in valid JSON, and a token alive after logout is a flaw. Also: two sessions through named `isolatedContext` tabs and same-origin `fetch`, checked on the pinned Playwright (isolated cookies, HttpOnly values never shown, timing available); the operator hosts cross-origin pages and runs volume, races and smuggling; WebSocket, login CSRF, CRLF and weak HS256 secrets; a tenth skill for configuration; the contract allows asking for test accounts. A foreign skill with the same ID blocks the plan and is preserved (tested). Not covered yet: GraphQL and gRPC beyond mapping, which belong to the API area.

L5 · Recheck: the 6 blockers are closed. Seven smaller points fixed: leftovers such as `.env` return only a pattern match, never text; HttpOnly identifiers are compared by the operator; `fetch` uses `no-store` and reports redirects, and exact paths and cache tests go through Burp; a takeover needs the CNAME; README rows.

L6 · 2026-12-26 · Owner authorization to publish v0.1.6-preview.5 with the same procedure (commit, annotated tag and its push, prerelease with the package and `SHA256SUMS`, public download check, normal push to `main`):

```text
si autorizo
```
