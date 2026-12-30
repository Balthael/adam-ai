---
name: adam-web-assessment
description: "Trigger: web pentest, pentesting web, hacking web, auditar un sitio, web assessment. Lead an authorized web test: scope, coverage, proof and report."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Load first when the operator asks to test, attack or assess a web application. Keep the lead; load one specialist at a time.

## Hard Rules
- Test only hosts the operator named. SSO, CDN, payment and other third-party hosts stay out until named.
- **Observe** (browse, read responses) and **Probe** (one harmless request, on a read or your own test record, that separates vulnerable from safe) are covered by a request that names the target. **Prove** (another person's data, a bypassed login, extraction, any wider effect) needs one explicit yes to the exact effect.
- Never, without a specific instruction: denial of service, volume password guessing, changes to data that is not your test record, reading more of someone's data than one marker, executable uploads, persistence.
- Prefer that the operator logs in, in the visible window. Passwords and session values go only inside tool calls; write `[redacted]` elsewhere.
- A banner, reflection, error or scanner issue is a lead. A finding needs a tool result that rules out the alternative.

## Decision Gates
| Question | Skill |
| --- | --- |
| What exists, where is input? | `adam-web-recon` |
| Login, reset, MFA, session | `adam-web-authentication` |
| JWT, OAuth, OIDC, SAML | `adam-web-token-review` |
| Another user's or role's data and actions | `adam-web-access-control` |
| Input reaching SQL, shell, template, parser, file path | `adam-web-injection` |
| Server fetches, uploads, proxies, caches | `adam-web-server-side` |
| Code or trust in the browser | `adam-web-client-side` |
| Prices, limits, steps, races | `adam-web-business-logic` |
| Exposed panels, debug, headers, methods, versions | `adam-web-configuration` |
| Directories, subdomains, ports, TLS, CVE | `adam-scan-tools` |

- **Sessions:** one browser context per account: `browser_tabs` with `action: new` and `isolatedContext: "A"`, then `"B"`. Contexts share nothing.
- **Authenticated requests:** `browser_evaluate` with same-origin `fetch` and `cache: 'no-store'` sends that context's cookies unseen. Return only status, `redirected`, length, `performance.now()` time and a marker.
- **Exact bytes** (`../` paths, `Host`, `Origin`, `Cookie`, duplicates, cache tests): Burp `send_http1_request` or `send_http2_request`. They return no timing.
- **Blind callbacks:** Interactsh or, in Burp Professional, Collaborator.
- **Parallel requests, guessing, attacker hosting:** prepare it for the operator with Burp `send_to_intruder` or `create_repeater_tab`, or the file to host; give the stop condition.
- Block page, lockout, repeated 5xx or unexpected data: stop that test and report it.

## Execution Steps
1. State target, accounts and exclusions in one line and open the target in the same turn. Missing accounts do not delay it: ask with the first results for two of one role and one of a higher role.
2. Map before attacking. Rank hypotheses by impact and evidence, not by this table's order.
3. For each one write: *if X is flawed, Y will differ*. Send a control and a variant that change one thing; compare status, length, a body marker and time. Repeat once to discard noise, then try to refute it.
4. Record E1, E2… with request, account, decisive response excerpt and time; use `adam-work/evidence/` when available.
5. After each confirmed flaw ask what it enables with the others. Prove only the shortest useful chain.

## Output Contract
Lead with confirmed findings by impact, then leads, then a coverage table: area, tested or not, reason. Per finding: affected request, preconditions, steps, evidence IDs, confirmed versus potential impact, root cause, fix, retest and CWE; CVSS only with a justified vector. Never call the site secure or a finding validated.
