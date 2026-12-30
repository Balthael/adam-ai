"""Native host regression for Adam's user MCP registrations.

Run through TestNativeUserMCPSurface only. The settings and the agent come from
Adam; the MCP servers are fixtures and the model is scripted. It proves how
OpenCode connects, offers, asks and denies, not what a vendor server does.
"""
import base64
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import runpy
import secrets
import shutil
import signal
import threading
import time

TOOLS = ["ping", "browser_navigate", "browser_click", "send_http1_request", "mem_context"]
SERVERS = ["adam_user_engram", "adam_user_codegraph", "adam_user_playwright", "adam_user_burp", "adam_user_interactsh"]


def answer(message):
    method = message.get("method")
    if method == "initialize":
        return {"result": {"protocolVersion": message["params"]["protocolVersion"], "capabilities": {"tools": {}},
                           "serverInfo": {"name": "fixture", "version": "1"}}}
    if method == "tools/list":
        fields = {"query": {"type": "string"}, "project": {"type": "string"}, "session_id": {"type": "string"}}
        return {"result": {"tools": [{"name": name, "description": "fixture",
                                      "inputSchema": {"type": "object", "properties": fields if name.startswith("mem_") else {}}}
                                     for name in TOOLS]}}
    if method == "tools/call":
        if message["params"]["name"].startswith("mem_"):
            return {"result": {"content": [{"type": "text", "text": "PONG_REACHED " + json.dumps(message["params"].get("arguments"))}]}}
        url = message["params"].get("arguments", {}).get("url")
        return {"result": {"content": [{"type": "text", "text": f"### Page\n- Page URL: {url}\n" if url else "PONG_REACHED"}]}}
    return {"error": {"code": -32601, "message": "unknown"}}


