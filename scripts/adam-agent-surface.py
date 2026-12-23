"""Native host regression. Run through TestNativeOrchestratorSurface only."""
import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import shutil
import signal
import time


def main():
    assert Path.home() == Path("/home/test") and Path.cwd() == Path("/workspace")
    assert {x.split(":")[0].strip() for x in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    config = Path.home() / ".config/opencode"
    shutil.copytree("/case", config)
    host = runpy.run_path("/test-opencode-v2-host.py")
    model = runpy.run_path("/opencode_v2_loopback.py")
    marker = "Inventory " + secrets.token_hex(8)
    offered = []
    requested_tool = None
    results = []
    commands = {"adam_user_engram": ["/engram", "mcp", "--tools=mem_search,mem_get_observation,mem_save",
                                     "--project", "fixture"]}
    probes = {"adam_user_engram_mem_search": {"query": "fixture"}}
    if Path("/tools/codegraph").is_dir():
        commands.update({
            "adam_user_codegraph": ["/tools/codegraph/bin/codegraph", "serve", "--mcp", "--no-watch", "--path", "/workspace"],
            "adam_user_playwright": ["/tools/codegraph/node", "/tools/browser/node_modules/@playwright/mcp/cli.js",
                                     "--isolated", "--headless"],
        })
        probes.update({"adam_user_codegraph_codegraph_explore": {"query": "fixture", "projectPath": "/workspace"},
                       "adam_user_playwright_browser_snapshot": {}})
    agent_id = "adam-orchestrator"

    def session(api, agent):
        record = api("/api/session", {"agent": agent, "location": {"directory": "/workspace"},
                                      "model": {"providerID": "fixture", "id": "parent"}})["data"]
        assert record["agent"] == agent
        return record["id"]

    def connected(api, query):
        states = {s["name"]: s["status"]["status"] for s in api("/api/mcp" + query)["data"]}
        return all(states.get(name) == "connected" for name in commands)

    class Census:
        def reply(self, body):
            if any(m["role"] == "user" and marker in str(m["content"]) for m in body["messages"]) and "tools" in body:
                offered.append(sorted(t["function"]["name"] for t in body["tools"]))
                feedback = [m for m in body["messages"] if m["role"] == "tool"]
                if feedback:
                    results.append(str(feedback[-1]["content"]))
                elif requested_tool and requested_tool in offered[-1]:
                    args = {"path": "audit_event.py"} if requested_tool == "read" else probes[requested_tool]
                    return {"tool_calls": [{"index": 0, "id": "scope-check", "type": "function",
                                            "function": {"name": requested_tool, "arguments": json.dumps(args)}}]}
            return {"content": "End of inventory."}

    with model["local_provider"](review_script=Census(), max_requests=48) as (origin, _, failures):
        settings = {"providers": model["fixture_provider_config"](origin), "model": "fixture/parent",
                    "mcp": {"servers": {name: {"type": "local", "codemode": False, "command": cmd,
                        "environment": {"ENGRAM_DATA_DIR": "/memory", "CODEGRAPH_NO_DAEMON": "1",
                                        "CODEGRAPH_TELEMETRY": "0"}} for name, cmd in commands.items()}},
                    "policies": [{"action": "tool.use", "resource": name + "_*:*", "effect": "deny"}
                                 for name in commands]}
        (config / "opencode.json").write_text(json.dumps(settings))
        password = secrets.token_hex(16)
        auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
        env = {**os.environ, "MODELS_DEV_API_URL": origin + "/catalog/api.json", "OPENCODE_PASSWORD": password}
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(), env) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            query = "?location%5Bdirectory%5D=%2Fworkspace"
            deadline = time.monotonic() + 20
            while time.monotonic() < deadline:
                agents = {a["id"]: a for a in api("/api/agent" + query)["data"]}
                if connected(api, query) and agent_id in agents:
                    break
                time.sleep(.15)
            else:
                raise RuntimeError("generated agent or real local MCP unavailable")
            assert agents[agent_id]["mode"] == "primary"
            sid = session(api, agent_id)
            api(f"/api/session/{sid}/prompt", {"text": marker})
            api(f"/api/experimental/session/{sid}/wait", {}, timeout=25)
            assert not failures and offered and all(tools == ["skill"] for tools in offered), offered
            print("Baseline:", ", ".join(commands), "connected; actual global Adam provider tools:", offered[0])
        # Same global registration, name and policy. Change only this disposable
        # project's agent permission; do not lift a policy or grant a prompt.
        rules = [{"action": action, "resource": "*", "effect": "ask"} for action in probes]
        Path("opencode.json").write_text(json.dumps({"agents": {agent_id: {"permissions": [*rules,
            {"action": "read", "resource": "audit_event.py", "effect": "ask"}]}}}))
        offered.clear()
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(), env) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            deadline = time.monotonic() + 20
            while time.monotonic() < deadline:
                agent = next((a for a in api("/api/agent" + query)["data"] if a["id"] == agent_id), {})
                if connected(api, query) and all(r in agent.get("permissions", []) for r in rules):
                    break
                time.sleep(.15)
            else:
                raise RuntimeError("project ask rule or connected MCP not observed")
            for actor in (agent_id, "build"):
                for requested_tool in probes:
                    offered.clear()
                    results.clear()
                    sid = session(api, actor)
                    api(f"/api/session/{sid}/prompt", {"text": marker})
                    api(f"/api/experimental/session/{sid}/wait", {}, timeout=15)
                    assert offered and not failures
                    if requested_tool not in offered[0]:
                        # No dispatch verdict if OpenCode withheld the schema.
                        assert actor != agent_id and not results, (actor, requested_tool, offered)
                        print(actor, requested_tool, "not offered")
                    else:
                        assert results and "blocked by configuration policy" in results[-1].lower(), results
                        print(actor, requested_tool, "offered; dispatch denied by host policy")
            # Test client replies are synthetic, never approvals in a real user profile.
            requested_tool = "read"
            for decision in ("reject", "once"):
                content = "TEST_ONLY_" + secrets.token_hex(12)
                Path("audit_event.py").write_text(f"event = '{content}'\n")
                results.clear()
                offered.clear()
                sid = session(api, agent_id)
                api(f"/api/session/{sid}/prompt", {"text": marker})
                deadline = time.monotonic() + 8
                while time.monotonic() < deadline:
                    pending = api(f"/api/session/{sid}/permission")["data"]
                    if pending:
                        break
                    time.sleep(.1)
                assert len(pending) == 1, pending
                req = pending[0]
                assert (req["sessionID"], req["action"], req["resources"]) == (sid, "read", ["audit_event.py"]), req
                assert not results
                api(f"/api/session/{sid}/permission/{req['id']}/reply", {"decision": decision})
                api(f"/api/experimental/session/{sid}/wait", {}, timeout=20)
                assert offered and "read" in offered[0] and not failures
                assert (content in str(results)) == (decision == "once"), results
                print(f"Native read audit_event.py, test decision={decision}: returned file content={bool(content in str(results))}.")


if __name__ == "__main__":
    signal.alarm(65)
    main()
