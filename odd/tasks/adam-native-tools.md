# Kali tools through OpenCode's own terminal, then API skills
Base: `v0.1.6-preview.10` (`90e455ec5`), detached worktree `preview6-defensive`. Commit, push, tag and release need separate owner authorization.
Tests: functional tests of the code run here with fake tools that send no traffic. Never run a scanner here, not even against a local server.

## Specs
- S1 · «aunque adam no tiene terminal opencode si tiene terminal y puede ejecutar herramientas», «construyelo asi»: Adam uses OpenCode's `shell`. Accepted table: a known tool (`ffuf`, `feroxbuster`, `subfinder`, `httpx`, `nuclei`, `whatweb`, `testssl.sh`, `nmap`) against the approved host with checked options runs under the single approval; any other command or host asks and shows the command; password guessing, exploitation and extraction always ask.
- S2 · Accepted risks: only simple commands without `;`, `|` or redirections pass alone; what cannot be read asks. The first prompt shows the rate and the total of requests. Directory search is part of the single approval.
- S3 · «uso de herramientas de busqueda de directorios, subdirectorios»: Adam knows when and how to use each tool, saves the output as evidence and confirms each result.
- S4 · Installations up to `.10` are recognized and upgraded; edited files are preserved.
- S5 · «las pruebas las hago yo manualmente porque opus no tiene permiso para ejecutar pruebas de penetracion, eso lo hago yo».
- S6 · Afterwards: API skills and web gaps, then network, Active Directory, cloud and mobile. Third-party skills are references, not copies.
- S7 · «si hay una nueva version y vuelve a instalar debe haber una barra de progreo y se deben actualizar los archivos porque el instalador no indica nada, solo indica que ya existen»: installing a new version over another shows the progress, updates the files and says what was updated, added or already current.

## Tasks
- T1 · S1, S2 · inline, done · command check and budget in the plugin. Risk: item 2 (permission decisions).
- T2 · S1, S4 · inline, done · agent rule, contract, generation `.10`, skills. Risk: item 3.
- T3 · S3 · inline, done · skill `adam-scan-tools`, changes to recon, assessment and configuration.
- T4 · S1, S5 · inline, done · ADR 0012, `adam-ai.md`, guide, installer text, real host with fake tools.
- T5 · S1-S5 · done · verifier, package `v0.1.6-preview.11`.
- T6 · S7 · inline, done · progress and result of an update in `install.sh` and in the configurator, version `v0.1.6-preview.12`. Risk: item 5 (installer) and item 2 (one check of the plugin).

## Log
L1 · 2026-12-30 · Owner, verbatim: «Pero aunque adam no tiene terminal opencode si tiene terminal y puede ejecutar herramientas», then «construyelo asi, pero las pruebas las hago yo manualmente porque opus no tiene permiso para ejecutar pruebas de penetracion, eso lo hago yo».
L2 · Contradiction raised before changing the product: the guide says «Adam has no scanner or shell» and ADR 0008 discarded shell access. `adam-ai.md` §11 and §13 accept native Linux tools and Host capabilities as providers. ADR 0012 records the change.
L3 · Read in OpenCode 2.4.3: a shell call asks with action `shell` and one resource per subcommand, with its arguments; only `cd` and its kin ask for `external_directory`; with a deny rule in force, a command that cannot be analyzed is refused.
L4 · Options read in the tools' own documentation. nuclei leaves out `dos`, `local`, `fuzz` and `bruteforce` by default and contacts a public callback server unless `-ni`; whatweb follows every redirect by default; feroxbuster limits its rate for each directory; ffuf and nuclei can run commands or code with other options.
L5 · Evidence so far, with tools that only print their arguments: 25 commands that run, 13 that go back to Adam and more than 70 that ask, each for the expected reason; the eight forms of the skill run; in real OpenCode 2.4.3, on a new and an upgraded profile, a scanner within the limits runs without a prompt, a missing limit reaches Adam, and other hosts, chains, tools and options ask; `sudo` is refused. The definitions of `.8` to `.10` have literal digests obtained by two independent methods.

L6 · Independent verifier (first pass): 9 blockers, among them that a rate of 0 means unlimited, that `-long` is a bundle of short options in feroxbuster and whatweb, URL credentials, exclusions through `-path` and `-e`, password lists in `dirb/others`, nuclei network templates on a port-only approval, and Allow always saving `timeout *`. RED observed for each, then fixed in one batch, with the follow-ups on the budget refund, stale verdicts, needless prompts and documentation. `-fhr` is now required for nuclei: it keeps redirects on the host.

