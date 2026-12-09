"""Capture the released OpenCode selector with VTE on a private Xvfb display."""

import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import time


HERE = Path(__file__).resolve().parent


def inside(use_installed):
    probe = runpy.run_path("/verify.py")
    assert Path.cwd() == Path("/workspace") and os.environ["HOME"] == "/fixture-home"
    assert {line.split(":")[0].strip() for line in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
    assert subprocess.check_output(["/opencode", "--version"], text=True).strip() == "opencode v2.4.3"
    if use_installed:
        # Do not select a subset of installed agents: that could hide an
        # accidentally published private role. Work on a disposable copy.
        src = Path("/installed")
        assert all(not p.is_symlink() and (p.is_dir() or p.is_file()) for p in src.rglob("*"))
        shutil.copytree(src, ".opencode")
    agents = Path(".opencode/agents")
    agents.mkdir(parents=True, exist_ok=True)

    def definition(id, mode):
        return (f'---\ndescription: "Selector control: {id}"\nmode: {mode}\n'
                'permissions: [{"action":"*","resource":"*","effect":"deny"}]\n---\nFixture only.\n')

    if not use_installed:
        (agents / "adam-orchestrator.md").write_text(definition("adam-orchestrator", "primary"))
        (agents / "operator-control.md").write_text(definition("operator-control", "primary"))
    else:
        assert (agents / "adam-orchestrator.md").is_file() and (agents / "operator-control.md").is_file()
        assert not any((agents / f"{id}.md").exists() for id in ("adam-analyst", "adam-reviewer"))
    with probe["model_fixture"]() as (config, url):
        config_file = Path(".opencode/opencode.json")
        control = json.loads(config_file.read_text()) if use_installed else {"default_agent": "operator-control"}
        assert control == {"default_agent": "operator-control"}, "fixture default changed"
        config_file.write_text(json.dumps({**config, **control}))
        return subprocess.call(["/opencode", "--standalone"], env={**os.environ, "MODELS_DEV_API_URL": url})


def launch(binary, installed):
    cmd = ["/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--clearenv",
           "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
           "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
           "--dir", "/fixture-home", "--dir", "/workspace", "--ro-bind", str(binary), "/opencode",
           "--ro-bind", str(HERE / "adam-u7-host-probe.py"), "/verify.py",
           "--ro-bind", str(HERE / "opencode_v2_loopback.py"), "/fixture.py",
           "--ro-bind", str(Path(__file__).resolve()), "/selector.py",
           "--chdir", "/workspace", "--setenv", "HOME", "/fixture-home",
           "--setenv", "PATH", "/usr/bin:/bin", "--setenv", "TERM", "xterm-256color",
           "--setenv", "LANG", "C.UTF-8"]
    if installed is not None:
        assert installed.name == ".opencode" and installed.is_dir() and not installed.is_symlink()
        cmd += ["--ro-bind", str(installed), "/installed"]
    return cmd + ["--", "/usr/bin/python3", "-IB", "/selector.py", "--inside",
                  "installed" if installed else "synthetic"]


def capture(binary, output, installed):
    import gi

    gi.require_version("Gdk", "3.0")
    gi.require_version("Gtk", "3.0")
    gi.require_version("Vte", "2.91")
    from gi.repository import Gdk, GLib, Gtk, Pango, Vte

    pump = runpy.run_path(str(HERE / "test-adam-review-pty.py"))["pump"]
    assert os.environ.get("DISPLAY", "").startswith(":") and os.environ.get("XAUTHORITY"), "use private xvfb-run"
    window, term = Gtk.Window(), Vte.Terminal()
    term.set_scrollback_lines(0)
    term.set_font(Pango.FontDescription("DejaVu Sans Mono 10"))
    term.set_size(106, 36)
    window.add(term)
    window.show_all()
    terminal_env = ["PATH=/usr/bin:/bin", "LANG=C.UTF-8", "TERM=xterm-256color"]
    term.spawn_sync(Vte.PtyFlags.DEFAULT, str(HERE), launch(binary, installed), terminal_env,
                    GLib.SpawnFlags.DEFAULT, None, None, None)

    def screen():
        return (term.get_text_format(Vte.Format.TEXT) or "").rstrip()

    def wait(predicate, message):
        deadline = time.monotonic() + 15
        while not predicate(screen()) and time.monotonic() < deadline:
            pump(.05)
        assert predicate(screen()), message + "\n" + screen()

    def send(text):
        term.feed_child(text.encode())
        pump(.15)

    try:
        wait(lambda frame: "operator-control" in frame.lower(), "OpenCode did not show the configured non-Adam default")
        send("\x10")
        wait(lambda frame: "Search" in frame, "OpenCode command palette did not open")
        send("agent")
        wait(lambda frame: "Switch agent" in frame, "OpenCode command palette has no Switch agent entry")
        send("\r")
        wait(lambda frame: "Search agents" in frame and "adam-orchestrator" in frame.lower() and "operator-control" in frame.lower(),
             "OpenCode did not show both primary choices in the selector")
        rendered = screen()
        assert not any(id in rendered.lower() for id in ("adam-analyst", "adam-reviewer")), rendered
        output.mkdir(exist_ok=True)
        surface = window.get_window()
        frame = Gdk.pixbuf_get_from_window(surface, 0, 0, surface.get_width(), surface.get_height())
        assert frame and frame.savev(str(output / "opencode-agent-selector.png"), "png", [], [])
        (output / "opencode-agent-selector.txt").write_text(rendered + "\n")
        send("adam-orchestrator")
        wait(lambda value: value.count("adam-orchestrator") >= 2 and "Operator-Control" in value, "agent filter failed")
        send("\r")
        wait(lambda value: "Search agents" not in value and "Adam-Orchestrator" in value,
             "OpenCode did not select Adam Orchestrator")
        print("Captured the released OpenCode agent selector from " + ("installed" if installed else "synthetic") + " definitions.")
        print("The independent operator default and Adam Orchestrator are selectable; Adam subagents are absent.")
    finally:
        window.destroy()
        pump(.1)


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--inside":
        sys.exit(inside(sys.argv[2] == "installed"))
    if len(sys.argv) not in (3, 4):
        sys.exit("Usage: xvfb-run -a python3 -IB test-adam-u7-selector.py ELF OUTPUT_DIR [LAB/.opencode]")
    capture(Path(sys.argv[1]).resolve(strict=True), Path(sys.argv[2]).resolve(),
            Path(sys.argv[3]).absolute() if len(sys.argv) == 4 else None)
