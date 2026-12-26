"""Inspect the effective Adam policy on a real, offline OpenCode host. No model replies."""
import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import shutil
import subprocess
import sys
import time
from urllib.parse import urlencode


def inside():
    import pexpect

    assert Path.home() == Path("/fixture-home") and Path.cwd() == Path("/workspace")
    assert {s.split(":")[0].strip() for s in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    print(subprocess.check_output(["/opencode", "--version"], text=True).strip())
    with pexpect.spawn("/adam-ai", cwd="/fixture-home", encoding="utf-8",
                       dimensions=(52, 145), timeout=15) as ui:
        for text, key in (("Advanced setup", "2"), ("Select compatible host", "\r"),
                          ("Global (current user)", "\r"), ("Common model:", "t")):
            ui.expect_exact(text)
            ui.send(key)
        ui.expect_exact("User MCP integrations")
        for index in range(5):
            ui.send(" ")
            ui.send("\x1b[B")
        ui.send("\r")  # Continue, below the five servers.
        for text, key in (("Installation Plan", "\r"), ("Human approval", "y"), ("Installation complete", "q")):
            ui.expect_exact(text)
            ui.send(key)
        ui.expect(pexpect.EOF)
    assert ui.exitstatus == 0
    lab = Path("lab")
    lab.mkdir()
    shutil.copyfile("/case/audit_event.py", lab / "audit_event.py")
    shutil.copyfile("/case/lab-policy.json", lab / "opencode.json")
    other = Path("unrelated")
    other.mkdir()
    host = runpy.run_path("/host.py")
    pw = secrets.token_hex(16)
    auth = "Basic " + base64.b64encode(("opencode:" + pw).encode()).decode()
    deny = {"action": "*", "resource": "*", "effect": "deny"}
    lab_rules = json.loads(Path("/case/lab-policy.json").read_text())["agents"]["adam-orchestrator"]["permissions"]
    for directory in (lab, other):
        directory = directory.resolve()
        query = "?" + urlencode({"location[directory]": str(directory)})
        paths = [p + query for p in ("/api/agent", "/api/skill")]
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], directory,
                                       {**os.environ, "OPENCODE_PASSWORD": pw}) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth, set(paths))
            deadline = time.monotonic() + 12
            while True:
                agents = {a["id"]: a for a in api(paths[0])["data"]}
                agent = agents.get("adam-orchestrator", {})
                if "one grouped question" in agent.get("system", ""):
                    break
                if time.monotonic() >= deadline:
                    raise RuntimeError("installed Adam contract not loaded: " + str(sorted(agents)))
                time.sleep(.1)
            assert agent["mode"] == "primary" and "one grouped question" in agent["system"]
            rules = agent["permissions"]
            last_deny = max(i for i, rule in enumerate(rules) if rule == deny)
            browser_denials = [{"action": "browser", "resource": "*", "effect": "deny"},
                               {"action": "skill", "resource": "browser", "effect": "deny"}]
            active = [r for r in rules[last_deny + 1:] if r not in browser_denials]
            skills = {s["id"] for s in api(paths[1])["data"]}
            assert all(r["resource"] in skills for r in active if r["action"] == "skill")
            if directory.name == "lab":
                assert active == lab_rules[1:], active
            else:
                assert len(active) == 7 and all(r["action"] == "skill" for r in active), active
            print(directory.name, "effective non-skill exceptions:", [r for r in active if r["action"] != "skill"])
    print("Real host policy verified. No inference, read call, or report was produced.")


if __name__ == "__main__":
    if sys.argv[1:] == ["--inside"]:
        inside()
    elif len(sys.argv) == 3:
        os.umask(0o077)
        scripts = Path(__file__).resolve().parent
        args = ["bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
                "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin",
                "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
                "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/fixture-home",
                "--dir", "/workspace", "--chdir", "/workspace", "--setenv", "HOME", "/fixture-home",
                "--setenv", "PATH", "/bin:/usr/bin", "--setenv", "LANG", "C.UTF-8", "--setenv", "TERM", "xterm"]
        for source, target in [(sys.argv[1], "/opencode"), (sys.argv[2], "/adam-ai"),
                               (scripts / "test-opencode-v2-host.py", "/host.py"),
                               (scripts.parent / "labs/defensive-review", "/case"), (__file__, "/probe.py")]:
            args += ["--ro-bind", str(Path(source).resolve(strict=True)), target]
        subprocess.run(args + ["/usr/bin/python3", "-IB", "/probe.py", "--inside"], check=True, timeout=90)
    else:
        sys.exit("Usage: test-adam-defensive-review.py OPENCODE_ELF ADAM_ELF")
