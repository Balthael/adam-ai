"""Private terminal-to-verifier channel. No listener, shared home or session."""

import json
from pathlib import Path
import socket
import subprocess
import sys


def probe(binary, request):
    helper = Path(__file__).resolve().with_name("adam-u7-host-probe.py")
    cmd = [
        "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
        "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
        "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
        "--dir", "/fixture-home", "--dir", "/workspace", "--ro-bind", binary, "/opencode",
        "--ro-bind", str(helper), "/verify.py",
        "--ro-bind", str(helper.with_name("opencode_v2_loopback.py")), "/fixture.py",
        "--chdir", "/workspace", "--setenv", "HOME", "/fixture-home",
        "--setenv", "PATH", "/usr/bin:/bin", "--setenv", "TMPDIR", "/tmp",
        "--", "/usr/bin/python3", "-IB", "/verify.py",
    ]
    out = subprocess.run(cmd, input=request, capture_output=True, timeout=35,
                         env={"PATH": "/usr/bin:/bin"})
    if out.returncode:
        # Only fixed capability diagnostics are returned. Never forward host
        # stderr, arbitrary paths, packet bytes or authentication material.
        for reason in (b"host discovery did not become ready", b"native role text mismatch",
                       b"effective rules not restricted", b"host version not verified",
                       b"session selected a different role", b"inbox readback mismatch",
                       b"unexpected conversation activity", b"packet role mismatch",
                       b"private delivery required", b"private role projection mismatch",
                       b"unsupported packet schema", b"unsupported route",
                       b"unexpected fixture provider activity", b"resource presence mismatch",
                       b"configured model unavailable", b"session model unavailable",
                       b"session selected a different model"):
            if out.stderr.rstrip().endswith(b": " + reason):
                raise ValueError(reason.decode("ascii"))
        raise ValueError("host check did not complete")
    return json.loads(out.stdout)


def supervise(binary, terminal):
    # Only the Adam UI inherits the other endpoint. Neither endpoint is ever
    # mounted in the host. No paths or command arguments arrive over the channel.
    parent, child = socket.socketpair()
    with parent, child, subprocess.Popen(terminal, stderr=child) as ui:
        child.close()
        with parent.makefile("rb") as source:
            while raw := source.readline(262145):
                if len(raw) > 262144 or not raw.endswith(b"\n"):
                    break
                tag = None
                try:
                    tag = json.loads(raw)["request"]
                    response = probe(binary, raw)
                except KeyError:
                    response = {"error": "Invalid native request"}
                except ValueError as err:
                    response = {"error": str(err)[:100]}
                except (OSError, subprocess.SubprocessError):
                    response = {"error": "Native proof unavailable"}
                try:
                    response["request"] = tag
                    parent.sendall(json.dumps(response).encode() + b"\n")
                except BrokenPipeError:
                    break
        return ui.wait()


if __name__ == "__main__":
    sys.exit(supervise(sys.argv[1], sys.argv[2:]))
