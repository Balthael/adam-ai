// Appended to adam-mcp-guard.ts by TestOneApprovalCoversOnlyTheAssessment.
import { linkSync, mkdirSync, mkdtempSync, symlinkSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
let failed = 0
const is = (got: unknown, want: unknown, label: string) => {
  if (got !== want) { failed++; console.log("FAIL", label, "got:", got, "want:", want) }
}
const refused = (input: unknown) => { try { return show(proposal(input).targets[0]) } catch { return "refused" } }

// What the operator is asked to approve.
for (const [want, input] of [
  ["testfire.net", { targets: ["http://testfire.net/"] }],
  ["testfire.net", { targets: ["www.testfire.net"] }],
  ["10.0.0.5:8443", { targets: ["https://10.0.0.5:8443/app"] }],
  ["localhost:80", { targets: ["http://localhost"] }],
  ["a.example", { targets: ["a.example"], exclude: ["https://a.example/pay", "/admin", "b.example"], hours: 8 }],
  ["refused", {}], ["refused", { targets: [] }], ["refused", { targets: "a.example" }], ["refused", { targets: [7] }],
  ["refused", { targets: ["*.a.example"] }], ["refused", { targets: ["https://a.example@evil.example/"] }],
  ["refused", { targets: ["file:///etc/passwd"] }], ["refused", { targets: ["a.example b.example"] }],
  ["refused", { targets: ["a.example\nApproved"] }], ["refused", { targets: Array(6).fill("a.example") }],
  ["refused", { targets: ["a.example"], hours: 9 }], ["refused", { targets: ["a.example"], hours: 0 }],
  ["refused", { targets: ["a.example"], hours: "4" }], ["refused", { targets: ["a.example"], exclude: ["::"] }], ["refused", { targets: ["a.example"], exclude: ["/"] }],
  // An exclusion that cannot be checked exactly must not look approved.
  ...["/*", "/admin*", "/api/*/delete", "/users/:id", "/users/{id}", "https://a.example/users/<id>", "/admin/...", "*.a.example", "https://*.a.example/x",
    "/x/../admin", "https://a.example/x/../admin", "/admin/.", "/admin/..", "/x/%2e%2e/admin", "/admin/%2a", "/users/%7Bid%7D", "/admin/…"]
    .map(x => ["refused", { targets: ["a.example"], exclude: [x] }] as const),
] as const) is(refused(input), want, JSON.stringify(input))

const s = proposal({ targets: ["https://app.example/"], exclude: ["https://app.example/pagos/", "admin.app.example", "https://app.example/administración", "/priv/users"] })
const text = describe(s)
for (const part of ["app.example", "/pagos", "admin.app.example", "4 h", "500 calls", "/adam-revoke", "another host"])
  is(text.includes(part), true, "the prompt shows " + part)

for (const [x, stored] of [["/admin/*", "/admin"], ["/admin/**/", "/admin"], ["https://app.example/admin/*", "/admin"], ["/admin?all=1", "/admin"], ["https://b.example/*", "b.example"], ["[::1]", "[::1]"], ["/admin//users/", "/admin/users"], ["https://app.example//admin", "/admin"], ["/.well-known", "/.well-known"], ["admin/*", "admin"]])
  is(proposal({ targets: ["app.example"], exclude: [x] }).exclude.join(), stored, "the exclusion " + x)
const wild = proposal({ targets: ["app.example"], exclude: ["/admin/*"] })
is(covers("adam_user_playwright_browser_navigate", { url: "https://app.example/admin/users" }, wild), false, "below /admin/*")
is(covers("adam_user_playwright_browser_navigate", { url: "https://app.example/admin" }, wild), false, "/admin itself")
is(covers("adam_user_playwright_browser_navigate", { url: "https://app.example/shop" }, wild), true, "outside /admin/*")
for (const x of ["/admin//users/", "https://app.example/admin/users/*", "admin/users"])
  is(covers("adam_user_playwright_browser_navigate", { url: "https://app.example/admin/users/2" }, proposal({ targets: ["app.example"], exclude: [x] })), false, "covered by " + x)

const on = "https://app.example/inicio"
const P = "adam_user_playwright_", B = "adam_user_burp_", I = "adam_user_interactsh_", E = "adam_user_engram_"
const http = (h: string, extra = {}) => ({ targetHostname: h, targetPort: 443, usesHttps: true, content: "GET / HTTP/1.1", ...extra })
const past = (regex: string) => ({ regex, count: 5, offset: 0 })
for (const [want, tool, input, page] of [
  [true, P + "browser_navigate", { url: "https://app.example/login" }],
  [true, P + "browser_navigate", { url: "http://www.app.example/" }],
  [false, P + "browser_navigate", { url: "https://app.example/pagos/1" }],
  [false, P + "browser_navigate", { url: "https://admin.app.example/" }],
  [false, P + "browser_navigate", { url: "https://api.app.example/" }],
  [false, P + "browser_navigate", { url: "https://app.example.evil.example/" }],
  [false, P + "browser_navigate", { url: "https://app.example@evil.example/" }],
  [false, P + "browser_navigate", { url: "javascript:alert(1)//https://app.example" }],
  [false, P + "browser_navigate", { url: "file:///etc/passwd" }],
  [false, P + "browser_navigate", {}],
  [true, P + "browser_snapshot", {}],
  [true, P + "browser_click", { target: "e1" }, on],
  [true, P + "browser_type", { target: "e1", text: "<img src=x onerror=alert(1)>" }, on],
  [false, P + "browser_type", { target: "e1", text: "x" }, "https://login.other.example/"],
  [false, P + "browser_click", { target: "e1" }],
  [false, P + "browser_click", { target: "e1" }, "https://app.example/pagos/"],
  [true, P + "browser_click", { target: "e1" }, "https://app.example/pagosonline"],
  [true, P + "browser_navigate", { url: "https://app.example/pagos-online" }],
  [false, P + "browser_navigate", { url: "https://app.example/%70agos" }],
  [false, P + "browser_navigate", { url: "https://app.example/%2570agos" }],
  [false, P + "browser_navigate", { url: "https://app.example\\pagos" }],
  [false, P + "browser_navigate", { url: "https://app.example/administración" }],
  [false, P + "browser_navigate", { url: "https://app.example/administraci%C3%B3n" }],
  [false, P + "browser_navigate", { url: "https://app.example/priv/x/../users" }],
  [false, P + "browser_navigate", { url: "https://app.example/priv/./users" }],
  [false, P + "browser_navigate", { url: "https://app.example/priv//users/2" }],
  [false, P + "browser_navigate", { url: "https://app.example/a/b/%2e%2e/../priv/users" }],
  [true, P + "browser_navigate", { url: "https://app.example/priv/other?f=../../etc/passwd" }],
  [true, P + "browser_type", { target: "e1", text: "%' or 1=1 -- %zz" }, on],
  [true, P + "browser_evaluate", { function: "() => fetch('/api/me') // own path" }, on],
  [true, P + "browser_evaluate", { function: "() => fetch('https://app.example/api', { method: 'POST' })" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('/api/7', { method: 'DELETE' })" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('https://other.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('//other.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch(`https://${h}/`)" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('/pagos/7')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('pagos/7')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('//localhost:9876/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('https:\\/\\/other.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('https:\\x2f\\u002fother.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('https:/other.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('https://app.example;@evil.example/')" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('/u/2', { method: 'POST', headers: { 'X-HTTP-Method-Override': 'delete' } })" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('/u/2', { method: '\\x44ELETE' })" }, on],
  [false, P + "browser_evaluate", { function: "() => fetch('/p\\u0061gos/7')" }, on],
  [true, P + "browser_evaluate", { function: "() => location.protocol === 'https:' && 1 //TODO" }, on],
  [true, P + "browser_evaluate", { function: "() => ['https://app.example/a', \"https://www.app.example\"]" }, on],
  [false, P + "browser_evaluate", { function: "() => 1" }, "https://other.example/"],
  [true, P + "browser_tabs", { action: "new", isolatedContext: "B" }],
  [false, P + "browser_tabs", { action: "new", url: "https://other.example/" }],
  [false, P + "browser_file_upload", { paths: ["/work/x"] }, on],
  [false, P + "browser_run_code_unsafe", { code: "1" }, on],
  [false, P + "browser_new_tool", {}, on],
  [true, "adam_playwright_0123456789ab_browser_navigate", { url: "https://app.example/" }],
  [true, B + "send_http1_request", http("app.example")],
  [true, B + "send_http1_request", http("app.example", { content: "POST /login HTTP/1.1\r\n\r\na=1" })],
  [true, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "GET" } })],
  [true, B + "send_to_intruder", http("app.example")],
  [false, B + "send_http1_request", http("app.example", { content: "DELETE /users/2 HTTP/1.1" })],
  [false, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "PUT" } })],
  [false, B + "send_http2_request", http("app.example", { content: undefined })],
  [false, B + "send_http1_request", http("other.example")],
  [false, B + "send_http2_request", http("127.0.0.1")],
  [false, B + "send_http1_request", http("app.example", { content: "GET /pagos HTTP/1.1" })],
  [false, B + "send_http1_request", {}],
  // The server answers for the host that the request names.
  [true, B + "send_http1_request", http("app.example", { content: "GET /a b HTTP/1.1\r\nHost: app.example\r\nReferer: https://other.example/\r\n\r\n" })],
  [true, B + "send_http1_request", http("app.example", { content: "GET https://app.example/ HTTP/1.1\nHost: www.app.example:443\n\n" })],
  [true, B + "send_http1_request", http("app.example", { content: "POST /note HTTP/1.1\r\nHost: app.example\r\n\r\nHost: other.example" })],
  [false, B + "send_http1_request", http("app.example", { content: "GET / HTTP/1.1\r\nHost: other.example\r\n\r\n" })],
  [false, B + "send_http1_request", http("app.example", { content: "GET / HTTP/1.1\r\nHost: app.example\r\nhost : other.example\r\n\r\n" })],
  [false, B + "send_http1_request", http("app.example", { content: "GET http://other.example/ HTTP/1.1" })],
  [false, B + "send_http1_request", http("app.example", { content: "POST /u/2 HTTP/1.1\r\nX-HTTP-Method-Override: DELETE\r\n\r\n" })],
  [false, B + "send_http1_request", http("app.example", { content: "POST /u/2 HTTP/1.1\r\n\r\n_method=%64elete" })],
  [false, B + "send_http1_request", http("app.example#.evil.example")],
  [false, B + "send_http1_request", http("app.example/.evil.example")],
  [false, B + "send_http1_request", http("app.example", { targetPort: "443/x" })],
  [false, B + "send_http1_request", http("app.example", { content: "GET / HTTP/1.1\r\nHost: app.example\r\n\r\nDELETE /users/2 HTTP/1.1\r\nHost: other.example\r\n\r\n" })],
  [false, B + "send_http1_request", http("app.example", { content: "POST / HTTP/1.1\r\nContent-Length: 1\r\n\r\n1DELETE /users/2 HTTP/1.1\r\n\r\n" })],
  [false, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "POST" }, requestBody: "0\r\n\r\nGET /x HTTP/1.1\r\nHost: other.example" })],
  [true, B + "send_http1_request", http("app.example", { content: "POST /c HTTP/1.1\r\n\r\n{\n \"text\": \"GET /x\"\n}" })],
  [false, B + "send_http2_request", http("app.example", { content: "GET /", pseudoHeaders: { ":method": "DELETE" } })],
  [false, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "GET", method: "DELETE" } })],
  [false, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "GET", ":authority": "other.example" } })],
  [false, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "GET" }, headers: { Host: "other.example" } })],
  [true, B + "send_http2_request", http("app.example", { content: undefined, pseudoHeaders: { ":method": "GET", ":authority": "app.example", ":path": "/a" }, headers: { accept: "*/*" } })],
  [true, B + "get_proxy_http_history_regex", past("app\\.example")],
  // As a real model wrote it on Kali.
  [true, B + "get_proxy_http_history_regex", past("(?i)(?:https?://|:authority:\\s*)app\\.example(?::80)?(?:/|\\b)")],
  [true, B + "get_proxy_http_history_regex", past("(?is)GET /search\\.jsp[^\\r\\n]*\\r\\nHost: app\\.example")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example|.*")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example\\(|.*")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example[(]|.*")],
  [false, B + "get_proxy_http_history_regex", past("(app\\.example)?.*")],
  [false, B + "get_proxy_http_history_regex", past("[app\\.example]")],
  [false, B + "get_proxy_http_history_regex", past("[[x]app\\.example].*")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example\\.evil\\.example")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example(\\.evil)")],
  [false, B + "get_proxy_http_history_regex", past("api\\.app\\.example")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example\\c\\|.*")],
  [false, B + "get_proxy_http_history_regex", past("app\\.example\\Q[\\E|.*")],
  [false, B + "get_proxy_http_history_regex", past("(?x)#app\\.example\n.*")],
  [false, B + "get_proxy_http_history_regex", past(".*")],
  [false, B + "get_proxy_http_history", { count: 5, offset: 0 }],
  [true, B + "base64_encode", { content: "a" }],
  [false, B + "set_project_options", { json: "{}" }],
  [false, B + "set_proxy_intercept_state", { intercepting: true }],
  [false, B + "get_active_editor_contents", {}],
  [false, I + "create_interactsh_session", {}],
  [true, E + "mem_context", {}],
  [true, E + "mem_save", { title: "x", content: "admin.app.example is excluded" }],
  [true, E + "mem_session_summary", { content: "x" }],
  [false, E + "mem_delete", { id: 1 }],
  [false, "adam_user_codegraph_codegraph_explore", { query: "x" }],
  [false, "adam_user_other_tool", {}],
  [false, "shell", { command: "id" }],
] as const) is(covers(tool, input, s, page ? [page] : []), want, tool + " " + JSON.stringify(input) + " on " + page)
is(covers(P + "browser_navigate", { url: "http://10.0.0.5:9876/" }, proposal({ targets: ["http://10.0.0.5:8080"] })), false, "other port of a named address")
is(covers(B + "send_http1_request", http("app.example", { targetPort: 80, usesHttps: false }), proposal({ targets: ["https://app.example:8443"] })), false, "only the written port")

