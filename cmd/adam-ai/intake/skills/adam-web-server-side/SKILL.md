---
name: adam-web-server-side
description: "Trigger: SSRF, subida de archivos, file upload, request smuggling, web cache poisoning, host header, webhooks. Test server fetches, files, proxies and caches."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use when the server fetches a URL, processes a file, or sits behind proxies or a cache.

## Hard Rules
- SSRF: first a callback host you control. Loopback, private ranges and cloud metadata need approval that names them. Never read credentials: a role name or status proves reach.
- Uploads: inert files with a unique marker. No web shells, archives that expand, or malware samples.
- Cache: first prove that a buster is part of the key: a new value misses, the same value hits. If you cannot, stop: the test could poison a shared entry for real users.
- Smuggling: the operator runs it, off shared production. Your part is the lead and the prepared request.

## Decision Gates
| Feature | Test | Confirms |
| --- | --- | --- |
| URL parameter, webhook, import, avatar by URL, PDF or image rendering | Unique callback host | Request from the server, not from your browser |
| Allow-list | Userinfo `@`, alternate IP notation, DNS name; a redirect needs a host of the operator | Fetch passes the filter |
| Blind fetch | Callback host versus an unresolvable name | Stable difference in time or error |
| Upload | Extension, type and content disagree | Stored and served as an active type on an application origin |
| File name | `../`, separators, very long or Unicode name | Written or served outside its folder |
| Processed file | SVG, office or XML with an external reference to a callback | Parser fetches it |
| Host headers | `Host` duplicated, `X-Forwarded-Host`, absolute URI | Value reaches links, redirects or routing |
| Unkeyed input | With a proven buster: send the header, then a clean request with the same buster | Second response keeps the value |
| Input copied to a response header or redirect | Encoded CR LF plus a harmless header name | The new header appears on its own line |
| Edge and origin differ on `Content-Length` and `Transfer-Encoding` | Prepared pair for the operator in Repeater | Only the desynchronizing one delays or affects the next request on that connection |
| Path confusion | `/account/x.css`, `/account;x.css`, encoded delimiters | Private page stored by the cache |

## Execution Steps
1. Find the fetcher and record its user agent, source address, methods, headers and whether it follows redirects or returns the body.
2. Separate DNS from HTTP interactions. DNS alone may come from a resolver, scanner or mail filter.
3. For uploads follow the whole life: validation, renaming, storage origin, response `Content-Type`, `Content-Disposition`, access control on the resulting URL and deletion.
4. For caches identify the key: vary one component at a time and read `Age`, `X-Cache`, `Vary` and time.
5. For proxies compare how edge and origin treat path, encoding, duplicate headers and method. Report disagreement as a lead until it changes access or content.

## Output Contract
Return the flow (input, component, destination), the evidence that the server acted, filters that held and failed, and reachable impact without using it. Fixes: allow-list resolved destinations and recheck after redirects, separate download origin, normalized keys, one parser for edge and origin. Usual CWE: 918, 434, 444, 524, 644.
