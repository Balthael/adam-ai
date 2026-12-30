---
name: adam-scan-tools
description: "Trigger: ffuf, feroxbuster, nuclei, nmap, subfinder, httpx, whatweb, testssl, directorios, subdominios, wordlists, puertos, TLS, escáner. Run the operator's scanners."
license: Apache-2.0
metadata:
  author: "adam-ai"
  version: "1.0"
---

## Activation Contract
Use to find content, hosts, ports, TLS flaws or known exposures with the operator's tools, through `shell`.

## Hard Rules
- Only approved hosts. One simple command per call: no `;`, `|`, `&`, `>`, `$` or `*`; quote a URL that has `?` or `&`.
- Begin with `timeout SECONDS` (1800 or less) and set the rate: 50 requests a second, 300 packets for nmap. These forms run within the approval; other options, tools or hosts ask the operator.
- Never guess passwords, codes or other people's identifiers with a list. Never use `sudo` or install a tool: give the operator the command.
- On a block page, 429 or repeated 5xx, stop and halve the rate once. A scan that `-sa` or `--auto-bail` ended early did not cover its list: say so.

## Decision Gates
LIST is a path that `adam_start_assessment` returned.

| Question | Command after `timeout 900` |
| --- | --- |
| Directories and files | `ffuf -u https://HOST/FUZZ -w LIST -rate 50 -ac -sa -s -of json -o adam-work/evidence/dirs.json` |
| Extensions | the same with `-e .php,.bak,.old,.zip` for the detected technology |
| API routes, parameters | `-u https://HOST/api/FUZZ`, or `-u 'https://HOST/page?FUZZ=1'` with a parameter list |
| Nested directories | `feroxbuster -u https://HOST/ -w LIST --rate-limit 50 -L 1 -d 2 --auto-bail --no-state -q -o adam-work/evidence/tree.txt` |
| Subdomains, without touching them | `subfinder -d HOST -silent -o adam-work/evidence/subdomains.txt` |
| What answers, technology | `httpx-toolkit -u https://HOST -rl 20 -sc -title -td -json`; `whatweb -a 3 --follow-redirect=same-site https://HOST/` |
| Known exposures and CVE | `nuclei -u https://HOST -rl 50 -ni -fhr -etags dos,intrusive,default-login,bruteforce,fuzz -s medium,high,critical -jsonl -o adam-work/evidence/nuclei.jsonl -silent` |
| TLS | `testssl --warnings batch --color 0 -q -p -S -U HOST` |
| Ports and services | `nmap -sT -sV -Pn --open --max-rate 100 --top-ports 1000 HOST` |

## Execution Steps
1. Use the tools that `adam_start_assessment` listed as installed. If one is missing, use another or name the package for the operator.
2. Request an invented path first: it shows a soft 404. Start with the shortest list and choose extensions from the technology.
3. With an excluded path use `ffuf` with a list that does not hold it, and `-a 1` for whatweb. With only a port approved, add `-p PORT` to nmap and `-pt http` to nuclei.
4. For more than two minutes set `background: true` and go on with other tests; you are told when it ends. Run one scanner at a time.
5. If a call returns *To run … within the approval*, add what it names and call it again.
6. Read the output file, not only the screen. Confirm each result that matters with one request in Burp or the browser: a match, a version or a template name is a lead.
7. A subdomain or host you find is not approved: list it and offer a new `adam_start_assessment` with it.

## Output Contract
Return tool, exact command, list and rate, start and end, output file, results confirmed by hand, results discarded and why, and what was not covered. Write session values as `[redacted]`.
