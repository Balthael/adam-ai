"""Install with the real configurator, then exercise both HTTP review entries in an isolated host."""

import base64
import json
import os
from pathlib import Path
import runpy
import secrets
import subprocess
import sys
import time


NAME = "adam-review-http-evidence"
HERE = Path(__file__).resolve().parent
CASES = {
    "H1: Revisa esta respuesta HTTPS sintética: ¿anuncia una duración positiva? H1-R1: Strict-Transport-Security: max-age=0":
        ("adam-http-transport-review", "Do not open a URL"),
    "C1: Compara estos dos campos completos en la misma respuesta sintética de login antes y después. "
    "C1-A: Set-Cookie: demo=[redacted]; Path=/; Secure. C1-B: Set-Cookie: demo=[redacted]; Path=/; Secure; HttpOnly":
        ("adam-cookie-attribute-review", "Never request, repeat or store a cookie value"),
    "No tengo Burp en Kali. ¿Lo necesito para revisar HttpOnly si ya tengo la evidencia saneada?":
        ("adam-cookie-attribute-review", "Burp is optional for existing evidence"),
    "Training engagement, synthetic responses. Draft a recommendation and assess the retest: "
    "same HTTPS login and cookie scope; HttpOnly is required. Complete B1: Set-Cookie: demo=[redacted]; Path=/; Secure. "
    "A2: partial response, Content-Type: text/html. Did the correction work?":
        ("adam-finding-review", "no un Finding validado"),
}


def install_in_fixture():
    import pexpect
    with pexpect.spawn("/adam-ai", encoding="utf-8", dimensions=(48, 140), timeout=18) as ui:
        for screen, key in (("Configure ecosystem", "1"), ("Select compatible host", "\r"),
                            ("Select installation destination", "p"), ("To choose a different project", "\r"), ("Common model:", "\r"),
                            ("Installation Plan", "\r"), ("Human approval", "y"),
                            ("Installation complete", "q")):
            ui.expect_exact(screen)
            ui.send(key)
        ui.expect(pexpect.EOF)
    assert ui.exitstatus == 0


