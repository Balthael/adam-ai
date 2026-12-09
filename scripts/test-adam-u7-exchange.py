"""Test-only native inventory and routing replay; never part of the launcher."""

import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import subprocess
import sys
import time


ROLES = {"adam-orchestrator": "primary", "adam-analyst": "subagent", "adam-reviewer": "subagent"}
PROJECT_ROLES = {"adam-orchestrator": "primary"}
INTERNALS = ROLES.keys() - PROJECT_ROLES.keys()
SKILLS = {"adam-engagement-intake", "adam-evidence-handling", "adam-hypothesis-handling", "adam-finding-review"}
QUERY = "?location%5Bdirectory%5D=%2Fworkspace"
DENY = {"action": "*", "resource": "*", "effect": "deny"}
ACTIONS = ("shell", "read", "patch", "glob", "grep", "webfetch", "websearch", "subagent", "execute", "skill", "u7-unlisted")


def ensure_isolated():
    assert Path.cwd() == Path("/workspace") and os.environ["HOME"] == "/home/replay"
    assert {line.split(":")[0].strip() for line in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    assert subprocess.check_output(["/opencode", "--version"], text=True).strip() == "opencode v2.4.3"


def check_roles(agents, expected):
    for id, mode in expected.items():
        agent = agents[id]
        assert agent["mode"] == mode, (id, agent["mode"])
        index = agent["permissions"].index(DENY)
        assert all(rule["effect"] == "deny" for rule in agent["permissions"][index:]), id


def inventory(installed):
    """Query read-only project definitions with an independent agent (mode: all) and skill control."""
    ensure_isolated()
    client = runpy.run_path("/client.py")
    password = secrets.token_hex(16)
    env = {**os.environ, "OPENCODE_PASSWORD": password}
    with client["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(), env) as proc:
        address = client["read_address"](proc)
        auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
        call = client["fixture_request"](address, auth)
        end = time.monotonic() + 15
        while time.monotonic() < end:
            agents, skills = [{v["id"]: v for v in call("/api/" + route + QUERY)["data"]} for route in ("agent", "skill")]
            if all("operator-control" in values for values in (agents, skills)):
                primaries = {id for id, agent in agents.items() if agent["mode"] in ("primary", "all")}
                destinations = {id for id, agent in agents.items() if agent["mode"] in ("subagent", "all")}
                assert "operator-control" in primaries & destinations, "unrelated agent missing as choice or destination"
                if INTERNALS & agents.keys():
                    raise ValueError("internal role present in shared project inventory")
                seen_roles, seen_skills = ROLES.keys() & agents.keys(), SKILLS & skills.keys()
                expected = (PROJECT_ROLES.keys(), SKILLS) if installed else (set(), set())
                if (seen_roles, seen_skills) == expected:
                    if installed:
                        check_roles(agents, PROJECT_ROLES)
                        assert PROJECT_ROLES.keys() <= primaries and not PROJECT_ROLES.keys() & destinations
                    print(f"Read-only project inventory: {len(seen_roles)} roles, {len(seen_skills)} skills; "
                          "both independent controls present; no internal roles or destinations.")
                    return
            time.sleep(.2)
        raise ValueError("project inventory differs from expected state")


def main():
    ensure_isolated()
    host = runpy.run_path("/host-probe.py")
    role = "adam-reviewer"
    selected = ({"providerID": "fixture", "id": "parent"},
                {"providerID": "fixture", "id": "child", "variant": "u7-effort"})

    with host["model_fixture"]() as (config, catalog_url):
        with Path(".opencode/opencode.json").open("x") as target:
            json.dump(config, target)
        with host["native_host"](catalog_url) as (proc, call):
            def discover():
                agents = {a["id"]: a for a in call("GET", "/api/agent" + QUERY)["data"]}
                if role not in agents or "operator-control" not in agents:
                    raise host["HostNotReady"]("native roles not discovered")
                return agents

            agents = host["wait_for_host"](proc, discover)
            assert agents.keys() & ROLES.keys() == {role}, "private fixture discovered another Adam role"
            check_roles(agents, {role: "subagent"})
            specs = []
            for ref in selected:
                created = call("POST", "/api/session", {"agent": role, "model": ref, "title": "Synthetic routing control",
                                                       "location": {"directory": "/workspace"}})["data"]
                sid = created["id"]
                session = call("GET", f"/api/session/{sid}")["data"]
                expected = {**ref, "variant": ref.get("variant", "default")}
                assert created["agent"] == session["agent"] == role and created["model"] == session["model"] == expected
                specs.append((sid, expected))
                for action in ACTIONS:
                    permission = call("POST", f"/api/session/{sid}/permission",
                                      {"agent": role, "action": action, "resources": ["u7-lab-control"]})
                    assert permission["data"]["effect"] == "deny", (ref, action)
                assert not call("GET", f"/api/session/{sid}/inbox")["data"]
                assert not call("GET", f"/api/session/{sid}/message")["data"]
            assert specs[0][0] != specs[1][0] and specs[0][1] != specs[1][1]
    print("Private routing replay: same Reviewer role and deny-all checks across two distinct sessions and model refs.")
    print("Empty inboxes and conversations; no tool, packet, evidence, provider completion, or inference.")


if __name__ == "__main__":
    if len(sys.argv) == 2:
        inventory({"present": True, "absent": False}[sys.argv[1]])
    else:
        main()
