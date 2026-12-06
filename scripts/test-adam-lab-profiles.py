"""Linux integration check: real launchers, PTYs, isolated runtime and file syscalls."""

import fcntl
import os
from pathlib import Path
import pty
import re
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time


def exercise(profile, binary, root):
    root.mkdir(mode=0o700)
    home = root / "outside-home"
    home.mkdir(mode=0o700)
    (home / "sentinel").write_bytes(b"synthetic")
    script = Path(__file__).resolve().with_name(f"adam-{profile}-lab.sh")
    trace = root / "syscalls"
    env = {
        "PATH": "/usr/bin:/bin", "TERM": "xterm-256color", "TMPDIR": str(root),
        "HOME": str(home), "XDG_STATE_HOME": str(home), "XDG_CONFIG_HOME": str(home),
        "OPENCODE_CONFIG_DIR": str(home), "ADAM_AI_LAB": str(home),
        "ADAM_AI_U4_LAB": "1" if profile == "u3" else "0",
        "ADAM_AI_U5_LAB": "0" if profile == "u5" else "1",
    }
    master, slave = pty.openpty()
    try:
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 48, 100, 0, 0))
        proc = subprocess.Popen(
            ["strace", "-f", "-qq", "-e", "trace=%file", "-o", str(trace),
             "sh", str(script), str(binary)],
            stdin=slave, stdout=slave, stderr=slave, env=env, cwd=root,
        )
        def expect(text):
            buf = bytearray()
            end = time.monotonic() + 10
            while time.monotonic() < end and proc.poll() is None:
                if select.select([master], [], [], 0.2)[0]:
                    buf.extend(os.read(master, 65536))
                    if text.encode() in buf:
                        return
            raise AssertionError(f"{profile}: missing {text!r}: {buf[-400:]!r}")

        try:
            if profile == "u3":
                expect("7. Quit")
                os.write(master, b"6")
                expect("Manage installation")
                os.write(master, b"\x1b")
                expect("Start setup")
                os.write(master, b"7")
            else:
                expect("7. Engagements")
                for key, text in [(b"7", "No saved engagements"), (b"c", "Create engagement"),
                                  (b"r", "Review before saving"), (b"y", "Engagement saved")]:
                    os.write(master, key)
                    expect(text)
                os.write(master, b"p")
                if profile == "u5":
                    expect("No request in this session")
                    os.write(master, b"c")
                    expect("Create card request")
                    os.write(master, b"r")
                    expect("This engagement is still a draft")
                else:
                    os.write(master, b"d")
                    expect("Scope and rules")  # P did not expose U5 in U4.
                os.write(master, b"q")
            if proc.wait(timeout=8) != 0:
                raise AssertionError("launcher did not exit successfully")
        finally:
            if proc.poll() is None:
                os.write(master, b"\x03q")
                proc.wait(timeout=10)
    finally:
        os.close(master)
        os.close(slave)
    data = trace.read_bytes()
    accessed = bool(re.search(rb'"(?:[^"\n]*/)?engagements(?:/[^"\n]*)?"', data))
    assert accessed == (profile != "u3"), (profile, accessed)
    assert b'execve("/adam"' in data
    assert os.fsencode(home) not in data, "launcher accessed the synthetic outside HOME"
    assert list(home.iterdir()) == [home / "sentinel"] and (home / "sentinel").read_bytes() == b"synthetic"
    print(f"{profile}: real PTY and contaminated environment; engagement path access={accessed}")


if __name__ == "__main__":
    binary = Path(sys.argv[1]).resolve(strict=True)
    with tempfile.TemporaryDirectory(prefix="adam-profile-test.", dir="/tmp") as scratch:
        for profile in ("u3", "u4", "u5"):
            exercise(profile, binary, Path(scratch) / profile)
