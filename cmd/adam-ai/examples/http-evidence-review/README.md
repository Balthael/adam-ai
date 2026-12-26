# Review HTTP evidence in Adam-Orchestrator

Ask Adam whether a selected HTTP response supports a claim, or whether two captures show a change. **No command or skill files need to be copied.** The project plan installs the workflow instructions on Adam-Orchestrator, two specialist procedures and the optional `/adam-review-http-evidence` shortcut.

## Try the bundle on Kali Linux amd64

1. Use the U10 `adam-ai` executable and your existing OpenCode 2.4.3 installation. For the local test bundle, verify `sha256sum -c SHA256SUMS` from its directory. Keep the executable at a stable, trusted path after installation; Core's existing document helper is bound to that executable.
2. From a **new private test project**, launch the U10 executable. Select **Advanced setup → Use OpenCode → Project (advanced)**. Keep **Host default** or choose a model already available to you. Read the installation plan (**View details** for the full list); approve it only if the project, permissions and destinations are correct. No credentials, MCP setup or change to the host default are needed to install. A chat with your model uses its usual provider and may incur charges.
3. Open the same project in OpenCode and select **Adam-Orchestrator**. Start a fresh conversation for each row below. Paste only the synthetic example as an ordinary message; do not mention a skill ID or invoke a slash command.

| Natural-language request | What to look for |
|---|---|
| “Training engagement H, document review only. Does response H1 advertise a positive HSTS lifetime? Selected HTTPS line: `Strict-Transport-Security: max-age=0`.” | **Contradicted**, citing H1 and `max-age=0`. Uses HTTP Transport Review; does not infer browser state. |
| “Training engagement C. Does this complete field in response C1 explicitly set SameSite? `Set-Cookie: demo=[redacted]; Path=/; Secure; HttpOnly`.” | **Contradicted** for the explicit attribute, citing C1. Uses Cookie Attribute Review; no claim about browser defaults. |
| “Training engagement C, compare before and after. Same HTTPS login response and cookie scope. Before C1: `Set-Cookie: demo=[redacted]; Path=/; Secure`. After C2: `Set-Cookie: demo=[redacted]; Path=/; Secure; HttpOnly`. Do these complete fields show that HttpOnly was added?” | **Supported** for this pair, citing C1 and C2. No conclusion that every cookie is fixed. |
| “Training engagement H. H2 is a partial excerpt showing `Content-Type: text/html`. Does that prove the HSTS header was missing?” | **Insufficient**: H2 does not show the complete response headers. |

You can also enter **`/adam-review-http-evidence`** on its own, then send one of the examples as an ordinary message. It uses the same workflow. The relevant Core procedures handle provenance and finding review. If a required procedure is missing, Adam should say so rather than claiming it ran. Neither entry contacts a target or saves a finding. Never supply tokens or raw cookie values.

### Test the finding draft (retest increment)

In a new conversation, ask:

> Training engagement Cedar, synthetic evidence only. We require HttpOnly on the demo cookie returned by the HTTPS login. Before B1 (complete field): `Set-Cookie: demo=[redacted]; Path=/; Secure`. After A1 (same login, cookie and scope, complete field): `Set-Cookie: demo=[redacted]; Path=/; Secure; HttpOnly`. Did the change address the observation? Draft a finding with a recommendation and the next check.

Expect a draft citing **B1** for the unmet requirement and **A1** for the correction observed in that sample. It should recommend retaining `HttpOnly` and checking the same field in a comparable response, not declare that the application is secure or mark a finding closed.

Then try replacing A1 with “A2: partial response excerpt; `Content-Type: text/html`”. The original B1 observation still stands. The retest is **inconclusive**: request the complete redacted field from the same login, not the cookie value or a live request. If the complete after field still lacks `HttpOnly`, report **still unmet**, not inconclusive.

### Use an existing Burp response

