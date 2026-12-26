---
name: adam-web-token-review
description: "Trigger: JWT, token, OAuth, OIDC, SAML, SSO, refresh token, redirect_uri. Review and test signed tokens and federated login."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use when identity or permission travels in a signed token or through an identity provider.

## Hard Rules
- Decode locally; never paste a live token into chat, files or a third-party site. Show claim names and non-sensitive values.
- Decoding is not a vulnerability: JWT payloads are readable by design.
- Test the application. The identity provider is a separate target unless named.

## Decision Gates
| JWT check | Vulnerable if |
| --- | --- |
| Change one harmless claim, re-encode valid JSON, keep the signature | Still accepted: signature not verified |
| HS256 with a weak secret | Offline guess: the operator runs it on a test token |
| `alg` set to `none`, empty signature | Accepted |
| RS256 changed to HS256 signed with the public key | Accepted: key confusion. Needs signing outside these tools: prepare it for the operator |
| `kid`, `jku`, `x5u`, `jwk` influence key choice | A callback, file or query effect follows your value |
| Expired token, or token of another audience, issuer or environment | Accepted |
| Token used after logout, password change or role removal | Accepted: no revocation. Severity depends on remaining life and sensitivity |

| OAuth or OIDC check | Vulnerable if |
| --- | --- |
| Unregistered `redirect_uri`: extra path, subdomain, encoded or duplicate value | Accepted is a defect; impact needs a location the attacker controls |
| `state` missing, fixed or not bound to the session | Login or account linking completes in another session |
| PKCE verifier omitted or changed | Exchange succeeds. `plain` accepted is hardening |
| Code reused, or used by another client | Second exchange succeeds |
| `nonce`, `aud`, `iss` or `email_verified` ignored | Identity of another context is accepted |

## Execution Steps
1. Map issuer, client, scopes, response type, where each token lives (cookie, storage, URL) and who validates it.
2. Establish a control: an unmodified token works, no token fails. Without both, a result means nothing.
3. Change one property per request, with `fetch` for bearer tokens or Burp for cookies, and compare against the control on a harmless endpoint such as the profile.
4. Test claim changes (`sub`, `role`, `tenant`, `scope`) only after proving a signature bypass, or where the API trusts a separate unsigned field.
5. For SAML, check signature coverage, audience, recipient, expiry and replay. Signature wrapping and XML edits need a prepared assertion and approval.
6. Check leaks: tokens in URLs, `Referer`, logs, third-party scripts, or storage readable by scripts.

## Output Contract
Return the validation matrix: check, control result, variant result, evidence ID, verdict (*accepted*, *rejected*, *not tested*). State the attacker position each accepted variant needs and whether it gives another user's identity.