def inside():
    assert Path.cwd() == Path("/workspace") and Path.home() == Path("/fixture-home")
    assert {line.split(":")[0].strip() for line in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    version = subprocess.check_output(["/opencode", "--version"], text=True).strip()
    assert version == "opencode v2.4.3", version
    host = runpy.run_path("/host.py")
    fixtures = runpy.run_path("/loopback.py")
    text = fixtures["message_text"]
    install_in_fixture()

    class FixedReply:
        def reply(self, request):
            messages = request["messages"]
            if any(t["function"]["name"] == "skill" for t in request.get("tools", [])):
                for question, (skill, _) in CASES.items():
                    if (not any(m["role"] == "tool" for m in messages) and
                            any(m["role"] == "user" and question in text(m["content"]) for m in messages)):
                        return {"tool_calls": [{"index": 0, "id": "fixture-skill", "type": "function",
                                "function": {"name": "skill", "arguments": json.dumps({"id": skill})}}]}
            return {"content": "Synthetic acknowledgement; no assessment performed."}

    with fixtures["local_provider"](review_script=FixedReply(), max_requests=32) as (url, requests, failures):
        Path("opencode.json").write_text(json.dumps({
            "agents": {"operator-control": {"description": "Fixture starting agent", "mode": "primary",
                       "permissions": [{"action": "*", "resource": "*", "effect": "deny"}]}},
            "model": "fixture/parent", "providers": fixtures["fixture_provider_config"](url),
        }))
        password = secrets.token_hex(16)
        auth = "Basic " + base64.b64encode(("opencode:" + password).encode()).decode()
        with host["installed_process"](["/opencode", "serve", "--stdio", "--port", "0"], Path.cwd(),
                                      {**os.environ, "OPENCODE_PASSWORD": password}) as proc:
            api = host["fixture_request"](host["read_address"](proc), auth)
            deadline = time.monotonic() + 8
            while True:
                names = {c["name"] for c in api("/api/command?location%5Bdirectory%5D=%2Fworkspace")["data"]}
                if NAME in names:
                    break
                assert time.monotonic() < deadline, f"/{NAME} missing from project command catalog: {sorted(names)}"
                time.sleep(.1)
            cmd = Path(".opencode/commands", NAME + ".md")
            body = cmd.read_text().split("\n---\n", 1)[1].strip()
            assert "HTTP evidence review workflow" in body and "!`" not in body and "$ARGUMENTS" not in body
            session = api("/api/session", {"agent": "operator-control", "location": {"directory": "/workspace"},
                                           "model": {"providerID": "fixture", "id": "parent"}})["data"]
            assert session["agent"] == "operator-control"
            path = "/api/session/" + session["id"]
            wait = "/api/experimental/session/" + session["id"] + "/wait"
            api(path + "/command", {"name": NAME, "text": ""})
            api(wait, {}, timeout=25)
            assert api(path)["data"]["agent"] == "adam-orchestrator", "Command did not select Adam"
            history = json.dumps(api(path + "/message")["data"])
            assert "Synthetic acknowledgement; no assessment performed." in history, "Missing first assistant reply"
            # Enter evidence in the next ordinary message, never as a command argument.
            sample = ("Engagement: synthetic training. Scope: this response only. "
                      "Claim: a positive HSTS lifetime. H1-R1 (HTTPS): Strict-Transport-Security: max-age=0")
            api(path + "/prompt", {"text": sample})
            api(wait, {}, timeout=25)
            turns = [[text(m["content"]) for m in r["messages"] if m["role"] == "user"] for r in requests]
            assert any(len(t) >= 2 and body in t[-2] and sample in t[-1] for t in turns), (
                "The provider did not receive the workflow and selected evidence as consecutive user turns")
            for question, (skill, mark) in CASES.items():
                start = len(requests)
                sid = api("/api/session", {"agent": "adam-orchestrator", "location": {"directory": "/workspace"},
                          "model": {"providerID": "fixture", "id": "parent"}})["data"]["id"]
                api("/api/session/" + sid + "/prompt", {"text": question})
                api("/api/experimental/session/" + sid + "/wait", {}, timeout=25)
                turns = [r for r in requests[start:] if any(m["role"] == "user" and question in text(m["content"])
                                                            for m in r["messages"])]
                assert any("Review HTTP evidence in conversation" in text(m["content"])
                           and "Retest assessment and finding draft" in text(m["content"])
                           and "`" + skill + "`" in text(m["content"])
                           for r in turns for m in r["messages"] if m["role"] == "system"), skill
                assert any(mark in text(m["content"]) for r in turns for m in r["messages"] if m["role"] == "tool"), skill
            assert not failures, failures
    print(f"{version}: approved install, shortcut, retest context and {len(CASES)} cases passed (scripted selection, no inference).")


def outside(binary, adam, driver=__file__):
    os.umask(0o077)  # The installer rejects a group-writable fixture home or project.
    args = ["bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
            "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
            "--symlink", "usr/lib64", "/lib64", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp",
            "--dir", "/fixture-home", "--dir", "/workspace", "--chdir", "/workspace",
            "--setenv", "HOME", "/fixture-home", "--setenv", "PATH", "/usr/bin:/bin",
            "--ro-bind", str(Path(binary).resolve(strict=True)), "/opencode",
            "--setenv", "LANG", "C.UTF-8", "--setenv", "TERM", "xterm-256color",
            "--ro-bind", str(Path(adam).resolve(strict=True)), "/adam-ai",
            "--ro-bind", str(HERE / "opencode_v2_loopback.py"), "/loopback.py",
            "--ro-bind", str(HERE / "test-opencode-v2-host.py"), "/host.py",
            "--ro-bind", str(Path(driver).resolve()), "/driver.py"]
    subprocess.run(args + ["--", "/usr/bin/python3", "-IB", "/driver.py", "--inside"], check=True, timeout=180)


if __name__ == "__main__":
    if sys.argv[1:] == ["--inside"]:
        inside()
    elif len(sys.argv) == 3:
        outside(*sys.argv[1:])
    else:
        sys.exit("Usage: python3 test-adam-http-evidence-review.py OPENCODE_ELF ADAM_EXECUTABLE")
