# Prepare for the Burp MCP lab check

**Status in Adam: pending, not a Core dependency.** In **Configure ecosystem**, choose the project and press **I** to consult the guide. **Esc** returns to your existing choices. There is no install, enable or permission toggle here.

| Check | What the operator can establish without connecting Adam |
| --- | --- |
| Installation | Record Burp Suite's edition and version. PortSwigger documents both [built-in Burp MCP](https://portswigger.net/burp/documentation/desktop/tools/burp-mcp) for Professional and a separate BApp extension. A missing extension JAR says nothing about the built-in server. Neither an installation nor an alias proves a connection. |
| Configuration | The MCP panel lists native registration names in the inspected user or project settings. It does not expose URLs, tokens or commands, register Burp, or change someone else's settings. **V** requests states from an already running OpenCode service; it does not connect servers. |
| Activation | An extension JAR on disk is not a running server. **Do not load it just to prepare:** loading runs extension code, and its server setting defaults to enabled. If it was already loaded, record the displayed **Enabled** state without changing it. |
| Effective access | An enabled server does not by itself grant Adam-Orchestrator access. This option requests no permissions and changes no Scope decision. A Burp approval for history access is not a guarantee of project isolation, redaction or read-only agent access. |

For the manual lab evaluation, compare the candidate extension with the publisher's [requirements and instructions](https://github.com/PortSwigger/mcp-server/blob/9ad4384b74cc61e48e8af925bdbfaae4b61f0751/README.md#prerequisites). If building from source is being considered, the published prerequisites include `java` and `jar` on `PATH`; the operator can check these with `java --version` and `jar --version`. These checks do not require loading the JAR. Keep an unknown release, server state or permission **unverified**, not “ready”.

Why preparation stops here: the [configuration default](https://github.com/PortSwigger/mcp-server/blob/9ad4384b74cc61e48e8af925bdbfaae4b61f0751/src/main/kotlin/net/portswigger/mcp/config/McpConfig.kt#L14) and [startup check](https://github.com/PortSwigger/mcp-server/blob/9ad4384b74cc61e48e8af925bdbfaae4b61f0751/src/main/kotlin/net/portswigger/mcp/ExtensionBase.kt#L53) mean that loading is not reliably inert. The [history handler](https://github.com/PortSwigger/mcp-server/blob/9ad4384b74cc61e48e8af925bdbfaae4b61f0751/src/main/kotlin/net/portswigger/mcp/tools/Tools.kt#L299-L306) serializes history entries after approval. These are source observations, not evidence of a connection in Kali.

## Continue the HTTP review without MCP

Ask Adam-Orchestrator directly; the operator need not select a skill:

- **Cookie retest:** “B1 and A1 are complete fields for the same cookie and scope. Only A1 has HttpOnly. Did the correction take effect?” Supply both redacted fields. The cookie specialist can compare flag presence without a token or a new request.
- **Transport review:** “Does H1 advertise a positive HSTS lifetime?” Supply the scheme, evidence ID and selected `Strict-Transport-Security` field. The transport specialist can assess that response, not the entire site.

For either task, request a full report only if one is needed. The [existing workflow](README.md) explains how to cite evidence and how to distinguish a retest result from closing a finding.
