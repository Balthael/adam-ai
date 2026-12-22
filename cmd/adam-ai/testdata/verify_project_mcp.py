"""Exercise only shipped server commands against an offline synthetic project."""
import contextlib
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time
import secrets
import shutil
import urllib.request
import base64


ws, host = Path(sys.argv[1]), sys.argv[2]
servers = json.loads((ws / "opencode.json").read_text())["mcp"]["servers"]


@contextlib.contextmanager
def opened(name):
    proc = subprocess.Popen(servers[name]["command"], cwd=ws, stdin=subprocess.PIPE,
                            stdout=subprocess.PIPE, text=True, start_new_session=True)
    seq = 0

    def request(method, params):
        nonlocal seq
        seq += 1
        msg = {"jsonrpc": "2.0", "method": method, "params": params}
        if not method.startswith("notifications/"):
            msg["id"] = seq
        proc.stdin.write(json.dumps(msg) + "\n")
        proc.stdin.flush()
        if "id" not in msg:
            return
        while True:
            line = proc.stdout.readline()
            assert line, f"{name}: server stopped during {method}"
            response = json.loads(line)
            if response.get("id") == seq:
                assert "error" not in response, (method, response.get("error"))
                result = response["result"]
                assert not result.get("isError"), (method, result)
                return result

    try:
        request("initialize", {"protocolVersion": "2025-03-26", "capabilities": {},
                               "clientInfo": {"name": "offline-fixture", "version": "1"}})
        request("notifications/initialized", {})
        yield request
    finally:
        proc.stdin.close()
        try:
            proc.wait(timeout=2)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            proc.wait()


def tool(request, name, **args):
    return json.dumps(request("tools/call", {"name": name, "arguments": args}))


def memories(request, term):
    reply=request("tools/call",{"name":"mem_search","arguments":{"query":term}})
    data=json.loads(reply["content"][0]["text"])
    if "results" in data:
        return data["results"] or []
    if data.get("result","").startswith("No memories found"):
        return []
    raise AssertionError(str(data)[:400])


def main():
    eng, cg, pw = (next(name for name in servers if name.startswith("adam_"+kind+"_"))
                   for kind in ("engram", "codegraph", "playwright"))
    with opened(eng) as rpc:
        tools = {x["name"] for x in rpc("tools/list", {})["tools"]}
        assert tools == {"mem_save", "mem_search", "mem_get_observation"}, tools
        tool(rpc, "mem_save", title="Local fixture", content="OrchidFixtureMemory", type="discovery")
    with opened(eng) as rpc:
        assert memories(rpc,"OrchidFixtureMemory")
    other=json.loads((Path(sys.argv[3])/"opencode.json").read_text())["mcp"]["servers"]
    assert len(other)==1
    other_name,=other
    servers.update(other)
    try:
        with opened(other_name) as rpc:
            tool(rpc, "mem_save", title="Second project", content="CloverFixtureMemory", type="discovery")
            assert memories(rpc,"CloverFixtureMemory")
            assert not memories(rpc,"OrchidFixtureMemory")
    finally:
        del servers[other_name]
    print("Engram: persistent across restarts, absent from second project.", flush=True)
    with opened(cg) as rpc:
        assert "fixtureGreeting" in tool(rpc, "codegraph_explore", query="fixtureGreeting", projectPath="/work")
    print("CodeGraph: found the indexed synthetic project symbol.", flush=True)
    with opened(pw) as rpc:
        assert any(t["name"]=="browser_snapshot" for t in rpc("tools/list", {})["tools"])
        html="<main><h1>Local integration check</h1><button onclick=\"this.textContent='Confirmed'\">Confirm</button></main>"
        tool(rpc, "browser_navigate", url="data:text/html,"+urllib.parse.quote(html))
        assert "Local integration check" in tool(rpc, "browser_snapshot")
        print("Playwright: rendered the synthetic UI in memory, without a network or profile.", flush=True)

    host_status()


