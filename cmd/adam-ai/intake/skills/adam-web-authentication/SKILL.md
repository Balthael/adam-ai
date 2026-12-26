---
name: adam-web-authentication
description: "Trigger: login, autenticación, sesión, contraseña, reset, MFA, bloqueo, enumeración de usuarios, session fixation. Test how identity is established and ended."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use for registration, login, recovery, MFA, session lifecycle and logout. Tokens and federation belong to `adam-web-token-review`.

## Hard Rules
- Use only accounts the operator supplied or you registered with permission.
- At most three failed logins per account in total, enumeration included, unless the operator states the lockout policy and a limit. Use invented names for the unknown-user side.
- Reset only your own test accounts. Default credentials: only for an identified product and with approval.

## Decision Gates
| Observation | Interpretation |
| --- | --- |
| Known and unknown users differ in text, status, length, redirect or stable timing | Account enumeration. Status or text needs two samples; timing needs more than the limit allows, so prepare it for the operator |
| Session identifier unchanged after login | Fixation candidate: confirm that a pre-login value becomes authenticated |
| Request works after logout with the old session | Server did not revoke it; hiding the page is not logout |
| MFA page appears but another authenticated route answers | Step enforced only in the interface |
| Reset link built from `Host` or `X-Forwarded-Host` | Poisoning candidate: prove only with your account and a callback host |

## Execution Steps
1. Record the normal flow in the browser: requests, redirects, cookies set and changed, tokens in URLs or storage.
2. **Login:** compare error behaviour; ask for the limit policy or prepare that test: does it follow account, address, session or a client header? Try the same login through API, mobile and legacy routes.
3. **Recovery:** token entropy, single use, expiry, binding to the account, invalidation after use and after a password change; whether changing the account field in the final request changes the victim.
4. **MFA:** skip the step, reuse a code, use another account's code, repeat attempts, remember-device token, recovery codes, and disabling MFA without the second factor.
5. **Session:** scripts cannot read an HttpOnly cookie: an empty comparison proves nothing. For fixation the operator compares the identifier before and after login and replays the old one in Burp. Check rotation at login and privilege change, idle and absolute expiry, revocation at logout, password change and role removal, concurrent sessions. Use `adam-cookie-attribute-review` for flags.
6. **Sensitive changes:** email, password and MFA should require recent authentication; test each server-side.
7. Decode opaque values (Base64, URL) to look for predictable or client-controlled state. Do not generate guesses in volume; prepare the experiment for the operator.

## Output Contract
Return the state diagram in words (anonymous, partial, authenticated, privileged, ended), each transition that the server failed to enforce with evidence, and untested transitions. Separate missing hardening from an actual takeover path.
