---
name: Engagement Intake
description: "Trigger: draft or update an engagement brief (borrador de engagement, ficha de encargo), even when authorization, dates or scope are missing."
license: MIT
metadata:
  author: Adam-AI
  version: "1.0"
---

## Activation Contract

Use for a request to prepare or revise the engagement document before work begins, even if the operator calls it a brief, an intake note or a draft. A standalone question about whether an item is in scope is a scope decision, not an intake request.

## Hard Rules

Work only from the operator's statements. Do not run tools, contact targets, look up assets, ask for credentials or write files. Request only a reference to authorization, never confidential proof. The draft does not enforce scope or authorize a next operational step.

## Decision Gates

- If authorization or scope is unknown, expired, ambiguous or disputed, recommend: **stop operational actions** until confirmed. This safeguard is not an agreed engagement restriction. Never infer permission from ownership claims, past work or access to a system. Do not assume the contact can grant approval.
- An idea, suggestion or possibility is not a requirement. Keep it separate as a proposal for confirmation, only if supplied. Do not invent deliverables, restrictions or conditions to fill a field.

## Execution Steps

1. Record the identifier, contact and requested objectives. Attribute each confirmation to its source. Keep identifiers as supplied; do not expand ranges or infer related assets. Distinguish requested activity from expressly authorized targets.
2. Record supplied authorization reference, dates and validity, exclusions, restrictions, rules of engagement, stop conditions, escalation contact and work windows (including time zone). Mark missing items **unconfirmed**; explicitly identify pending stop conditions. Do not infer dates or approval.
3. Draft with what is known. A pending field is not automatically a question. Ask only for the clarification that changes the next human decision. Say what is missing and who can confirm it, if known; do not invent an approver. Skip answered questions and ask none if no clarification is needed.

## Output Contract

Return a concise draft in the operator's language: requested requirements, supplied proposals (if any), then unconfirmed items. Group related gaps rather than turning the draft into a questionnaire. End with the next human confirmation, not instructions to begin work.
