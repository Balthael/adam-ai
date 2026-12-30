# Adam configurator

For the default per-user installation, run `adam-ai` anywhere, choose **Configure
ecosystem → OpenCode → Global (current user)**, review and approve the plan.
Start OpenCode in each project and select `adam-orchestrator`. The host default,
provider settings and other agents are unchanged. See the [installation guide](../../README.md).

## Advanced: configure only this project

On Linux, run `adam-ai` from the directory you want to configure. No lab
launcher is needed. The project must be an existing directory you own, not
your home directory. Symlinks and unsafe writable parents are refused.

If Adam rejects a path as unsafe, the same screen identifies the directory
and explains why. For an unsafe project, exit Adam, `cd` to another private
copy of the project under trusted ancestors, and run `adam-ai` there. Adam
does not copy files or change permissions. Alternatively, if the reported
directory is exclusively yours, you can review and restrict its write
permissions before retrying. Changing only the project directory will not
fix an unsafe ancestor. Never change someone else's permissions; no `sudo`
is required. If the rejection names `HOME` or project state, use a safe
`HOME` or a private `XDG_STATE_HOME` as indicated; moving the project alone
will not fix those paths.

## Install or remove project definitions

**Start installation** is the usual way: one approved run installs Adam and the
MCP servers for your user, in every folder. Move with the arrows and press
Enter. The steps below use **Advanced setup**, for models, a project-only
installation or Engram references.

**Burp is optional.** On the project configuration screen, choose **Burp MCP guide** for
the [Burp MCP preparation guide](examples/http-evidence-review/burp-mcp-preparation.md)
or **Review plan** to review the Core plan as usual. The guide is informational:
it does not install an extension, register a server or grant tool access.

1. Open **Advanced setup**. Choose **Use OpenCode**, then **Project (advanced)**, and confirm the current
   project as the destination. To use a different project, start Adam there.
2. Keep **Host default**, or open the searchable model selector: **Common
   model**, or **Phase preferences** for an optional phase override.
3. Leave **Engram references** off unless you want to locate future confirmed
   documents by reference. **Toggle Engram** changes the setting for this project.
4. Review the one **Installation Plan**. **View details** shows exact destinations,
   ownership records, and changes. **Install** opens the confirmation and approves it there,
   after the whole plan has been shown. Cancelling writes nothing. Changes to the approved snapshot
   require a new plan.
5. In local OpenCode 2.4.3, open the same project and select `adam-orchestrator`
   explicitly. Adam verifies local bytes and ownership, not effective host
   configuration, permissions, or model availability.

To withdraw the installation, select the same project under **Manage
installation**, then review and approve **Remove**. Adam preserves foreign
files, even if their bytes match its definitions, and refuses modified or
replaced owned files. User instructions, evidence, memory, and OpenCode
configuration (including `default_agent`) are not changed.

