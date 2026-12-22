"""Check the new global discovery path in two locations of a disposable V2 host.

Usage: python3 -IB scripts/test-adam-user-mcp.py <OpenCode ELF> <Adam ELF> <Adam test ELF>
No inference, server connection, package downloads or reads of personal settings.
"""
import base64
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.parse
import urllib.request


def check(root, host, adam, tests):
    root = Path(root)
    fixture = root / "fixture"
    for name in ("host", "one", "two", "tmp", "runtime", "cache", "state"):
        (root / name).mkdir(mode=0o700)
    elf = root / "host/opencode"
    shutil.copyfile(host, elf)
    elf.chmod(0o700)
    home = fixture / "home"
    subprocess.run([tests, "-test.run=^TestExportUserMCPFixture$", "-test.v"],
                   env={"PATH": "/usr/bin:/bin", "HOME": str(home), "TMPDIR": str(root / "tmp"),
                        "ADAM_TEST_USER_MCP_ROOT": str(fixture), "ADAM_TEST_USER_MCP_EXE": adam},
                   check=True, timeout=15)
    cfg = home / ".config/opencode/opencode.jsonc"
    before = cfg.read_bytes()
    password = root / "password"
    password.write_text(secrets.token_urlsafe(32))
    env = {"HOME": home, "OPENCODE_TEST_HOME": home, "TMPDIR": root / "tmp", "DO_NOT_TRACK": "1",
           "PATH": "/usr/bin:/bin", "XDG_CONFIG_HOME": home / ".config",
           "XDG_DATA_HOME": home / ".local/share", "XDG_STATE_HOME": root / "state",
           "XDG_RUNTIME_DIR": root / "runtime", "XDG_CACHE_HOME": root / "cache"}
    command = ["systemd-run", "--user", "--quiet", "--pipe", "--wait", "--collect",
               "--property=RuntimeMaxSec=45s", "--property=SystemCallFilter=~connect",
               "--property=SystemCallErrorNumber=EPERM", "--working-directory="+str(root / "host"),
               "/usr/bin/env", "-i", *[f"{k}={v}" for k,v in env.items()], "/usr/bin/python3", "-Ic",
               "import errno,os,socket,sys; assert socket.socket().connect_ex(('127.0.0.1',9))==errno.EPERM; "
               "os.environ['OPENCODE_PASSWORD']=open(sys.argv[1]).read(); os.execv(sys.argv[2],sys.argv[2:])",
               str(password), str(elf), "serve", "--stdio", "--hostname", "127.0.0.1", "--port", "0"]
    proc = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
                            env={"PATH": "/usr/bin:/bin", "XDG_RUNTIME_DIR": f"/run/user/{os.getuid()}"})
    try:
        url = json.loads(proc.stdout.readline())["url"]
        assert urllib.parse.urlparse(url).hostname == "127.0.0.1"
        auth = base64.b64encode(("opencode:"+password.read_text()).encode()).decode()
        client = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        servers = {"adam_user_"+i for i in ("engram", "codegraph", "playwright")}
        for ws in (root / "one", root / "two"):
            def get(path):
                addr = url.rstrip("/")+path+"?"+urllib.parse.urlencode({"location[directory]": str(ws)})
                req = urllib.request.Request(addr, headers={"Authorization": "Basic "+auth})
                with client.open(req, timeout=10) as resp:
                    return json.load(resp)
            for delay in (0, .2, .4, .8, 1.6):
                if delay:
                    time.sleep(delay)
                result = get("/api/mcp")
                states = {s["name"]: s["status"]["status"] for s in result["data"]}
                if servers <= states.keys():
                    break
            assert result["location"]["directory"] == str(ws)
            assert states == {k:"disabled" for k in servers|{"foreign"}}, states
            profile = get("/api/config")
            [settings] = [item["info"] for item in profile if item["type"] == "document" and item["path"] == str(cfg)]
            assert settings["model"] == {"providerID":"demo","model":"keep"}
            for k in servers:
                assert settings["mcp"]["servers"][k]["command"] == [adam,"--user-mcp",k.removeprefix("adam_user_")]
                assert {"action":"tool.use","resource":k+"_*:*","effect":"deny"} in settings["policies"]
            assert not list(ws.iterdir()), "global discovery wrote project files"
            print(f"{ws.name}: three disabled user MCPs; existing model and foreign MCP preserved.")
        assert cfg.read_bytes() == before
        assert not (home / ".local/share/adam-ai/projects").exists()
    finally:
        proc.stdin.close()
        proc.wait(timeout=10)


if __name__ == "__main__":
    if Path("/etc/opencode").exists():
        sys.exit("machine-wide settings are not disposable")
    os.umask(0o077)
    with tempfile.TemporaryDirectory(prefix="adam-global-host-",dir="/tmp") as tmp:
        check(tmp, *(str(Path(arg).resolve(strict=True)) for arg in sys.argv[1:]))
