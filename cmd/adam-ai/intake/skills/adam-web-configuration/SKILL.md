---
name: adam-web-configuration
description: "Trigger: configuración insegura, cabeceras de seguridad, panel expuesto, debug, listado de directorios, métodos HTTP, versiones, CVE, dependencias, subdomain takeover."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use for what the deployment exposes: components, defaults, headers, errors and leftovers.

## Hard Rules
- Confirm exposure with the smallest read. Do not download repositories, backups, dumps or logs, and do not use a credential or key you find: report type and place, redacted.
- Do not log in to an exposed panel without approval.
- A version number is a lead. Never claim a CVE applies without its precondition.
- Missing headers are hardening. Group them in one finding and rate them low unless they enable another flaw.

## Decision Gates
| Signal | Check | Finding when |
| --- | --- | --- |
| Error page | One invalid type or unknown route | It discloses code, queries, paths or secrets, not only a product name |
| Directory without index | One request | It lists files not meant to be public |
| `.git/HEAD`, `.env`, source map, backup, debug route | With `browser_evaluate`, return only status, length and whether an expected pattern matches (`ref:`, `NAME=`), never the text | The pattern matches and an invented path does not |
| `/actuator`, `/metrics`, `/server-status`, consoles | Index only | It exposes sensitive data or actions without authentication |
| `OPTIONS` lists PUT or DELETE | Ask before trying on your own unique path | The effect is real, not only announced |
| `TRACE` | One request | It echoes the request; low impact in current browsers |
| Library with a known flaw | Version, affected range, reachable function | All three hold, or say which is missing |
| Host name whose DNS points to an unclaimed service | CNAME supplied by the operator, plus the provider's error page | Both agree. Without the CNAME it is a lead; claiming the resource needs approval |
| Cloud storage URL | One listing or one object of yours | Public access contradicts its purpose |

## Execution Steps
1. Take the technology and hosts from `adam-web-recon`. Set the baseline with an invented path on each host.
2. Check by hand the few leftovers that match the technology. Lists and known exposures go through `adam-scan-tools`.
3. Read headers on an HTML page, an API response, an error and a download: they often come from different layers. Look at `Content-Security-Policy`, `X-Content-Type-Options`, framing control, `Referrer-Policy`, `Cache-Control` on private pages, and version banners.
4. Evaluate CSP by its weakest source: `unsafe-inline` without nonce or hash, wildcards, `data:`, hosts serving JSONP or user files, missing `base-uri` and `object-src`.
5. Use `adam-http-transport-review` for HSTS and `adam-cookie-attribute-review` for cookies. For TLS versions, ciphers and certificate use `adam-scan-tools`; without its tool mark them not tested.
6. For a private page, check whether the browser or a shared cache keeps it after logout.

## Output Contract
Return exposed item, evidence ID, what it reveals, who can reach it, whether it was used (it should not be) and the fix at the layer that caused it. Separate exposure, outdated component and hardening. Usual CWE: 200, 209, 548, 538, 489, 1104, 693.
