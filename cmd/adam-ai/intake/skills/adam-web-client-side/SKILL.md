---
name: adam-web-client-side
description: "Trigger: XSS, DOM XSS, CSRF, CORS, clickjacking, CSP, postMessage, open redirect, prototype pollution. Test what runs in or trusts the browser."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use for script injection, cross-origin trust, browser storage and framing.

## Hard Rules
- Payload effect: a harmless marker, such as `document.title='adam-xss'`. Never read cookies, send data out or target real users.
- Stored payloads only in a record you own; delete it afterwards and say where it could have been seen.
- Reflection is a lead. XSS is confirmed only when the browser executes it, checked with a tool.

## Decision Gates
| Input lands in | Break-out to try |
| --- | --- |
| HTML text | `<img src=x onerror=…>` or `<svg onload=…>` |
| Quoted attribute | close the quote, add an event handler |
| `href` or `src` | `javascript:` scheme |
| Script string | close string and statement, or `</script>` |
| JSON inside a page | `</script>`, then the parser that reads it |
| DOM sink (`innerHTML`, `eval`, `document.write`, `location`) | source: fragment, query, `name`, `postMessage`, storage |
| Client template | expression syntax of that framework and version |

| Trust issue | Real only if |
| --- | --- |
| CORS reflects any `Origin` | Credentials allowed, private data in the response, and the browser really sends the credential cross-site: `SameSite=None` cookie, not a header token |
| CSRF token missing | State changes, cookies are sent cross-site (`SameSite`, method) and no other check exists |
| WebSocket accepts a foreign `Origin` | Its handshake relies on a cookie sent cross-site and it returns private data or acts |
| Login without CSRF token | The victim can be left in the attacker's account with a useful effect |
| Framing allowed | A sensitive action works in one or two clicks |
| `postMessage` without origin check | The handler reaches a sink or private data |
| Open redirect | It leads to token leakage or a filter bypass; alone it is low |
| Missing CSP or header | Hardening; not a vulnerability by itself |

## Execution Steps
1. Send a unique marker with `"'<>&` in one input and see where it reappears, in the response and in the DOM (`browser_evaluate`), and how each character is encoded.
2. Choose the payload for that exact context. Load it in the browser, then read `document.title`, dialogs or console to confirm.
3. If blocked, name the control: encoding, sanitizer, CSP or framework. Test the gap of that control, not a list of payloads. Quote the CSP directive that allows or stops it.
4. For DOM flows search first-party scripts for the sources and sinks above and trace the value between them. Try `__proto__` or `constructor.prototype` where objects are merged, and look for a gadget.
5. For CSRF repeat the action on your record without token, with another session's token, with another method and content type. The cross-site page itself is hosted by the operator.
6. For CORS send with Burp `Origin` as an unrelated host, `null`, a look-alike suffix and a subdomain; compare `Access-Control-Allow-Origin` and `-Credentials`.
7. Check storage for tokens and private data that scripts can read, and whether logout clears it.

## Output Contract
Return source, context, sink, payload, browser evidence, required user action, victim role and what an attacker could do in that origin. Give the fix at the sink: contextual encoding, safe API, sanitizer, strict origin list, token plus `SameSite`. Usual CWE: 79, 352, 942, 1021, 346, 601, 1321.