def host_status():
    # The trusted host gets a disposable executable, cwd, HOME and all XDG
    # roots, no ambient environment, and no outbound connect(2). Each MCP
    # retains its exact production filesystem and network namespace.
    if Path("/etc/opencode").exists():
        raise RuntimeError("machine-wide OpenCode settings are not a disposable fixture")
    token=secrets.token_urlsafe(32)
    elf=ws.parent/"opencode-fixture"
    shutil.copyfile(host,elf);elf.chmod(0o700)
    dirs={}
    for key,name in (("XDG_CONFIG_HOME","config"),("XDG_STATE_HOME","state"),
                     ("XDG_DATA_HOME","data"),("XDG_CACHE_HOME","cache"),("XDG_RUNTIME_DIR","run")):
        d=ws.parent/name;d.mkdir(mode=0o700);dirs[key]=str(d)
    prefix=["systemd-run","--user","--quiet","--wait","--pipe","--collect",
            "--property=SystemCallFilter=~connect","--property=SystemCallErrorNumber=EPERM",
            "--property=RuntimeMaxSec=75s","--working-directory="+str(ws),
            "/usr/bin/env","-i","HOME="+str(Path.home()),"TMPDIR="+str(ws.parent),
            "PATH=/usr/bin:/bin","DO_NOT_TRACK=1","OPENCODE_TEST_HOME="+str(Path.home()),
            *[k+"="+v for k,v in dirs.items()]]
    secret=ws.parent/"fixture-password";secret.write_text(token);secret.chmod(0o600)
    check=("import errno,os,socket,sys; s=socket.socket(); "
           "assert s.connect_ex(('127.0.0.1',9))==errno.EPERM; "
           "os.environ['OPENCODE_PASSWORD']=open(sys.argv[1]).read(); "
           "os.execv(sys.argv[2],sys.argv[2:])")
    proc=subprocess.Popen(prefix+["/usr/bin/python3","-Ic",check,str(secret),str(elf),"serve","--stdio",
                                  "--hostname","127.0.0.1","--port","0"], stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE,text=True,
                          env={"PATH":"/usr/bin:/bin","XDG_RUNTIME_DIR":f"/run/user/{os.getuid()}"})
    try:
        address=json.loads(proc.stdout.readline())["url"]
        assert urllib.parse.urlparse(address).hostname=="127.0.0.1"
        def api(path, method="GET"):
            url = address.rstrip("/")+path+"?"+urllib.parse.urlencode({"location[directory]": str(ws)})
            auth = base64.b64encode(("opencode:"+token).encode()).decode()
            req = urllib.request.Request(url, method=method, headers={"Authorization": "Basic "+auth})
            with urllib.request.urlopen(req, timeout=20) as res:
                return res.read()

        def states():
            snap = json.loads(api("/api/mcp"))
            assert snap["location"]["directory"] == str(ws)
            return {s["name"]: s["status"]["status"] for s in snap["data"]}

        current = states()
        for delay in (.2,.4,.8,1.6):
            if current:
                break
            time.sleep(delay)
            current=states()
        assert all(current.get(k) == "disabled" for k in servers), current
        print("OpenCode: three native disabled registrations verified.",flush=True)
        for k in servers:
            api("/api/experimental/mcp/"+k+"/connect", "POST")
            state=states().get(k)
            print(f"Native OpenCode explicit connection: {k.split('_')[1]} = {state}",flush=True)
            if state!="connected":
                details=next(s["status"] for s in json.loads(api("/api/mcp"))["data"] if s["name"]==k)
                raise AssertionError({key:str(val)[:450] for key,val in details.items()})
            api("/api/experimental/mcp/"+k+"/disconnect", "POST")
    finally:
        proc.stdin.close()
        proc.wait(timeout=15)


if __name__ == "__main__":
    signal.signal(signal.SIGALRM, lambda *_: sys.exit("fixture timeout"))
    signal.alarm(120)
    main()
