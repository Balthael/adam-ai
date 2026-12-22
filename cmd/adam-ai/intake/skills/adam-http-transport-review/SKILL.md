---
name: adam-http-transport-review
description: "Trigger: HSTS, Strict-Transport-Security, transporte HTTPS. Review the policy advertised by a selected synthetic response."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use for claims about advertised HSTS duration or subdomain coverage in a supplied HTTPS response, including comparisons after a configuration change.

## Hard Rules
Use only the selected response and its stated origin and scheme. Do not open a URL or infer current browser state, TLS configuration, preload status or site-wide coverage.

## Decision Gates
- Prefer the already selected response over tool setup. For a response saved by the operator in Burp, ask only for the evidence ID, scheme and selected HSTS field (or the operator's statement that the complete header section had no such field). Do not use the cookie projection for HSTS, connect to MCP, or ask for a raw message. No Burp installation is needed to interpret an excerpt.
- A single valid positive `max-age` advertises a lifetime in seconds. Zero does not advertise a positive lifetime. Do not interpret a field received over plain HTTP as an effective HSTS update.
- `includeSubDomains` describes advertised scope, not evidence about a different host. An incomplete extract cannot prove a field was omitted. If syntax or context is ambiguous, say so.

## Execution Steps
1. Match the exact claim to the field, scheme and evidence ID.
2. For comparable before/after samples, identify the changed directive and cite both IDs. Keep missing context separate from observation.

## Output Contract
Return the advertised policy and a short citation. State what the sample cannot establish; leave the finding decision to the operator.
