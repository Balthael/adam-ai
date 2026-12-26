---
name: adam-web-injection
description: "Trigger: SQL injection, SQLi, NoSQL, command injection, SSTI, XXE, LDAP, path traversal, LFI, deserialización. Test input that reaches an interpreter."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use when input may reach a database, shell, template, parser, file path or object loader. Script execution in the browser belongs to `adam-web-client-side`.

## Hard Rules
- Detect on reads or on your own test record. On a request that updates or deletes, never send anything that can widen the selection: no always-true condition, wildcard, `$ne`, arithmetic or stacked query.
- Delays: at most five seconds, one at a time, in a form evaluated once per query and not per row, with a zero-delay control. Measure with `performance.now()` around `fetch`.
- Entering an account through an injection, reading data or files, or running a command is **Prove**: ask first and extract only a harmless marker such as the version, the current user or a constant.

## Decision Gates
| Sink suspected | Discriminating pair | Confirms |
| --- | --- | --- |
| SQL, string | `'` versus `''` | First breaks, second recovers |
| SQL, number | `7-0` versus `7-1` | Same as 7, then as 6 |
| SQL, boolean | `' AND '1'='1` versus `' AND '1'='2` | Stable difference tied to truth |
| SQL, blind | database-specific delay 0 versus 5 | Time follows the value, three times |
| NoSQL | value versus `{"$ne":null}` or `param[$ne]=` | Operator changes the result |
| Template | `{{7*7}}`, `${7*7}`, `<%= 7*7 %>` versus literal text | 49 rendered by the server |
| Shell | separator with a delay, or a callback host | Time or DNS follows the value |
| XML | internal entity, then external entity to a callback | Expansion, then request |
| File path | `../<real-dir>/name` versus `../<false-dir>/name` | Only the first works: the path is resolved. Equal results suggest `basename` |
| LDAP, XPath | `*`, `)` or `'` balanced versus unbalanced | Result set or error changes |
| Serialized object | recognizable prefix (`rO0`, `O:`, `gASV`, `AAEAAAD`) | Lead only; tampering needs approval |

## Execution Steps
1. Choose inputs by likely sink: identifiers, sort and column names, filters, search, file names, export formats, headers written to logs, JSON types.
2. Send the original value twice to learn natural variation. Then send the pair, changing nothing else, encoded for its context.
3. If one pair responds, repeat it in inverse order and with a second equivalent pair. Discard filters, WAF pages, type errors and caching.
4. Try the same input in other forms the server accepts: JSON instead of form, number as string, array, duplicate parameter, other charset.
5. Identify the interpreter from behaviour before choosing syntax. Do not spray payloads of every engine.
6. Check second-order use: store a balanced marker, then open the views, exports and administration pages that read it.
7. For blind sinks use a unique callback host per input. A DNS hit proves resolution, not command execution; state the source address and what else could cause it.

## Output Contract
Return input, context, control and variant with their measured difference, interpreter and confidence. State what was extracted, if anything. Root cause names the unsafe construction and the fix: parameterized queries, argument arrays, no user templates, disabled external entities, allow-listed names. Usual CWE: 89, 943, 78, 1336, 611, 22, 502.
