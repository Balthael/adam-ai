"""Exercise the real launcher, isolated VTE and native OpenCode without inference."""

import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile

import gi

gi.require_version("Gdk", "3.0")
from gi.repository import Gdk

scripts = Path(__file__).resolve().parent
support = runpy.run_path(str(scripts / "test-adam-review-pty.py"))
ReviewPTY, pump = support["ReviewPTY"], support["pump"]


def exercise(binary, host, images, tmp):
    env = ["PATH=/usr/bin:/bin", "TERM=xterm-256color", "LANG=C.UTF-8", f"HOME={tmp}/home",
           f"TMPDIR={tmp}", f"ADAM_AI_U7_HOST={host}"]
    argv = ["/bin/sh", str(scripts / "adam-u7-lab.sh"), str(binary)]
    ui = ReviewPTY(binary, tmp, launcher=(argv, env))
    lab, = tmp.glob("adam-u7.*")
    work = lab / "workspace"
    sentinel = work / "operator-note.txt"
    sentinel.write_text("unmanaged synthetic note\n")
    sample = work / "sample.txt"
    before = hashlib.sha256(sample.read_bytes()).hexdigest()
    oc = work / ".opencode"
    # Create each ancestor explicitly: mkdir(parents=True) applies mode only
    # to the leaf. A group-writable fixture must not pass the installer's guard.
    for directory in (oc, oc / "agents", oc / "skills"):
        directory.mkdir(mode=0o700, exist_ok=True)
    controls = [oc / "skills/operator-control/SKILL.md", oc / "agents/operator-control.md"]
    for c in controls:
        c.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        # A visible control in BOTH categories makes absence from the native
        # destination list meaningful without invoking any agent.
        mode = ('mode: all\npermissions: [{"action":"*","resource":"*","effect":"deny"}]\n'
                if c.name == "operator-control.md" else "")
        c.write_text("---\nname: operator-control\ndescription: \"Synthetic control\"\n" + mode + "---\nNot managed.")
    control_config = oc / "opencode.json"
    control_config.write_text(json.dumps({"default_agent": "operator-control"}))
    controls.append(control_config)
    control_bytes = [c.read_bytes() for c in controls]
    internal = ("adam-analyst", "adam-reviewer")
    private_files = [lab / "home/.local/state/adam-ai" / (name + ".md") for name in internal]
    namespace = ["/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
                 "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
                 "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
                 "--dir", "/home/replay", "--dir", "/workspace", "--ro-bind", str(host), "/opencode",
                 "--ro-bind", str(scripts / "test-opencode-v2-host.py"), "/client.py",
                 "--ro-bind", str(scripts / "test-adam-u7-exchange.py"), "/test.py",
                 "--setenv", "HOME", "/home/replay", "--setenv", "PATH", "/usr/bin:/bin", "--chdir", "/workspace"]

    def inventory(phase):
        subprocess.run(namespace + ["--ro-bind", str(oc), "/workspace/.opencode", "--",
                                    "/usr/bin/python3", "-IB", "/test.py", phase], check=True, timeout=35)

    def capture(name):
        window = ui.window.get_window()
        frame = Gdk.pixbuf_get_from_window(window, 0, 0, window.get_width(), window.get_height())
        assert frame and frame.savev(str(images / (name + ".png")), "png", [], [])

    def step(keys, expected, timeout=42):
        ui.send(keys)
        ui.wait(expected, timeout=timeout)

    try:
        inventory("absent")
        step("1", "Select installation destination")
        step("\r", "Adam-AI Core")
        ui.wait("Common model: Host default")
        assert "Select component" not in ui.screen()
        capture("01-start-setup")
        step("m", "Model configuration")
        step("j\r", "Start setup  /  Adam-AI Core")
        assert "Common model: Host default" not in ui.screen(), ui.screen()
        step("p", "Phase preferences")
        step("jj\r", "Model configuration  /  Enumeration")
        ui.send("jj")
        capture("02-model-configuration")
        step("\r", "Phase preferences")
        assert "Enumeration  /  Inherit common" not in ui.screen(), ui.screen()
        capture("03-phase-preferences")
        step("\x1b", "Phase overrides: 1")
        step("\r", "Installation Plan")
        ui.wait("Enumeration:")
        capture("04-installation-plan")
        step("\r", "Press Y")
        assert not (oc / "agents/adam-orchestrator.md").exists()
        assert not any(p.exists() for p in private_files)
        step("y", "Installation complete")
        inventory("present")
        assert all(p.is_file() and "\nmode: subagent\n" in p.read_text() for p in private_files)
        assert all(not (oc / "agents" / (name + ".md")).exists() for name in internal)
        assert [c.read_bytes() for c in controls] == control_bytes
        # Export this exact synthetic project for the separate real host selector test.
        shutil.copytree(oc, images.parent / "selector-project" / ".opencode")
        step("h", "Native verification", timeout=100)
        ui.wait("adam-reviewer")
        ui.wait("Verified private/local, not loaded in the isolated host.")
        capture("05-native-verification")
        step("\r", "Start setup")
        ui.send("7cr", "A Approve & save")
        ui.send("a", "Engagement saved")
        ui.send("vi", "Import artifact")
        ui.send("r", "Y Import copy")
        ui.send("y", "Intact")
        ui.send("m", "No matching reference registered")
        ui.send("s", "Reference recovered and matched")
        ui.send("\x1b", "Evidence status")
        for role in ("r", "a"):  # Reviewer must work without an Analyst summary.
            step(role, "Y Deliver without running")
            if role == "r":
                capture("06-reviewer-selected-evidence")
                ui.send("\x1b", "Evidence status")
                step(role, "Y Deliver without running")
            ui.send("y")
            ui.wait("verified in the native inbox", timeout=80)
            capture("07-reviewer-inbox" if role == "r" else "08-analyst-inbox")
            ui.send("\x1b", "Evidence status")
        for screen in ("Evidence", "Review engagement", "Saved engagements", "Start setup"):
            ui.send("\x1b", screen)
        step("6", "Manage installation  /  Adam-AI Core")
        step("r", "Removal Plan")
        step("\r", "Press Y")
        step("y", "Removal complete")
        capture("09-core-withdrawn")
        step("\r", "Start setup")
        assert sentinel.read_text() == "unmanaged synthetic note\n"
        assert hashlib.sha256(sample.read_bytes()).hexdigest() == before
        assert {p for p in oc.rglob("*") if p.is_file()} == set(controls)
        assert [c.read_bytes() for c in controls] == control_bytes
        assert not any(p.exists() for p in private_files)
        inventory("absent")
        ui.send("7\r", "Review engagement")
        ui.send("v\r", "Intact")
        ui.send("m", "Reference recovered and matched")
        print("Only Orchestrator and four skills appeared in the shared inventory; two private role files were withdrawn.")
        print("The foreign agent, skill and default_agent configuration stayed byte-identical.")
        print("Common model and Enumeration override selected from host catalog. Reviewer then Analyst: same U6 input, no resume.")
        print("Engagement, intact copy, source, foreign file and isolated Engram reference preserved.")
    finally:
        ui.send("q")
        ui.window.destroy()
        pump(.08)


if __name__ == "__main__":
    if len(sys.argv) != 4 or not os.environ.get("DISPLAY"):
        raise SystemExit("Use a private Xvfb display: <script> <Adam ELF> <OpenCode ELF> <screenshots dir>")
    with tempfile.TemporaryDirectory(prefix="u7-vte-", dir="/tmp") as d:
        exercise(*(Path(s).resolve(strict=True) for s in sys.argv[1:]), Path(d))