L7 · Recheck: eight of nine closed; B4 stayed open for httpx, which joins `-u` and `-path`. RED for that and two follow-ups (Ruby files in subfolders for whatweb, a wrong scheme in a suggestion), then fixed. No other defect came from the fixes.

L8 · `v0.1.6-preview.11` prepared locally: reproducible binary `a873a373…`, package `23e7a4b6…`. All packages pass, with the real OpenCode 2.4.3 host; both installer scripts pass; a clean install and an upgrade from the published `.10` finish in a temporary account, with the new plugin, 18 skills and the terminal rules. No scanner was run: the owner tests them in Kali. 

L9 · Owner authorized commits, tag, prerelease and push of `v0.1.6-preview.11`: «Sí, publicar la .11». RDD consent is asked apart.

L10 · RDD granted for `d2f7ea05d..3b8261cf5` (risk, resilience, reliability). Two corroborated CRITICAL roots, fixed in `c58418c47` with RED first: nuclei splits `-u` at commas, and an approval stored by `.8` to `.10` covered the scanners that cost no requests. Approved and acknowledged. Its warnings were then fixed too, RED first: values that nuclei, httpx and subfinder read from a file, lists for the value of a parameter, headers that change the path, a scan that outlasts the approval, a folder where the evidence cannot be saved, and `-sa` and `--auto-bail` in the taught forms. The refund and the background scan are now checked in the real host. Accepted: the rate is for each command, and the prompt says so.

L11 · RDD granted for `c58418c47..HEAD` (risk): approved and acknowledged, with one warning left for the next version: apply `=[^&]*FUZZ` to the whole address, so that a parameter inside the path also asks. It is declared in the release notes.

L12 · Published: tag, prerelease and `main` at `5ae1c5a87`. The public download is identical and installs. Next: the owner's results in Kali, the parameter inside a path, then the API skills (S6).

L13 · 2026-12-30 · Owner, verbatim: «no voy a probar esto hasta que validemos esto, si hay una nueva version y vuelve a instalar debe haber una barra de progreo y se deben actualizar los archivos porque el instalador no indica nada, solo indica que ya existen», with the screen «Done! Adam is ready. … Your existing registrations were kept as they are: Engram, CodeGraph, Playwright, Burp Suite MCP, Interactsh».
L14 · Finding: the files were updated, but nothing on screen said so. The bar counted components, so an update passed in an instant, and the plugin was replaced without a line of its own. RED first; then driven with the released `.10` and `.11` in a temporary account: `.10` to `.12` shows 4 files updated, 1 new and the plugin; `.11` to `.12`, only the plugin; a repeat, no change; a clean installation moves inside each download. A parameter inside the path now asks too (the limit declared in `.11`). CI of `.11`: only the three inherited failures.
L15 · Independent verifier on S4 and S7: S4 met; S7 unmet by two false «nothing needed a change»: an earlier plugin with no server selected, which stayed old, and a change of the browser's route. Both and eight follow-ups were reproduced RED and fixed: the plugin is now updated also without servers, the route is named, the title tells an update from a change of options, the plugin's line gives its own cause, a failure is not progress, a server turned off by the operator is named, `install.sh` explains an unreadable program and repeats the pending step, and an encoded `;pin%3DFUZZ` asks.
L16 · Recheck: the route closed; the plugin still open when the package folder is unsafe or the settings cannot be read, because that error was dropped. RED for both, then fixed at the root: the plugin's check and update no longer depend on the packages or the registrations. The route is now saved only after the plugin is in place.
L17 · Owner accepted the screen and authorized commits, tag, prerelease and push of `v0.1.6-preview.12`: «Sí, publicar la .12». RDD consent is asked apart.
L18 · RDD granted for `a94b402e3..a1074c657` (risk, resilience, reliability). One inferred CRITICAL, inconclusive for the refuter: the summary did not count the former public files, which only exist in the laboratory. Fixed RED first in `5c97b044a`; approved and acknowledged. Left for later: a review screen test with a real earlier skill (checked by hand from `.10`), and a plugin that cannot be read is described as changed.