const dir = mkdtempSync(tmpdir() + "/guard-")
mkdirSync(dir + "/adam-work/evidence", { recursive: true })
writeFileSync(dir + "/adam-work/evidence/e1.md", "x")
writeFileSync(dir + "/outside.md", "x")
linkSync(dir + "/outside.md", dir + "/adam-work/evidence/hard.md")
symlinkSync("/etc", dir + "/adam-work/findings")
for (const [want, action, ...paths] of [
  [true, "edit", "adam-work/evidence/e1.md"], [true, "edit", "adam-work/reports/r.md"], [true, "read", "adam-work/evidence/e1.md"],
  [true, "read", "adam-work/evidence"], [false, "edit", "adam-work/evidence/hard.md"],
  [false, "edit", "adam-work/engagement.json"], [false, "edit", "adam-work/findings/passwd"], [false, "read", "adam-work/findings/passwd"],
  [false, "edit", "adam-work/evidence/../../x"], [false, "edit", "adam-work/evidence/a", "src/main.go"], [false, "read", "notes.md"],
  [false, "shell", "adam-work/evidence/a"], [false, "edit"],
] as [boolean, string, ...string[]][]) is(draft(action, paths, dir), want, action + " " + paths)

// The plugin itself, on a host that records what it registers.
const hooks: Record<string, any> = {}, tools: any = {}, commands: any = {}, kept = new Map<string, any>(), said: string[] = []
const on2 = (name: string) => async (event: string, run: any) => void (hooks[name + "." + event] = run)
let answer = true, parent: string | undefined
await plugin.setup({
  location: { directory: dir },
  storage: { get: async (k: string) => structuredClone(kept.get(k)), set: async (k: string, v: any) => void kept.set(k, structuredClone(v)), remove: async (k: string) => void kept.delete(k) },
  session: { hook: on2("session"), get: async () => ({ parentID: parent }), synthetic: async (m: any) => void said.push(m.text) },
  tool: { hook: on2("tool"), transform: async (edit: any) => edit({ add: (t: any) => (tools[t.name] = t) }) },
  command: { transform: async (edit: any) => edit({ add: (c: any) => (commands[c.name] = c) }) },
  permission: {
    hook: on2("permission"),
    assert: async (request: any) => {
      const event = { ...request, effect: "allow" }
      await hooks["permission.evaluate"](event)
      is(event.effect + " " + request.save.length, "ask 0", "the approval always asks and stores nothing")
      is(event.message.includes("testfire.net"), true, "the approval names the target")
      if (!answer) throw Error("rejected")
    },
  },
})
const call = { sessionID: "s1", agent: adam, messageID: "m", id: "c" }
const decide = async (action: string, input: any = {}, more: any = {}) => {
  const event = { sessionID: "s1", agent: adam, action, resources: ["*"], metadata: { input }, effect: "ask", ...more }
  await hooks["permission.evaluate"](event)
  return event.effect
}
is(await decide(start, {}, { effect: "deny", metadata: {} }), "deny", "an operator can turn the approval off")
const go = { url: "http://testfire.net/" }, away = { url: "http://other.example/" }
is(await decide(P + "browser_navigate", go), "ask", "nothing is approved yet")
answer = false
is(await tools[start].execute({ targets: ["testfire.net"] }, call).catch(() => "rejected"), "rejected", "a rejection reaches the model")
is(await decide(P + "browser_navigate", go), "ask", "a rejection approves nothing")
is(await decide(P + "browser_navigate", go, { effect: "allow" }), "ask", "a rejection also stops a saved approval")
answer = true
is((await tools[start].execute({ targets: ["testfire.net"] }, call)).content.includes("testfire.net"), true, "approved")
is(await decide(P + "browser_navigate", go), "allow", "inside")
is(await decide(P + "browser_navigate", away), "ask", "outside")
is(await decide(P + "browser_navigate", away, { effect: "allow" }), "ask", "a saved approval does not widen the assessment")
is(await decide(P + "browser_navigate", go, { sessionID: "s2" }), "ask", "another session")
is(await decide(P + "browser_navigate", go, { agent: "build" }), "ask", "another agent")
is(await decide("edit", {}, { resources: ["adam-work/evidence/e2.md"] }), "allow", "a note")
is(await decide("edit", {}, { resources: ["adam-work/engagement.json"] }), "ask", "the engagement draft")
is(await decide("edit", {}, { resources: ["adam-work/engagement.json"], effect: "allow" }), "ask", "a saved edit approval")
is(await decide("edit", {}, { resources: ["adam-work/resume/x.md"], effect: "deny" }), "deny", "a denial stays")
const page = (url: string, more = {}) => hooks["tool.execute.after"]({ ...call, tool: P + "browser_snapshot", status: "completed", ...more, result: { content: [{ type: "text", text: "### Page\n- Page URL: " + url + "\n" }] } })
is(await decide(P + "browser_click", { target: "e1" }), "ask", "an unknown page")
await page("http://testfire.net/login.jsp")
is(await decide(P + "browser_click", { target: "e1" }), "allow", "an approved page")
await page("http://other.example/")
is(await decide(P + "browser_click", { target: "e1" }), "ask", "after a redirect to another host")
await page("http://testfire.net/")
await page("http://other.example/", { sessionID: "s2" })
is(await decide(P + "browser_click", { target: "e1" }), "ask", "another session moved the shared browser")
await page("http://testfire.net/")
const fail = (message: string) => hooks["tool.execute.after"]({ ...call, tool: P + "browser_click", status: "error", error: { message } })
await fail("### Error\nError: Ref e999 not found in the current page snapshot. Try capturing new snapshot.")
is(await decide(P + "browser_click", { target: "e2" }), "allow", "an outdated reference did not move the page")
await fail("### Error\nTimeoutError: click: Timeout 5000ms exceeded.")
is(await decide(P + "browser_click", { target: "e1" }), "ask", "a failed call leaves the page unknown")
await page("http://testfire.net/a\n- Page URL: http://other.example/")
is(await decide(P + "browser_click", { target: "e1" }), "ask", "a page that prints another address")
await page("http://testfire.net/")
kept.get("assessment/s1").until = 0
is(kept.get("assessment/s1").left < 500, true, "each call counts")
await commands["adam-revoke"].execute({ sessionID: "s1" })
is(await decide(P + "browser_navigate", go), "ask", "revoked")
is(await decide(P + "browser_navigate", go, { effect: "allow" }), "ask", "revoking also stops a saved approval")
is(await decide("edit", {}, { resources: ["adam-work/evidence/e2.md"], effect: "allow" }), "ask", "and a saved edit")
is(await decide(P + "browser_navigate", go, { sessionID: "s9", effect: "allow" }), "allow", "without an assessment OpenCode decides")
is(said.length, 1, "the model is told")
kept.set("assessment/s3", { targets: [{ host: "testfire.net" }], exclude: [], hours: 4, until: Date.now() - 1, left: 9 })
is(await decide(P + "browser_navigate", go, { sessionID: "s3" }), "ask", "expired")
kept.set("assessment/s4", { targets: [{ host: "testfire.net" }], exclude: [], hours: 4, until: Date.now() + 1e6, left: 1 })
is(await decide(P + "browser_navigate", go, { sessionID: "s4" }), "allow", "the last call")
is(await decide(P + "browser_navigate", go, { sessionID: "s4" }), "ask", "no calls left")
for (const [who, up] of [["build", undefined], [adam, "s0"]] as const) {
  parent = up
  is(await tools[start].execute({ targets: ["testfire.net"] }, { ...call, agent: who }).catch(() => "refused"), "refused", "only Adam's main session: " + who + " " + up)
}
// The server already belongs to the folder: a project name from the model fails.
const memo = (agent: string) => ({ agent, tools: { [E + "mem_save"]: { description: "d", input: { type: "object", properties: { title: {}, project: {}, session_id: {}, recovery_token: {} }, required: ["title", "project"] } }, [E + "mem_update"]: { description: "d", input: { type: "object", properties: { id: {}, expected_project: {} }, required: ["id", "expected_project"] } }, [P + "browser_click"]: { description: "d", input: { type: "object", properties: { project: {} } } }, other: { description: "d" } } as any })
const seen = memo(adam)
await hooks["session.context"](seen)
is(JSON.stringify(seen.tools[E + "mem_save"].input), '{"type":"object","properties":{"title":{}},"required":["title"]}', "Adam is not offered a project")
is(JSON.stringify(seen.tools[E + "mem_update"].input.required), '["id","expected_project"]', "an update still names its owner")
is(JSON.stringify(seen.tools[P + "browser_click"].input.properties), '{"project":{}}', "other servers keep their fields")
const before = async (tool: string, input: any, agent = adam) => { const e = { ...call, agent, tool, input }; await hooks["tool.execute.before"](e); return JSON.stringify(e.input) }
is(await before(E + "mem_context", { project: "prueba-cero" }), "{}", "an invented project is dropped")
is(await before("adam_engram_0123456789ab_mem_search", { query: "x", all_projects: true, org: "o" }), '{"query":"x"}', "also for a project registration")
is(await before(E + "mem_update", { id: 1, expected_project: "adam-1", project: "x" }), '{"id":1,"expected_project":"adam-1"}', "the owner of an update stays")
is(await before(P + "browser_type", { project: "x" }), '{"project":"x"}', "another server's input")
is(await before("engram_mem_save", { project: "x" }), '{"project":"x"}', "the operator's own Engram")
is(await before(E + "mem_save", undefined), undefined, "no input")
const offered = { agent: "build", tools: { [start]: 1, [P + "browser_navigate"]: 1, read: 1 } }
await hooks["session.context"](offered)
is(Object.keys(offered.tools).join(), "read", "other agents are not offered the tools")
console.log(failed ? failed + " failed" : "all decisions hold")
process.exit(failed ? 1 : 0)