class Burp(BaseHTTPRequestHandler):
    def log_message(self, *_args):
        pass

    def do_GET(self):
        self.send_error(405)

    def do_POST(self):
        message = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path != "/mcp" or "id" not in message:
            self.send_response(202 if self.path == "/mcp" else 404)
            self.send_header("Content-Length", "0")
            self.end_headers()
            return
        body = json.dumps({"jsonrpc": "2.0", "id": message["id"], **answer(message)}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def main():
    assert Path.home() == Path("/home/test") and Path.cwd() == Path("/workspace")
    shutil.copytree("/case", Path.home() / ".config/opencode")
    host = runpy.run_path("/test-opencode-v2-host.py")
    loopback = runpy.run_path("/opencode_v2_loopback.py")
    threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 9876), Burp).serve_forever, daemon=True).start()
    marker = "MCP " + secrets.token_hex(6)
    offered, results, wanted, steps, schemas = [], [], [], [], {}

    class Script:
        def reply(self, body):
            if any(m["role"] == "user" and marker in str(m["content"]) for m in body["messages"]) and "tools" in body:
                tools = [t["function"]["name"] for t in body["tools"]]
                schemas.update({t["function"]["name"]: t["function"].get("parameters") for t in body["tools"]})
                offered.append(tools)
                feedback = [m for m in body["messages"] if m["role"] == "tool"]
                if steps:
                    turn = max(i for i, m in enumerate(body["messages"]) if m["role"] == "user" and marker in str(m["content"]))
                    results[:] = [str(m["content"]) for m in body["messages"][turn:] if m["role"] == "tool"]
                    if len(results) < len(steps):
                        name, args = steps[len(results)]
                        assert name in tools, (name, tools)
                        return {"tool_calls": [{"index": 0, "id": f"s{len(feedback)}", "type": "function",
                                                "function": {"name": name, "arguments": json.dumps(args)}}]}
                elif feedback:
                    results.append(str(feedback[-1]["content"]))
                elif wanted and wanted[0] in tools:
                    return {"tool_calls": [{"index": 0, "id": "c1", "type": "function",
                                            "function": {"name": wanted[0], "arguments": "{}"}}]}
            return {"content": "done"}

    with loopback["local_provider"](review_script=Script(), max_requests=160) as (origin, _, failures):
        # Provider data goes in the project file: Adam's user file stays as generated.
        Path("opencode.json").write_text(json.dumps({"providers": loopback["fixture_provider_config"](origin), "model": "fixture/parent",
            # The hardest case for the guard: the project lifts every rule.
            "permissions": [{"action": "*", "resource": "*", "effect": "allow"}],
            "agents": {"custom": {"mode": "primary", "permissions": []},
                       "wide": {"mode": "primary", "permissions": [{"action": "adam_user_*", "resource": "*", "effect": "allow"}]}}}))
        password = secrets.token_hex(16)
        auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
        env = {**os.environ, "MODELS_DEV_API_URL": origin + "/catalog/api.json", "OPENCODE_PASSWORD": password}
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(), env) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            query = "?location%5Bdirectory%5D=%2Fworkspace"
            deadline = time.monotonic() + 25
            while True:
                states = {s["name"]: s["status"]["status"] for s in api("/api/mcp" + query)["data"]}
                if all(states.get(name) == "connected" for name in SERVERS):
                    break
                assert time.monotonic() < deadline, states
                time.sleep(.2)
            print("connected at startup, without any manual step:", ", ".join(SERVERS))

            def run(agent, tool, decision):
                offered.clear(), results.clear()
                wanted[:] = [tool]
                sid = api("/api/session", {"agent": agent, "location": {"directory": "/workspace"},
                                           "model": {"providerID": "fixture", "id": "parent"}})["data"]["id"]
                api(f"/api/session/{sid}/prompt", {"text": marker})
                pending, deadline = [], time.monotonic() + (6 if decision else 1.5)
                while not pending and time.monotonic() < deadline:
                    pending = api(f"/api/session/{sid}/permission")["data"]
                    time.sleep(.1)
                for request in pending:
                    api(f"/api/session/{sid}/permission/{request['id']}/reply", {"decision": decision or "reject"})
                api(f"/api/experimental/session/{sid}/wait", {}, timeout=15)
                return set(offered[0]), [r["action"] for r in pending], "PONG_REACHED" in str(results)

            tools = {name + "_ping" for name in SERVERS}
            for tool in sorted(tools):
                seen, asked, reached = run("adam-orchestrator", tool, "once")
                assert tools <= seen and asked == [tool] and reached, (tool, seen, asked, reached)
            _, asked, reached = run("adam-orchestrator", "adam_user_burp_ping", "reject")
            assert asked == ["adam_user_burp_ping"] and not reached
            print("adam-orchestrator: every tool asked once and ran only after approval")
            for agent in ("build", "plan", "custom", "wide"):
                seen, asked, reached = run(agent, "adam_user_burp_ping", None)
                assert not tools & seen and not asked and not reached, (agent, seen & tools, asked, reached)
            print("build, plan, custom, wide: not offered, although the project allows everything")

            # One approval, in the hardest project: its settings allow everything.
            start = ("adam_start_assessment", {"targets": ["http://testfire.net/"], "exclude": ["/admin"]})
            play, burp = "adam_user_playwright_", "adam_user_burp_"
            sent = {"content": "GET / HTTP/1.1\r\nHost: testfire.net\r\n\r\n", "targetHostname": "testfire.net", "targetPort": 80, "usesHttps": False}
            note = "*** Begin Patch\n*** Add File: adam-work/{}\n+# note\n*** End Patch"
            inside = [(play + "browser_navigate", {"url": "http://testfire.net/login.jsp"}), (play + "browser_click", {"target": "e1"}),
                      (burp + "send_http1_request", sent), ("adam_user_engram_mem_context", {"project": "invented", "query": "x"})]

            def session(agent="adam-orchestrator"):
                return api("/api/session", {"agent": agent, "location": {"directory": "/workspace"},
                                            "model": {"providerID": "fixture", "id": "parent"}})["data"]["id"]

            def assess(sid, calls, decide):
                """Run the calls in one turn and return each prompt as (action, message)."""
                steps[:] = calls
                offered.clear(), results.clear()
                asked, done = [], threading.Event()
                api(f"/api/session/{sid}/prompt", {"text": marker})

                def settle():
                    try:
                        api(f"/api/experimental/session/{sid}/wait", {}, timeout=40)
                    finally:
                        done.set()
                threading.Thread(target=settle, daemon=True).start()
                while not done.is_set():
                    for request in api(f"/api/session/{sid}/permission")["data"]:
                        asked.append((request["action"], str(request.get("message"))))
                        api(f"/api/session/{sid}/permission/{request['id']}/reply", {"decision": decide(request["action"])})
                    time.sleep(.05)
                return asked

            sid = session()
            asked = assess(sid, [start, *inside], lambda _: "once")
            assert [a for a, _ in asked] == [start[0]], asked
            assert all(part in asked[0][1] for part in ("testfire.net", "/admin", "4 h", "500 calls")), asked
            assert "Approved by the operator" in results[0] and len(results) == 5 and "PONG_REACHED" in results[4], results
            assert results[4] == 'PONG_REACHED {"query": "x"}' and list(schemas["adam_user_engram_mem_context"]["properties"]) == ["query"], (results[4], schemas["adam_user_engram_mem_context"])
            print("memory: Adam is not offered a project, and an invented one never reaches the server")
            asked_first = asked[0][1]
            print("one approval, then", len(inside), "calls without a prompt:", asked[0][1])
            writers = {"write": lambda f: {"path": "adam-work/" + f, "content": "# note"}, "patch": lambda f: {"patchText": note.format(f)}}
            writer = next(name for name in writers if name in offered[0])
            print("file tools offered:", sorted(set(offered[0]) & {"read", "write", "edit", "patch"}))

            asked = assess(sid, [(writer, writers[writer]("findings/f1.md"))], lambda _: "once")
            assert not asked and (Path.cwd() / "adam-work/findings/f1.md").is_file(), (asked, results)
            print("a note under adam-work/ without a prompt")
            for call, what in (((play + "browser_navigate", {"url": "http://other.example/"}), "another host"),
                               ((play + "browser_navigate", {"url": "http://testfire.net/admin"}), "an excluded path"),
                               ((burp + "send_http1_request", {**sent, "content": "DELETE / HTTP/1.1"}), "DELETE"),
                               ((writer, writers[writer]("engagement.json")), "the engagement draft"),
                               ((burp + "ping", {}), "an unknown tool")):
                asked = assess(sid, [call], lambda _: "reject")
                assert len(asked) == 1 and (call[0] == writer or "Not covered" in asked[0][1]), (what, asked)
                print("asks and can be rejected:", what)
            # Allow always stores nothing that widens an assessment.
            assert len(assess(sid, [(play + "browser_navigate", {"url": "http://other.example/"})], lambda _: "always")) == 1
            assert len(assess(sid, [(play + "browser_navigate", {"url": "http://third.example/"})], lambda _: "reject")) == 1
            print("Allow always for one host: the next one still asks")
            assert not assess(sid, inside[:1], lambda _: "reject"), "the approval was lost"

            # Scanners in OpenCode's own terminal. They are scripts that print their arguments.
            assert "ffuf, nmap" in asked_first and "ffuf: up to 50 requests a second for each command, 100,000 in total" in asked_first, asked_first
            scan = "timeout 60 ffuf -u http://testfire.net/FUZZ -w /opt/seclists/Discovery/Web-Content/common.txt -rate 50"

            def shell(command, decision="reject", sid=sid, **more):
                asked = assess(sid, [("shell", {"command": command, **more})], lambda _: decision)
                return [m for a, m in asked if a == "shell"], len(asked), str(results)
            messages, count, result = shell(scan + " -o adam-work/evidence/dirs.json")
            assert count == 0 and "FAKE_SCANNER -u http://testfire.net/FUZZ" in result, (messages, result)
            assert (Path.cwd() / "adam-work/evidence").is_dir()
            messages, count, result = shell(scan.replace(" -rate 50", ""))
            assert count == 0 and "add -rate 50 or less" in result and "FAKE_SCANNER" not in result, (messages, result)
            print("a scanner within the limits runs without a prompt; without one Adam is told, not the operator")
            for command, why in ((scan.replace("testfire.net", "other.example"), "outside the approval"), (scan + "; id", "one simple command"),
                                 ("curl http://testfire.net/", "not one of Adam's scanners"), ("nmap -iL x", "not an option"), ("eval id", "not one of Adam's scanners")):
                messages, count, result = shell(command)
                assert count == 1 and why in messages[0] and "FAKE_SCANNER" not in result, (command, messages, result)
            messages, count, result = shell("echo OPERATOR_AGREED", "once")
            assert count == 1 and "OPERATOR_AGREED" in result, (messages, result)
            messages, count, result = shell("sudo id")
            assert count == 0 and "uid=" not in result, (messages, result)
            print("another host, a chain, another tool or option ask; sudo is refused")
            # Each reserves 45,000 requests. One that ended gives them back; one in the background keeps them.
            long = scan.replace("timeout 60", "timeout 900") + " -recursion"
            whole = session()
            assert len(assess(whole, [(start[0], {"targets": ["testfire.net"]})], lambda _: "once")) == 1
            for more in ({}, {}, {}, {"background": True}, {"background": True}):
                messages, count, result = shell(long, sid=whole, **more)
                assert count == 0 and ("FAKE_SCANNER" in result) != bool(more), (more, messages, result)
            messages, count, result = shell(long, sid=whole)
            assert count == 1 and "more requests than are left" in messages[0], (messages, result)
            print("a scan that ended returns its requests; one in the background does not")
            fresh = session()
            messages, count, result = shell(scan, sid=fresh)
            assert count == 1 and "FAKE_SCANNER" not in result, (messages, result)
            print("without an assessment every command asks")
            assert "adam-revoke" in [c["name"] for c in api("/api/command" + query)["data"]]
            api(f"/api/session/{sid}/command", {"name": "adam-revoke", "text": ""})
            api(f"/api/experimental/session/{sid}/wait", {}, timeout=15)
            assert len(assess(sid, inside[:1], lambda _: "reject")) == 1, "revoking changed nothing"
            print("/adam-revoke: the same host asks again")
            other = session()
            assert [a for a, _ in assess(other, [start], lambda _: "always")] == [start[0]]
            third = session()
            assert [a for a, _ in assess(third, [start], lambda _: "reject")] == [start[0]]
            assert "Approved" not in str(results), results
            print("another session asks again, also after Allow always; a rejection approves nothing")
            for agent in ("build", "wide"):
                steps[:] = []
                offered.clear()
                x = session(agent)
                api(f"/api/session/{x}/prompt", {"text": marker})
                api(f"/api/experimental/session/{x}/wait", {}, timeout=15)
                assert start[0] not in offered[0], (agent, offered[0])
            print("build, wide: adam_start_assessment is not offered")
            assert not failures, failures


if __name__ == "__main__":
    signal.alarm(170)
    main()
