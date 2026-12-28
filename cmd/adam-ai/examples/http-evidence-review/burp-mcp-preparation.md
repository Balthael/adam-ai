# Connect Burp Suite to Adam

**Adam registers Burp; you install its extension.** The global plan adds `adam_user_burp` for PortSwigger's extension at `http://127.0.0.1:9876/mcp`. Core does not depend on it.

1. In Burp (Community or Professional), open **Extensions → BApp Store → MCP Server → Install**. Installing runs the extension, and its server starts enabled.
2. In Burp's **MCP** tab, check that **Enabled** is on. Keep the default host and port, or edit the URL of the registration.
3. Start OpenCode. If it was already open, reconnect `adam_user_burp` from `/mcps`.

| Check | What it does and does not tell you |
| --- | --- |
| **Check connection status** in the MCP panel | The state an already running OpenCode reports. It does not connect servers. |
| Extension JAR detected | A file on disk, not a running server. |
| Connected | OpenCode reached the server. It is not permission to use a tool or proof of scope. |

Two approvals protect a call: OpenCode asks once for each [assessment](../../README.md#one-approval-for-each-assessment), or before each call outside one, and Burp asks before it sends a request or reads history. Keep both on. Approving history access is not project isolation or redaction: selected entries, including cookies and tokens, reach the model provider. Leave **Enable tools that can edit your config** off unless you need it.

The [built-in Burp MCP](https://portswigger.net/burp/documentation/desktop/tools/burp-mcp) of Professional is a different server with a token per agent. Adam does not configure it. This connection has been tested against a simulated server, not yet against a real Burp.

## Continue the HTTP review without MCP

Ask Adam-Orchestrator directly; the operator need not select a skill:

- **Cookie retest:** “B1 and A1 are complete fields for the same cookie and scope. Only A1 has HttpOnly. Did the correction take effect?” Supply both redacted fields. The cookie specialist can compare flag presence without a token or a new request.
- **Transport review:** “Does H1 advertise a positive HSTS lifetime?” Supply the scheme, evidence ID and selected `Strict-Transport-Security` field. The transport specialist can assess that response, not the entire site.

For either task, request a full report only if one is needed. The [existing workflow](README.md) explains how to cite evidence and how to distinguish a retest result from closing a finding.
