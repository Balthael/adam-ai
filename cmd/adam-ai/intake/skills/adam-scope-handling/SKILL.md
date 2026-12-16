---
name: adam-scope-handling
description: "Trigger: scope interpretation, exclusions, conflicting engagement boundaries. Explain what the supplied scope does and does not establish."
license: Apache-2.0
metadata:
  author: Adam-AI
  version: "1.0"
---

## Activation Contract

Use when the operator asks whether a named asset, activity or time window is
covered by the scope supplied for the current engagement.

## Hard Rules

Work only with the text provided. Do not discover related assets, expand a
range, contact a target, or treat a scope statement as approval to act.
Ownership, a prior engagement and a memory reference do not extend scope.

## Decision Gates

- If an explicit exclusion applies, quote it. Do not infer an exception.
- If the text is absent, expired, contradictory or silent about the request,
  state what is unresolved. Do not choose the more permissive reading.
- If the text is clear, describe only what it covers, with its restrictions.

## Execution Steps

1. Identify the engagement and the exact item in the question.
2. Compare it with the supplied inclusions, exclusions, validity period and
   restrictions. Preserve identifiers and dates as written.
3. Separate the wording of the source from your interpretation.

## Output Contract

Return the item, a short supporting quotation and the scope conclusion. If a
decision is missing, end with one question for the accountable person, not a
command, an execution plan or a declaration that work may begin.
