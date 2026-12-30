---
name: adam-web-recon
description: "Trigger: reconocimiento web, web recon, mapear aplicación, endpoints, content discovery, tecnologías. Map entry points, roles and technology before testing."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use to build or extend the attack surface of a named web application.

## Hard Rules
- Browse as a user first. Word lists, subdomains and ports come after, with `adam-scan-tools`.
- Do not submit destructive or irreversible forms while exploring (delete, pay, send, invite).
- A path seen in code or `robots.txt` is a candidate until a response confirms it.

## Decision Gates
| Signal | Next |
| --- | --- |
| Same status and length for a random path | Soft 404: compare bodies, not codes |
| Single-page application | Read network requests and script bundles; links are incomplete |
| `/graphql`, `/api`, versioned paths, OpenAPI, WebSocket | Record as API surface; compare old and new versions; note whether introspection or a schema answers |
| Source map, `.git/HEAD`, backup or debug page answers | Fetch only enough to prove exposure, then ask before going further |
| Different header order, error page or cookie between paths | Several backends: test each separately |

## Execution Steps
1. `browser_navigate`, then `browser_snapshot` and `browser_network_requests`. Use `browser_network_request` for headers and bodies that matter. Repeat for each role.
2. Request the cheap, high-value files one by one: `/robots.txt`, `/sitemap.xml`, `/.well-known/security.txt`, `/.well-known/openid-configuration`, and an invented path for the error baseline.
3. Read first-party scripts (`browser_network_requests` with `static: true`, then the response body) for routes, parameters, roles, feature flags, hosts, keys and `sourceMappingURL`. Classify a key by what it grants; public client identifiers are not secrets.
4. With Burp connected, `get_proxy_http_history_regex` limited to the target host shows what the browser, or the operator, already sent. Never read unrelated history.
5. Infer technology from at least two independent signals (headers, cookie names, error format, asset paths). Give a version only when the server states it, and a known vulnerability only as a lead: version, affected range and the precondition to check.
6. For every entry point record: method, path, parameters (query, body, header, cookie, path segment), authentication, role, object identifiers, content type, state change and where input reappears.

## Output Contract
Return an entry-point table, trust boundaries (browser, edge, application, API, identity provider, storage), technology with its evidence, and the five most promising hypotheses with the specialist skill for each. List what you could not see and why.
