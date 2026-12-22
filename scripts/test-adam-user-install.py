"""Install once and inspect the effective catalog in two projects on a network-isolated host."""

import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import subprocess
import sys
import time
from urllib.parse import urlencode


def inside():
    import pexpect

    home = Path("/fixture-home")
    assert Path.home() == home and Path.cwd() == Path("/workspace")
    assert subprocess.check_output(["/opencode", "--version"], text=True).strip() == "opencode v2.4.3"
    # Custom XDG config, no OPENCODE_CONFIG_DIR override or real profile.
    os.environ["XDG_CONFIG_HOME"] = str(home / "config")
    root = home / "config/opencode"
    root.mkdir(parents=True)
    control = {"agents": {"operator-control": {"mode": "primary", "system": "Operator only."}},
               "default_agent": "operator-control"}
    config = root / "opencode.json"
    config.write_text(json.dumps(control))
    for name in ("alpha", "beta"):
        Path(name).mkdir()
    with pexpect.spawn("/adam-ai", cwd=str(home), encoding="utf-8", dimensions=(48, 140), timeout=12) as ui:
        for text, key in (("Configure ecosystem", "1"), ("Select compatible host", "\r"),
                          ("Global (current user)", "\r"), ("Common model:", "\r"),
                          ("Installation Plan", "\r"), ("Human approval", "y"), ("Installation complete", "q")):
            ui.expect_exact(text)
            ui.send(key)
        ui.expect(pexpect.EOF)
    assert ui.exitstatus == 0 and config.read_text() == json.dumps(control)
    assert not (root / "plugins").exists() and not (root / "AGENTS.md").exists()
    host = runpy.run_path("/host.py")
    password = secrets.token_hex(16)
    auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
    for name in ("alpha", "beta"):
        project = Path.cwd() / name
        query = "?" + urlencode({"location[directory]": str(project)})
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], project,
                                      {**os.environ, "OPENCODE_PASSWORD": password}) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            deadline = time.monotonic() + 12
            while True:
                agents = {a["id"]: a for a in api("/api/agent" + query)["data"]}
                if {"adam-orchestrator", "operator-control"} <= agents.keys():
                    break
                assert time.monotonic() < deadline, sorted(agents)
                time.sleep(.1)
            assert agents["operator-control"]["system"] == "Operator only."
            adam = agents["adam-orchestrator"]
            assert adam["mode"] == "primary" and "Documentary procedures for Adam-Orchestrator" in adam["system"]
            rules = adam["permissions"]
            deny = max(i for i, rule in enumerate(rules) if rule == {"action": "*", "resource": "*", "effect": "deny"})
            allowed = [r for r in rules[deny + 1:] if r["effect"] != "deny"]
            assert all(r["action"] == "skill" and r["effect"] == "allow" for r in allowed), allowed
            ids = {r["resource"] for r in allowed}
            skills = {s["id"]: s for s in api("/api/skill" + query)["data"]}
            assert len(ids) == 7 and ids <= skills.keys()
            for sid in ids:
                assert skills[sid].get("autoinvoke") is False, (sid, sorted(skills[sid]))
            assert "adam-review-http-evidence" in {c["name"] for c in api("/api/command" + query)["data"]}
            assert not (project / ".opencode").exists()
        print(f"{name}: Adam primary, seven documentary skills, shortcut and unrelated primary verified")
    assert not (home / ".local/state/adam-ai/projects").exists()
    assert not (home / ".local/share/adam-ai").exists()


if __name__ == "__main__":
    if sys.argv[1:] == ["--inside"]:
        inside()
    elif len(sys.argv) == 3:
        runner = runpy.run_path(str(Path(__file__).with_name("test-adam-http-evidence-review.py")))
        runner["outside"](*sys.argv[1:], driver=__file__)
    else:
        sys.exit("Usage: test-adam-user-install.py OPENCODE_ELF ADAM_ELF")