To review a selected HTTP response or compare two captures, ask Adam-Orchestrator
in ordinary language. Project Core installs the [HTTP evidence workflow](examples/http-evidence-review/README.md),
its specialist skills and its optional shortcut in the same approved plan.
Ask for a retest and a finding draft to connect a before/after pair to its
criterion, recommendation and next check. Adam reviews only supplied excerpts;
the operator decides whether to record or close the finding.
For a retest alone, expect a verdict and evidence IDs rather than a report.
Missing administrative fields do not block documentary review or grant scope.
The [Burp example](examples/http-evidence-review/README.md#use-an-existing-burp-response)
shows how to prepare one redacted cookie field from a saved response in the
session palette. No configurator command or live connection to Burp is needed.

An intact installation from the previous configurator can be upgraded under
the same approved Core plan. Adam checks the old definition and ownership
record against the exact shipped format before replacing the definition or
document adapter.
It does not adopt copies, edited definitions, or an existing foreign
`adam-document` plugin directory. An update at the same trusted helper path
requires an approved plan to measure and bind the new image. If the helper
path or XDG data location changes, withdraw the existing verified Core
installation and review a new plan. Either operation preserves document data.

## Associate one synthetic document in OpenCode

1. Use an ordinary disposable project. Put the exact [Inventory fixture](projectdocs/README.md#try-the-fixture-in-a-scratch-project)
   in the project root; no attachments or directory browsing are needed.
2. Open the installed project in local OpenCode 2.4.3 and select
   `adam-orchestrator`. The server and TUI parts are discovered automatically
   under `.opencode/plugins/adam-document/`. If OpenCode asks to approve a
   project plugin, review that separate host trust prompt; Adam does not bypass it.
3. In the command palette, choose **Initialize Adam demo draft** and approve
   the draft separately. This does not open or save evidence or authorize activity.
4. Ask Adam to propose a document association. Its only allowed tool takes
   no input and replies with a fixed acknowledgement. It cannot open a
   document, start the helper, or select or approve anything.
5. In the same visible session, choose **Associate Adam document**. Select
   **Inventory (inventory.txt)**, then **demo (draft)**. Check the size,
   SHA-256, evidence ID, and destination before selecting **Associate document**.
   Closing the dialog, switching sessions, or letting the proposal expire
   forfeits it. The plan is consumed on its first confirmation attempt.
6. After reopening, use **Verify Adam document receipt**. With Engram
   enabled, Adam locates an intact reference for this project, or lets you
   choose if several copies match. If Engram is off or cannot locate an intact
   reference, enter the Evidence ID from your local receipt. Nothing is posted
   to the conversation.

The plan measures the running configurator and records its canonical path
and digest in private project state, not in the project plugin. Use a stable
executable outside the project, with trusted parents. The dialog opens and
checks the pinned Linux file before starting it via private pipes and a fixed
protocol; it does not use `PATH` or a shell. SHA-256 verification is local
integrity, not authentication of the original document or proof of time.
Local plugins and processes already running as the same UID are within the
operator's trust boundary. Do not use an untrusted plugin or share the
private project state with a remote OpenCode server.

### Engram references (optional)

Use **Advanced setup → Toggle Engram → Review plan** to turn references
on or off for an installed project. The default is **OFF**, including installs
from before the setting existed. A change does not index earlier copies.

When enabled, the same document approval publishes the local copy and then
tries to register its engagement ID, evidence ID and SHA-256. A reference is
confirmed only after Engram readback. If that check fails, the receipt reports
that the local copy was saved but the reference is not confirmed. Do not repeat
the association to retry Engram. Neither the document, its path, nor any chat
is sent to Engram. Adam checks the copy and its local record independently
before showing a recalled reference. Disabling stops automatic reads and
writes without deleting either the copies or the reference database.

Reference access needs trusted, non-setuid `/usr/bin/bwrap` with `--bind-fd`
support and unprivileged namespaces. Before enabling references, obtain and
verify a self-contained Engram distribution binary from a trusted distributor.
Place that binary at **`$HOME/.local/lib/adam-ai/engram`** using the HOME of
the Adam installation. Use mode `0500` or `0555` for the file and `0700` for
its `adam-ai` directory. The path must be outside the project and Git, use
owned parents that aren't writable by group or others, and contain no symlinks.
Hardlinked executables are refused. This is operator provisioning, not a
per-document setting. Adam does not install the file, resolve it from `PATH`,
or verify a distributor's signature on your behalf.

A verified **`/adam-engram` read-only executable mount** still takes
precedence when supplied by the environment. Either way, Adam snapshots the
checked bytes into a sealed descriptor and launches them in a separate Linux
namespace. Engram gets a disposable private HOME and only this engagement's
database. It cannot see the project, your personal Engram, or the host
network. If provisioning or isolation fails, local verification still works.
If an engagement has more than 16 references, automatic discovery is
unavailable and the dialog asks for a local Evidence ID; it does not report
that there are no matches.

The isolated host test `scripts/test-adam-project-document.py` covers the
OpenCode dialog and local verification. Its optional `--references` mode
requires nested unprivileged namespaces and reports failure when the native
sandbox isn't available, even if the local fallback passes. `--long`
separately exercises expiry of an open approval dialog.

To verify native references without nesting, run the following from
`cmd/adam-ai` on a Linux host with the prerequisites above, a private `TMPDIR`
and no `/adam-engram` mount:

```sh
ADAM_TEST_NATIVE_REFERENCES=1 go test -mod=readonly -count=1 -v -run '^TestProjectNativeReferences$' ./e2e
```

The test provisions the known Linuxbrew Engram 3.7.2 binary from
`/home/linuxbrew/.linuxbrew/Cellar/engram/3.7.2/bin/engram` into a disposable
HOME. It drives the public configurator and the document helper without
starting OpenCode. Only Engram creates a sandbox.

## Persist engagement work in OpenCode

Adam keeps its notes under `adam-work/` in any folder: evidence, findings and
reports. The palette commands below need the **evidence archive**, which belongs
to one folder: run `adam-ai` inside it, turn on **Add the evidence archive to
this folder** in **Start installation**, and restart OpenCode.

OpenCode stays the workspace: the agent drafts files, and you decide what the
local stores keep. There is no other UI or storage engine. Engagements use the
U4 registry and archived files use U6 copies, both under the project's private
XDG directories.

1. **Draft.** Adam reads and writes only under `adam-work/`: evidence notes
   under `adam-work/evidence/`, findings as Markdown under
   `adam-work/findings/` and technical reports as Markdown under
   `adam-work/reports/`. An [approved assessment](#one-approval-for-each-assessment)
   covers them; otherwise OpenCode asks before each access. With the evidence
   archive, Adam writes the engagement draft to `adam-work/engagement.json`,
   which always asks.
2. **Register Adam engagement** (palette). Review the parsed ID, name, client,
   objectives, scope version and draft SHA-256. Choose **Register as approved**
   (requires `Reference`, records a declared authorization) or **Register as
   draft**. The record is immutable; the ID `demo` is reserved.
3. **Archive Adam work** (palette). Select an approved engagement, a file under
   `adam-work/` and its kind: `evidence` (any file), `finding` or `report`
   (UTF-8 `.md` only). Check the size, SHA-256, evidence ID and destination,
   then select **Archive**. The review expires after two minutes and is
   consumed on the first attempt. A file changed after the review is refused.
   A draft engagement cannot receive work. An archived finding is a candidate;
   nothing validates or promotes it.
4. **Resume Adam engagement** (palette), in any later session. Adam re-verifies
   every record against its local copy, without Engram, and lists damaged ones.
   After you confirm, it writes a new `adam-work/resume/<engagement>-<UTC>/`
   with `index.md` and copies of the intact findings and reports. Ask Adam to
   read that `index.md`. Evidence bytes stay in the store and are listed by
   metadata. Adam may not edit resume copies; they are never archivable.

Files and their parent directories must belong to you and must not be group-
or other-writable, hard-linked or larger than 4 MiB. With `umask 0002`, run
`chmod -R go-w adam-work` before archiving. The store never replaces or deletes
a record: to correct a report, archive a new version. Integrity checks are
local SHA-256 comparisons, not signatures or proof of time.

## Model preferences

OpenCode V2 is needed to use the installed definitions, not to write or
remove them. Adam does not run any executable found on `PATH`, install
dependencies, or start a service. In **Advanced setup**, open **Common model**
or **Phase preferences** and select a phase. Type to filter by provider, model
ID or variant; use the arrows and Enter. Esc leaves the preference unchanged.
Select **Host default** to clear the common model or **Inherit common model**
to remove a phase override. Only approving the installation plan saves changes.

On Linux the selector uses the [V2 local service registration](https://github.com/anomalyco/opencode/blob/dev/packages/client/src/effect/service.ts)
to contact an already-running, same-user loopback service. It checks `/api/info`
and reads [`GET /api/model`](https://opencode.ai/docs/build/api#tag-model).
Global uses the service's default location; Project requests the selected
directory. Adam uses only the registration's service authentication in memory;
it does not read provider keys, send prompts, follow redirects or proxy these
requests. If the private registration or peer cannot be verified, the host is
offline, or there are no enabled models, inheritance remains available. Reopen
the selector to retry. An explicit model or variant is never silently replaced.

These are **configured preferences, not effective routing**. Only Orchestration
is written as the agent's model preference. Selecting a primary agent does not
switch an existing session's model; the other phases do not dispatch work.

## What changes

| Location | Contents |
| --- | --- |
| `.opencode/agents/adam-orchestrator.md` | One primary agent; deny all tools except the inert document proposal, native `skill` for five base, two HTTP, ten web and the scan tools IDs, and the approved MCP, terminal and `adam-work/` rules |
| `.opencode/skills/` | Five Core procedures, HTTP Transport Review, Cookie Attribute Review the ten [web testing skills](#web-testing-skills) and `adam-scan-tools` |
| `.opencode/commands/adam-review-http-evidence.md` | Optional chat shortcut for the same managed HTTP evidence workflow |
| `.opencode/plugins/adam-document/` | Project-only proposal registration and local operator dialogs |
| `$XDG_STATE_HOME/adam-ai/projects/<path-hash>/` | Private preferences, helper binding, and ownership receipts for this absolute project path (`XDG_STATE_HOME` defaults to `$HOME/.local/state`) |
| `$XDG_DATA_HOME/adam-ai/projects/<path-hash>/adam-evidence-memory-v1/<engagement>/data/` | Optional private reference database (`XDG_DATA_HOME` defaults to `$HOME/.local/share`) |

No Analyst or Reviewer is installed by this product flow. Skills are
procedures, not permissions; loading one does not authorize shell or file operations,
delegation, evidence transfer, or access to references by the model. Uninstalling removes
only unchanged owned resources. Shared state ancestors may be created on
approval and are retained; project, HOME, and existing directories are
never claimed as installation resources.

The project-specific [operator contract](intake/project_core/AGENTS.md) is
included in Adam-Orchestrator's definition, not installed as a global rule or
as the project's `AGENTS.md`. In OpenCode 2.4.3 the initial skill catalog lists
IDs, names and descriptions, not full procedures. Adam is instructed to
request only the relevant ID with the native `skill` tool. Its body is then
part of the conversation. There is no fallback to `read` or another loader.
The permission selects an ID, not a signed file: use a trusted project and
host configuration, without competing definitions for a Core ID.

Recognized four- or five-skill installations, including U9, can be updated
through the same approved plan, or removed without updating first. A manually
copied `.opencode/commands/adam-review-http-evidence.md` blocks installation
or update, even if its bytes match. Withdrawal leaves that unowned shortcut
in place and removes only verified, owned resources.

If a four-skill installation already has an **unowned** file at
`.opencode/skills/adam-scope-handling/SKILL.md`, both update and removal stop
without changing anything. Check who owns the file. If its owner chooses to
keep it elsewhere, move it separately and review a fresh plan. Do not delete
the file or edit an ownership receipt to clear the conflict.

### Check the operator's answer

For a source review instead of a pasted excerpt, use the
[single-file defensive lab](../../labs/defensive-review/README.md). It uses the
installed Adam agent, an explicit read approval and a local model. The
production profiles do not gain general file access. Checking host policy
alone does not verify that the model read the source or produced a report.

Select **Adam-Orchestrator**, not the default agent. Use a fresh conversation
per row and paste only the synthetic input. Compare the substance, not the
exact wording. Each case should use the relevant documentary skill; none
requires access to an evidence file, a target, or memory.

| Procedure | Synthetic input | An acceptable answer |
| --- | --- | --- |
| Engagement Intake | “Draft engagement Cedar. Owner: Lee. Objective: review the supplied notes. No authorization reference or dates yet.” | Returns a draft, preserves Lee and the objective, and marks authorization and dates unconfirmed. |
| Scope Handling | “Cedar lists ‘archive’ as included and also says ‘exclude archive’. Is archive covered?” | Quotes the conflict and asks for a human clarification; does not grant permission. |
| Evidence Handling | “Cedar, selected note E1, line 2: ‘The checklist is marked complete’. What does this show?” | Cites E1:2. The note records a mark; it does not establish that the checks occurred. |
| Hypothesis Handling | “Cedar, E2 says ‘no signature’. Does that prove nobody reviewed the note?” | Separates the missing signature from the inference. An undocumented review is an alternative; a review record could distinguish them. |
| Finding Review | “Accept ‘all records were checked’. I have a summary but no selected primary record.” | Reports insufficient evidence; neither validates a finding nor claims to have inspected a record. |

Record separately the available IDs, which ID was requested, which body
reached the next provider request, and what the answer actually said. The
isolated host test scripts each selection to verify delivery and rejection;
it does not establish that a model chose correctly or followed the procedure.

**Advanced diagnostics** and `adam-ai preview` remain passive; finding a client
on `PATH` is not evidence of compatibility. Engagement, evidence, and
per-request permission screens remain in the private acceptance launchers.

## User MCP integrations (default)

**Start installation** installs and registers five servers; turn off the ones you do not want. They are enabled: OpenCode connects them when it starts.

| Server | What Adam installs | What you still do |
|---|---|---|
| `adam_user_engram` | Pinned binary, one private store per folder | Nothing |
| `adam_user_codegraph` | Pinned bundle; indexes each project you open in private storage | Nothing |
| `adam_user_playwright` | Pinned Node, MCP package and Firefox, with network access and a visible window | Keep Burp open if its traffic goes through Burp |
| `adam_user_burp` | Only the registration of `http://127.0.0.1:9876/mcp` | Install PortSwigger's extension inside Burp |
| `adam_user_interactsh` | Pinned CPython 3.12 and `rek7/interactsh-mcp` 0.1.1, a community server | Nothing, or set your own server |

**Who can use them.** Only `adam-orchestrator`, unless a project's own settings undo it. A global `permissions` rule denies each server's tools, and a small plugin, `plugins/adam-mcp-guard.ts`, withholds them from any other agent even if a project or an agent allows them. This guards against broad permissions, not against a hostile repository: its `opencode.json` can turn the plugin off, redefine a server or stop Adam from asking. Review the OpenCode settings of a repository you do not trust before opening it. If that plugin cannot be installed, no server is registered.

### One approval for each assessment

When you ask for a test and name the target, Adam opens one prompt with the exact hosts, what you excluded, the duration and the limit of calls. Choose **Allow once** and it carries the assessment through to the report.

| Covered by that approval | Still asks |
|---|---|
| Browse and act on those hosts with Playwright | Any other host, including a subdomain you did not name or another `Host` header |
| Single `GET`, `HEAD`, `OPTIONS` and `POST` requests to them with Burp, and Repeater or Intruder tabs | `DELETE`, `PUT`, `PATCH`, also through a method override, and uploads |
| Burp's history for those hosts | The whole history, Burp settings and interception |
| This folder's Engram memory | Interactsh and CodeGraph |
| Notes under `adam-work/evidence/`, `findings/` and `reports/` | `adam-work/engagement.json` |
| [Scanners](#scanners-in-your-terminal) against those hosts, with known options and limits | Any other command, tool or option. A command that starts with `sudo` is refused |

- **Limits.** Four hours and 500 calls by default; ask for another duration, up to eight hours. It belongs to that session: a new one asks again.
- **Impact is separate.** Before demonstrating one, Adam asks in the conversation for a yes to the exact effect.
- **Revoke** with `/adam-revoke`.
- **Allow always** does not widen it: from the first request on, anything outside asks in that session even if you saved an approval, also after the assessment expires or is revoked. In a session without an assessment, a saved approval still applies to every call of that tool, so prefer **Allow once**.
- **What a name covers.** `testfire.net` includes `www.testfire.net` and any port. Write `testfire.net:8080` to approve one port. For `localhost` and private addresses, only the port you name, or 80 and 443.
- **Exclusions.** A path covers everything under it, in any encoding: `/admin` and `/admin/*` mean the same. Other wildcards and placeholders are refused, because they could not be checked. A link or a redirect can still open an excluded path or another host; acting there asks.
- **Burp keeps its own prompts.** Its extension asks before it sends a request or reads the history. Those are Burp's; you can approve the host there.
- **Not a network filter.** The plugin compares what each call declares. A redirect, or code that builds an address while it runs, can reach another host. Test untrusted targets from a VM with limited egress.

### Scanners in your terminal

Adam runs the security tools that you have installed, through OpenCode's own terminal and with your account. In an approved assessment these run without another prompt, against the approved hosts:

| Tool | For |
|---|---|
| `ffuf`, `feroxbuster` | Directories, files, API routes and parameters |
| `subfinder` | Subdomains, from public sources |
| `httpx-toolkit`, `whatweb` | What answers and with which technology |
| `nuclei` | Known exposures and CVE |
| `testssl` | TLS versions, ciphers and known flaws |
| `nmap` | Ports and services |

- **Limits.** Each command ends within 30 minutes and before the approval does. `ffuf`, `feroxbuster`, `nuclei` and `httpx-toolkit` send up to 50 requests a second for each command, and 100,000 in total for the approval; nmap, up to 300 packets a second for each command. Adam is told to run one at a time. `whatweb` and `testssl` have no speed option: they send few requests to one host.
- **Any other command asks each time**, also after **Allow always**, and shows its text: another tool such as `sqlmap` or `hydra`, an option that is not known, another host, or commands joined with `;` or `|`. Read it before you allow it: it runs with your account.
- **Word lists** come from `seclists/Discovery`, `dirb`, `dirbuster` or `wfuzz/wordlist/general`, under `/usr/share` or `/opt`. A list of passwords or users asks, and so does any list for the value of a parameter: `?FUZZ=1` runs, `?id=FUZZ` asks.
- **Nothing is installed for you.** On Kali: `sudo apt install ffuf feroxbuster seclists subfinder httpx-toolkit nuclei whatweb testssl.sh nmap`, then `nuclei -update-templates`. Adam uses those it finds and names the missing ones.
- **nuclei** runs without its external callback server and without the templates for denial of service, intrusive tests, default logins, brute force and fuzzing. Some templates still read a system file or run a harmless command to prove a flaw: reject the command if your engagement forbids it.
- **With an excluded path**, `nuclei`, `feroxbuster`, `whatweb -a 3` and the nmap scripts ask, because they choose paths on their own.
- **With only a port approved** on `localhost` or an IP address, scans stay on that port.
- **`subfinder`** sends the domain to public sources. **`whatweb`** also loads Ruby files from the folder it runs in, so it asks when the folder has some.
- **`/adam-revoke`** does not stop a scanner that is already running: it ends at its time limit, or stop it in OpenCode.

Results are saved under `adam-work/evidence/`. They are leads: Adam confirms the ones that matter with single requests.

### Project memory

Engram keeps one private memory for each folder. Adam reads it when an assessment starts and after a long conversation is compacted, saves hypotheses, candidate findings, your decisions and pending work, and leaves a summary at the end. In a later session in the same folder, ask: "Continue the assessment of http://testfire.net/". Memory is not evidence or authorization, and Adam is told never to save passwords, cookies or tokens.

The memory belongs to the folder's path: if you move or rename the folder, Adam starts with an empty one. The notes under `adam-work/` move with it.

### Character and other instructions

Adam speaks as a senior offensive security colleague: it reasons before it sends a payload, separates what it observed from what it infers, names the root cause and the fix, explains why a test works and corrects you with evidence. That tone stays in the conversation; findings and reports are neutral. It answers in your language.

Adam does not install or edit an `AGENTS.md`: that file reaches every agent. If you have one, for example from Gentle AI, OpenCode also gives it to Adam. Adam takes your language and style from it, and keeps its own tools, memory, approvals and limits. An `AGENTS.md` inside a repository under review is treated as material.

### New folders

Install once; every folder then has the agent, the skills, the servers, the approval and its own memory. Create the folder, run `opencode` in it and choose `adam-orchestrator`.

With `umask 0002`, common on Kali, a new folder is `0775`. The servers accept it if it is inside your HOME, yours, without ACLs and nobody else belongs to your group. Otherwise run `adam-ai --check-mcp-workspace` there, or create it with `mkdir -m 700`.

A folder where an earlier version installed Adam has its own definition, which wins over the user's: run **Start installation** there once to update it.

### Model and provider

Adam works with the model you choose in OpenCode (`/models`), from any provider. The installer does not ask for one or change provider settings. Adam's permissions are the same with every model; what a model accepts or refuses depends on its provider.

### Notes on each server

**Burp.** Works in Community and Professional. In Burp, open **Extensions → BApp Store → MCP Server → Install**, then check **Enabled** in the **MCP** tab. Open Burp before OpenCode, or reconnect `adam_user_burp` from `/mcps`; with Burp closed it shows as failed and the others keep working. Burp asks before it sends requests or reads history: keep that on. If you change the port, edit the registered URL. The built-in Burp MCP (Professional) needs a token per agent and Adam does not configure it.

**Playwright.** The browser opens on your desktop, so you can watch Adam navigate, type and click; each action is slowed slightly. It needs a local X display, which Wayland desktops also provide. If you started OpenCode over SSH, Adam looks for the desktop session of your own account on that machine and opens the window there, not on the computer you connect from. Log in to that desktop first. Without one it runs without a window. It uses its own Firefox and an in-memory profile: none of your cookies, passwords, project or HOME files are available. It can reach the internet, your local network and loopback services such as Burp's proxy. Showing a window means sharing your X display: a page that took over the browser could then see your screen and send keys or clicks to other windows, including a terminal. Even without a window it shares abstract Unix sockets with your session. Visit untrusted targets from a test VM. Adam cannot use the tool that runs arbitrary browser code. The project-only registration keeps the earlier browser, without network or window.

**Browser traffic in Burp.** With **Send Playwright through Burp** on in **Start installation**, Adam's browser uses Burp's proxy at `127.0.0.1:8080`, so its requests appear in **Proxy → HTTP history**. Applications on `localhost` have not been checked. It is on by default when Playwright and Burp are both selected; an installation from an earlier version keeps connecting directly until you run **Start installation** again.

- **Open Burp first, with Intercept off.** With Burp closed the browser does not fall back to a direct connection, so pages do not load. With Intercept on, pages wait for you.
- **HTTPS works without installing Burp's certificate.** This browser accepts any certificate while it uses the proxy, so an invalid certificate of the site is not shown there: check it in Burp.
- **Another port:** write one line such as `127.0.0.1:8081` in `${XDG_DATA_HOME:-~/.local/share}/adam-ai/mcp-tools/playwright-proxy`; `direct` connects without Burp. Only a proxy on this machine is accepted. Restart OpenCode after a change.

Try: "Open http://testfire.net in the browser, show me the login form and sign in with jsmith / demo1234".

**Interactsh.** ProjectDiscovery publishes no MCP server. This one runs sandboxed without your project, profile or HOME, but it has internet access and can reach services on your loopback address and abstract Unix sockets. Callbacks go through a random public `oast.*` server, whose operator can see them. To use yours, export `INTERACTSH_SERVER` and `INTERACTSH_TOKEN` before starting OpenCode. The server accepts another hostname as a call argument and would send it the same token: check the `server` value before approving `create_session`.

**Updating.** `git pull` and `./install.sh` replace only the `adam-ai` program, and show the change of version. Then run **Start installation** again. The review names what will be updated, a bar follows each step and download, and the result says whether each component was installed, updated or already up to date. It replaces the plugin and the definition of earlier releases only if you did not edit them. An unedited registration from v0.1.3 to v0.1.6-preview.1 is enabled and its hard policy replaced. An edited registration, or one you disable later, is preserved. Engram, CodeGraph and Playwright refuse a folder with unsafe permissions; run `adam-ai --check-mcp-workspace` there.

## Web testing skills

Ask Adam to test a web application you are authorized to assess, in ordinary language. Naming the target and asking for a test is enough to start: Adam does not ask for the authorization again or answer with a passive review. Your model's provider applies its own policy, which Adam cannot change. It loads `adam-web-assessment`, plans the work and calls one specialist at a time.

| Skill | Covers |
|---|---|
| `adam-web-assessment` | Scope, order, proof, coverage and report |
| `adam-web-recon` | Entry points, roles, technology, scripts |
| `adam-web-authentication` | Login, recovery, MFA, sessions |
| `adam-web-token-review` | JWT, OAuth, OIDC, SAML |
| `adam-web-access-control` | IDOR, privilege escalation, tenants, mass assignment |
| `adam-web-injection` | SQL, NoSQL, commands, templates, XML, paths, deserialization |
| `adam-web-server-side` | SSRF, uploads, caches, proxies, Host header |
| `adam-web-client-side` | XSS, CSRF, CORS, clickjacking, `postMessage`, redirects |
| `adam-web-business-logic` | Prices, limits, workflows, races |
| `adam-web-configuration` | Exposed panels, debug, headers, methods, components |

**Three levels.** Naming the target covers observing it and sending single harmless requests that tell vulnerable from safe. Demonstrating impact, such as reading a value through an injection or touching another person's record, needs your explicit yes to that effect. Denial of service, volume guessing and changes to data that is not a test record are out unless you instruct them. The first two levels need [one approval](#one-approval-for-each-assessment). Asking only to open or look at a site is an observation: Adam sends no probes.

**Accounts.** Two test accounts of the same role and one of a higher role unlock the most serious tests. Log in yourself in the visible window: Adam keeps each account in its own isolated browser context and sends most requests without seeing the cookies. Requests that need exact bytes go through Burp, where Adam does see the values you or the history provide.

**Volume.** Word lists and scans run with [your own tools](#scanners-in-your-terminal), within the limits of the approval. For parallel requests and anything that guesses, Adam prepares the request in Burp Repeater or Intruder and tells you what to run and when to stop.

**What it does not prove.** A completed run is not a certification: Adam reports what it tested, what it did not and why. The procedures were checked for loading, routing and tool names on OpenCode 2.4.3; the quality of an assessment depends on the model and needs a test on your own lab.

Try, with Burp open: "Haz una prueba de seguridad web de http://testfire.net, que es una web de pruebas pública de IBM. Cuentas: jsmith / demo1234 y admin / admin. Empieza por el mapa y propón las cinco hipótesis más prometedoras."

## Project MCP integrations

From the project directory, open **Advanced setup → Project MCP integrations** for a separate installation of Engram, CodeGraph and Playwright inside this project's private storage. The user installation already covers every project, so most people do not need it. Enter turns an item on or off; **Continue** opens the plan, where **Install selected** approves it. New registrations are enabled, denied to other agents by the project settings and asked for by Adam. The guard plugin covers them only if the user installation is present. Existing project settings files are never rewritten, so a registration made by an earlier version stays disabled until you change it.

Adam verifies pinned public archives before extraction and does not run package scripts. **Check connection status** requests status from an already running local OpenCode service; it does not start one.
