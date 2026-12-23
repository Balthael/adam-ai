"""Native host regression for adam-work drafts. Run through TestNativeWorkDraftSurface only.

The loopback provider scripts tool calls; nothing here is model reasoning or a
real operator approval. It checks which file tools OpenCode 2.4.3 offers the
project Adam-Orchestrator for a generic and a GPT model ID, and that writes ask
under adam-work/ and are denied elsewhere and under adam-work/resume/.
"""
import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import shutil
import signal
import time

PATCH = "*** Begin Patch\n*** Add File: {}\n+# probe\n*** End Patch"


def main():
    assert Path.home() == Path("/home/test") and Path.cwd() == Path("/workspace")
    shutil.copytree("/case/.opencode", "/workspace/.opencode")
    host = runpy.run_path("/test-opencode-v2-host.py")
    model = runpy.run_path("/opencode_v2_loopback.py")
    marker = "Work " + secrets.token_hex(6)
    offered, results, want = [], [], {}

    class Script:
        def reply(self, body):
            if any(m["role"] == "user" and marker in str(m["content"]) for m in body["messages"]) and "tools" in body:
                tools = sorted(t["function"]["name"] for t in body["tools"])
                offered.append(tools)
                feedback = [m for m in body["messages"] if m["role"] == "tool"]
                if feedback:
                    results.append(str(feedback[-1]["content"]))
                elif want.get("call") in tools:
                    return {"tool_calls": [{"index": 0, "id": "w1", "type": "function",
                            "function": {"name": want["call"], "arguments": json.dumps(want["args"])}}]}
            return {"content": "done"}

    with model["local_provider"](review_script=Script(), max_requests=48) as (origin, _, failures):
        providers = model["fixture_provider_config"](origin)
        providers["fixture"]["models"] = {name: {"limit": {"context": 32768, "output": 1024}, "capabilities": {
            "tools": True, "input": ["text"], "output": ["text"]}} for name in ("parent", "gpt-6.3-astra")}
        config = Path.home() / ".config/opencode"
        config.mkdir(parents=True)
        (config / "opencode.json").write_text(json.dumps({"providers": providers, "model": "fixture/parent"}))
        password = secrets.token_hex(16)
        auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
        env = {**os.environ, "MODELS_DEV_API_URL": origin + "/catalog/api.json", "OPENCODE_PASSWORD": password}
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(), env) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            query = "?location%5Bdirectory%5D=%2Fworkspace"
            deadline = time.monotonic() + 20
            while time.monotonic() < deadline:
                if any(a["id"] == "adam-orchestrator" for a in api("/api/agent" + query)["data"]):
                    break
                time.sleep(.15)
            else:
                raise RuntimeError("project agent unavailable")

            def run(model_id, call=None, args=None, decision="once"):
                offered.clear(), results.clear(), want.clear()
                if call:
                    want.update(call=call, args=args)
                sid = api("/api/session", {"agent": "adam-orchestrator", "location": {"directory": "/workspace"},
                                           "model": {"providerID": "fixture", "id": model_id}})["data"]["id"]
                api(f"/api/session/{sid}/prompt", {"text": marker})
                pending = []
                deadline = time.monotonic() + 4
                while call and time.monotonic() < deadline:
                    pending = api(f"/api/session/{sid}/permission")["data"]
                    if pending:
                        break
                    time.sleep(.1)
                asked = [(r["action"], r["resources"]) for r in pending]
                for r in pending:
                    api(f"/api/session/{sid}/permission/{r['id']}/reply", {"decision": decision})
                api(f"/api/experimental/session/{sid}/wait", {}, timeout=15)
                return offered[0] if offered else [], asked, results[-1] if results else ""

            generic, _, _ = run("parent")
            gpt, _, _ = run("gpt-6.3-astra")
            assert {"read", "write", "edit"} <= set(generic) and "patch" not in generic, generic
            assert {"read", "patch"} <= set(gpt) and not {"write", "edit"} & set(gpt), gpt
            print("generic model file tools:", sorted({"read", "write", "edit", "patch"} & set(generic)))
            print("GPT model file tools:", sorted({"read", "write", "edit", "patch"} & set(gpt)))

            cases = [
                ("parent", "write", {"path": "adam-work/a.md", "content": "# a\n"}, "adam-work/a.md", True),
                ("gpt-6.3-astra", "patch", {"patchText": PATCH.format("adam-work/b.md")}, "adam-work/b.md", True),
                ("parent", "write", {"path": "notes.md", "content": "# n\n"}, None, False),
                ("gpt-6.3-astra", "patch", {"patchText": PATCH.format("notes2.md")}, None, False),
                ("parent", "write", {"path": "adam-work/resume/r.md", "content": "# r\n"}, None, False),
                ("gpt-6.3-astra", "patch", {"patchText": PATCH.format("adam-work/resume/r2.md")}, None, False),
            ]
            for model_id, call, args, resource, allowed in cases:
                _, asked, result = run(model_id, call, args)
                target = resource or args.get("path") or args["patchText"].split("Add File: ")[1].split("\n")[0]
                if allowed:
                    assert asked == [("edit", [resource])], (call, asked)
                    assert Path(resource).is_file(), (call, result)
                else:
                    assert asked == [] and "permission denied" in result.lower(), (call, asked, result)
                    assert not Path(target).exists(), target
                print(model_id, call, target, "asked and written" if allowed else "denied without prompt")
            _, asked, result = run("gpt-6.3-astra", "read", {"path": "adam-work/a.md"})
            assert asked == [("read", ["adam-work/a.md"])] and "# a" in result, (asked, result)
            _, asked, result = run("parent", "write", {"path": "adam-work/c.md", "content": "# c\n"}, decision="reject")
            assert asked == [("edit", ["adam-work/c.md"])] and not Path("adam-work/c.md").exists(), (asked, result)
            print("read under adam-work asked; rejected write left no file")
            assert not failures, failures


if __name__ == "__main__":
    signal.alarm(110)
    main()