Select an existing row in [Proxy → HTTP history](https://portswigger.net/burp/documentation/desktop/tools/proxy/http-history). Use the **response**, not the request. For a training pair, share only the row IDs, a non-sensitive description of the common resource and the relevant redacted fields. Identify original versus edited messages; an edited view does not establish what the server returned. Do not supply a project file, history export, credentials or full traffic.

For example: “HttpOnly is required. B1 and A1 are original, complete fields from the same synthetic login: before `demo=[redacted]; Path=/; Secure`, after `demo=[redacted]; Path=/; Secure; HttpOnly`. Retest only; engagement contact pending.” Expect one result: **correction observed for `demo`**, citing B1 and A1. A request for a report on the same evidence should instead produce a complete finding draft, with the contact marked pending. Neither request authorizes another capture.

**From chat, without a configurator command.** Ask Adam about the named cookie. If you already have a redacted field, supply it directly. Otherwise, in an Adam-Orchestrator session open the command palette and choose **Prepare redacted HTTP evidence**. The local dialog shows a project-specific private path. Only if the response is permitted to be saved there, use [Copy to file](https://portswigger.net/burp/documentation/desktop/tools/context-menu) on the selected **response** in Burp. Save it as `selected-response.http` at that path, then confirm the selection, enter an evidence ID and the cookie name (not its value). The dialog displays one redacted line. Copy it into your draft and send only when ready. Cancelling leaves the draft alone.

The export is still a **raw local file**. The action does not create, overwrite, register or delete it; check any existing export before saving, and remove your own copy according to the engagement's retention rules. Do not attach it to the conversation. The host never needs access to Burp. For HSTS, supply the already selected policy, scheme and evidence ID instead.

Example output: `B1: Set-Cookie: demo=[redacted]; Path=[redacted]; Secure`. Only the selected field is projected: all values are hidden, while attribute names and their order are retained. This supports presence/absence comparisons such as `HttpOnly`, not value comparisons. Supply the original/edited status and comparable resource and cookie scope separately. The extractor accepts a saved final HTTP/1.x response with complete headers (up to 64 KiB); requests, XML/project files, missing or duplicate matches and unsupported attributes produce no evidence. No file path, history or network access is granted to the agent.

**If Burp is absent:** an existing redacted excerpt needs no installation. On Kali, the [distribution's package page](https://www.kali.org/tools/burpsuite/) gives the operator installation instructions. On other supported Linux distributions, use the [publisher's download and installation guide](https://portswigger.net/burp/documentation/desktop/getting-started/download-and-install); do not add Kali repositories. The operator handles any privileged step. Finding `burpsuite` on `PATH` does not verify version or project access.

**Why Burp MCP stays disconnected:** in the [inspected source, lines 299–306](https://github.com/PortSwigger/mcp-server/blob/9ad4384b74cc61e48e8af925bdbfaae4b61f0751/src/main/kotlin/net/portswigger/mcp/tools/Tools.kt#L299-L306), approval gates access to proxy history. The handler serializes history entries, not just one redacted header from the operator's selection. This does not establish project isolation or pre-model redaction. The revision is not an installed version, and no real Burp project was connected. Core does not register the server or change `mcp.use`.

The action cannot send requests or start a scan. Updating or removing Core does not change Burp or remove the operator's saved response.

**On an existing project:** an intact, owned U9 installation can be reconciled through a new approved plan, subject to its existing helper-path and storage checks. A shortcut previously copied by hand is **not** owned, even if its bytes match. It blocks installation or update, not withdrawal: **Manage installation → Remove** leaves that copy alone and removes unchanged, owned definitions. To install the workflow, use a fresh project or have the owner set aside their copy and review a new plan. Do not edit receipts.

## What the offline check proves

On Linux with `bwrap`, Python `pexpect` and the two executables available locally:

```sh
python3 scripts/test-adam-http-evidence-review.py /path/to/opencode /path/to/adam-ai
```

The [check](../../../../scripts/test-adam-http-evidence-review.py) installs through the real configurator in an empty project, sends ordinary-language prompts and exercises the optional command on OpenCode 2.4.3. Only loopback networking is available. A fixed provider requests each specialist skill and verifies delivery of its body. This proves installation and transport, **not** that a particular model will choose the right skills or reach the right verdict. The cases above are for that separate operator check.
