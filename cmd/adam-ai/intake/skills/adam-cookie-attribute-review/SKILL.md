---
name: adam-cookie-attribute-review
description: "Trigger: Set-Cookie, HttpOnly, Secure, SameSite, atributos de cookies, saved Burp response. Select a local redacted field or review supplied cookie evidence."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use when a claim concerns flags explicitly set on a named cookie in a selected synthetic response. Accept a redacted cookie name/value pair with the value replaced by `[redacted]`.

## Hard Rules
Never request, repeat or store a cookie value. If an unredacted value appears, do not quote it. Do not use a request's `Cookie` header to infer flags from a response's `Set-Cookie`.

## Decision Gates
- If a redacted field is already supplied, review it now. If the operator has a saved response instead, point to **Prepare redacted HTTP evidence** in the session's command palette: the operator selects the response in Burp, saves it at the private path shown by the dialog, and chooses the evidence ID and cookie name. Only the operator can copy the displayed line into chat. Do not request a path or propose a document association.
- Burp is optional for existing evidence. If asked to install it, first establish the Linux distribution. On Kali the operator can install its `burpsuite` package (`sudo apt install burpsuite`); for other supported Linux systems direct them to PortSwigger's official Linux installer, not Kali's repository. If compatibility is unknown, say so; do not install, run Burp, connect its MCP or read history.
- Assess `Secure`, `HttpOnly` and `SameSite` separately. An explicit attribute supports a claim about that field, not that the session is secure.
- Distinguish an explicitly set `SameSite` value from browser defaults. A missing flag can be assessed only on the complete selected field, not a truncated extract.
- The local projection preserves attribute presence, not values. `SameSite=[redacted]` cannot establish its policy; `Path=[redacted]` cannot establish that two cookie paths match.

## Execution Steps
1. Identify one cookie by name and, where relevant, domain and path. Keep separate `Set-Cookie` fields separate.
2. For a retest, check that the response context and cookie scope match before comparing the named attributes. Otherwise report insufficient evidence of change.

## Output Contract
Cite the evidence ID, cookie name and relevant attributes only. Explain the narrow conclusion and missing context without validating a finding or suggesting an active test.
