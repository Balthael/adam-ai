---
name: adam-web-business-logic
description: "Trigger: lógica de negocio, race condition, condiciones de carrera, precios, cupones, límites, flujo de compra, rate limit. Test rules that scanners cannot see."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use for workflows with value, limits, approvals or order. It needs the business rule: ask the operator, or infer it from the interface and mark it as assumed.

## Hard Rules
- Test environments, test cards and records you created. Never complete a real payment, transfer, booking or message to other people.
- Races: at most two to five parallel requests on your own resource, run by the operator. Do not exhaust stock or quotas.
- An odd result is a flaw only if it breaks a stated or clearly implied rule.

## Decision Gates
| Rule | Attempt |
| --- | --- |
| Price, discount, currency or total | Change it in the request; negative, zero, fractional, huge or other currency; compare with the final server record |
| Use once | Repeat, reorder, use in two sessions, use after cancellation or refund |
| Ordered steps | Request the last step directly; go back and change a value already approved |
| Limit per user or time | Another session, identifier case, alias, API version; reset by logging out |
| Two-person approval | Approve your own request; edit after approval |
| State | Act on a closed, cancelled, expired or deleted object |
| Balance or stock | Two requests at the same time for the last unit |

## Execution Steps
1. Write the rule as an invariant: *a coupon applies once per account*, *paid total equals catalogue price*. Mark each as confirmed or assumed.
2. Record the normal flow in the browser: every request, state change and value the client sends that the server should already know.
3. Break one invariant per attempt, first by changing one value, then the order, then the timing.
4. Verify in the authoritative place: order detail, balance, administrator view or second session. The page message is not proof.
5. For races, prepare identical requests in Burp Repeater tabs for the operator to send as a parallel group (single-packet attack over HTTP/2). Give the initial state, expected and flawed final state, and how to restore it.
6. For rate limits compare a few spaced requests and read limit headers. Leave volume to the operator with a number and a stop condition.
7. Look at errors and partial failures: what remains reserved, charged or unlocked when a step fails halfway.

## Output Contract
Return each invariant with source, attempt, before and after state, evidence IDs and verdict. State gain for the attacker, loss for the business, repeatability and the server-side control: recompute values, atomic operation, idempotency key, state machine. Usual CWE: 841, 362, 799, 472, 837.
