---
name: adam-web-access-control
description: "Trigger: control de acceso, autorización, IDOR, BOLA, BFLA, escalada de privilegios, multi-tenant, mass assignment. Test who can read or do what."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use whenever a request names an object, a role, a tenant or a privileged action. This is usually the most valuable web test.

## Hard Rules
- Use objects of your own test accounts. With one account only, ask for a second one; without it, touching one neighbouring object is **Prove** and needs an explicit yes.
- Return a marker you planted, status and length, not the whole body.
- Prefer reads. For writes, change a record you created and restore it.
- A 200 is not proof: the body must contain data or an effect that the identity should not have.

## Decision Gates
| Variant answers | Meaning |
| --- | --- |
| B's session returns A's private marker | Horizontal flaw, unless the object is public or shared with B |
| User session completes an administrator action, verified afterwards | Vertical flaw confirmed |
| No session returns the same data | Missing authentication; check whether it is intentionally public |
| 403 for GET, success for another method, version, format or path spelling | Inconsistent enforcement |
| 200 with empty, generic or own data | Not a flaw; record as enforced |
| Identifier is a UUID | Harder to guess, not protected: look for places that disclose it |

## Execution Steps
1. Build a matrix: actions and objects as rows; anonymous, user A, user B and administrator as columns; expected result in each cell. Ask the operator where the rule is unclear.
2. Give A's object a unique marker. Send the same request from context A (control), from B and from a clean context.
3. Move the identifier everywhere it may be read: path, query, JSON body, nested object, header, cookie, GraphQL variable, file name, export, batch and search endpoints.
4. Try the alternatives that skip a check: other method, `X-HTTP-Method-Override`, older API version, trailing slash, case, encoded separator, duplicate parameter, array instead of value, `X-Original-URL`.
5. **Mass assignment:** compare fields in responses with fields in requests; add one such as `role`, `ownerId`, `verified` or `price` to your own record and read it back.
6. **Excessive data:** compare the raw response with what the page shows.
7. **Tenants:** repeat with an organization identifier, invitation, shared link and webhook. Check nested objects: parent authorized, child of another tenant.
8. **Second order:** a removed user, a downgraded role, an expired share and a queued export.

## Output Contract
Return the matrix with expected and actual results and evidence IDs. For each deviation give identity used, object owner, field or effect exposed, scale (one record or enumerable, without enumerating) and the missing server-side check. Usual CWE: 639, 862, 863, 915.
