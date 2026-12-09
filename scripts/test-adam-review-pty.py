"""Run with the existing Linux VTE capture lab: xvfb-run -a /usr/bin/python3 -IB <script> <binary>."""

import json
import os
from pathlib import Path
import sys
import tempfile
import time

import gi

gi.require_version("Gtk", "3.0")
gi.require_version("Vte", "2.91")
from gi.repository import GLib, Gtk, Pango, Vte


def pump(seconds):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        while Gtk.events_pending():
            Gtk.main_iteration_do(False)
        time.sleep(0.004)


class ReviewPTY:
    def __init__(self, binary, lab, *, cards=False, evidence=False, reopen=False, launcher=None):
        home, work = lab / "home", lab / "workspace"
        home.mkdir(mode=0o700, exist_ok=reopen)
        work.mkdir(mode=0o700, exist_ok=reopen)
        self.records = home / "state/adam-ai/engagements"
        self.window, self.term = Gtk.Window(), Vte.Terminal()
        self.term.set_scrollback_lines(0)
        self.term.set_font(Pango.FontDescription("DejaVu Sans Mono 10"))
        self.term.set_size(96, 48)
        self.window.add(self.term)
        self.window.show_all()
        env = [f"HOME={home}", f"XDG_STATE_HOME={home}/state", f"ADAM_AI_LAB={lab}",
               "ADAM_AI_U4_LAB=1", "TERM=xterm-256color", "LANG=C.UTF-8", "PATH=/none"]
        if cards:
            env.append("ADAM_AI_U5_LAB=1")
        if evidence:
            env.extend(["ADAM_AI_U6_LAB=1", f"XDG_DATA_HOME={home}/.local/share"])
        argv = [str(binary)]
        if launcher:
            argv, env = launcher
        self.term.spawn_sync(Vte.PtyFlags.DEFAULT, str(work), argv, env,
                             GLib.SpawnFlags.DEFAULT, None, None, None)
        self.frames = []
        self.term.connect("contents-changed", lambda *_: self.capture())
        self.wait("Engagements")

    def screen(self):
        # VTE applies cursor movement, clears, overwrites and clipping. Never
        # search raw PTY output, scrollback or the application's layout rows.
        return (self.term.get_text_format(Vte.Format.TEXT) or "").rstrip("\n")

    def capture(self):
        frame = self.screen()
        assert len(frame.splitlines()) <= self.term.get_row_count(), frame
        if not self.frames or self.frames[-1] != frame:
            self.frames.append(frame)

    def wait(self, text, timeout=5):
        end = time.monotonic() + timeout
        while text not in self.screen() and time.monotonic() < end:
            pump(0.03)
        assert text in self.screen(), (text, self.screen())

    def send(self, keys, expected=None):
        self.term.feed_child(keys.encode())
        pump(0.07)
        if expected:
            self.wait(expected)

    def resize(self, cols, rows):
        term = self.term
        w, h = self.window.get_allocated_width(), self.window.get_allocated_height()
        self.window.resize(w + (cols - term.get_column_count()) * term.get_char_width(),
                           h + (rows - term.get_row_count()) * term.get_char_height())
        pump(0.15)
        assert tuple(term.get_pty().get_size())[-2:] == (rows, cols)

    def edit(self, index, value):
        delta = index - self.index
        self.send(("j" if delta > 0 else "k") * abs(delta) + "\r", "Edit field")
        self.send("\x15\x1b[200~" + value + "\x1b[201~\r", "Create engagement")
        self.index = index

    def snapshot(self):
        return {p.name: p.read_bytes() for p in self.records.glob("*.json")}


def exercise(binary, lab):
    ui = ReviewPTY(binary, lab)
    try:
        action = "A Approve & save"
        ui.send("7", "No saved")
        ui.send("c", "Create engagement")
        ui.send("r", action)
        ui.send("a", "Engagement saved")
        seed = ui.snapshot()
        assert len(seed) == 1
        ui.send("\x1b", "Saved engagements")
        ui.send("c", "Create engagement")
        ui.index = 0
        ui.edit(2, "Review the synthetic inventory. " * 18 + "End.")
        include = [f"inventory-{i}.example" for i in range(6)]
        exclude = [f"except-{i}.example" for i in range(5)]
        ui.edit(4, ", ".join(include))
        ui.edit(5, ", ".join(exclude))
        ui.edit(7, "change")
        times = ["10:00:00.123456789", "11:00:00.987654321",
                 "10:10:00.111222333", "10:50:00.444555666"]
        timestamps = ["2032-02-29T" + t + "Z" for t in times]
        ui.edit(8, timestamps[0])
        ui.edit(9, timestamps[1])
        ui.send("d")
        for i, value in enumerate(["Read only", "One request", "Owner review", *timestamps[2:]], 10):
            ui.edit(i, value)
        ui.resize(35, 9)
        ui.send("r", "Review before saving")
        ui.frames = [ui.screen()]
        for _ in range(150):
            if "Work:" in ui.screen():
                break
            ui.send("j")
        assert "Work:" in ui.screen()
        assert not any(t in screen for t in times[2:] for screen in ui.frames)
        ui.resize(96, 9)
        ui.send("a")
        assert ui.snapshot() == seed, "resize approved without showing the Work dates"
        print("35x9 Work heading without dates -> 96x9 + A: no create or update")

        for cols, rows in [(96, 8), (16, 4), (35, 9), (35, 11), (35, 9)]:
            ui.resize(cols, rows)
            if rows < 9:
                ui.wait("Resize")
            assert action not in ui.screen()
            ui.send("a")
            assert ui.snapshot() == seed
        ui.frames = [ui.screen()]
        ui.send("jjkk")
        # Even if the renderer flushes every keystroke, this burst cannot
        # cover the long objective and both windows. No timing assumption.
        ui.send("jjjja")
        assert ui.snapshot() == seed, "queued keys counted unpresented rows"
        # Start a fresh layout and read each actual screen with forwards and
        # backwards navigation, including wrapped scope entries and fractions.
        ui.resize(36, 9)
        ui.resize(35, 9)
        ui.frames = [ui.screen()]
        ui.send("j")
        ui.send("k")
        for _ in range(200):
            if action in ui.screen():
                break
            ui.send("j")
        ui.wait(action)
        seen = "\n".join(ui.frames)
        for marker in [*timestamps, *include, *exclude, "Inventory review", "Example Lab",
                       "DEMO-ONLY", "Allowed methods: review", "Prohibited methods: change",
                       "Read only", "One request", "Owner review", "ID: lab-",
                       "declares authorization"]:
            assert marker in seen, ("material never on screen before approval", marker)
        print("35x9 full review: four exact timestamps, wrapped scope and rules visible")

        ui.send("b", "Create engagement")
        ui.edit(3, "REVISED-DEMO")
        ui.send("r", "Review before saving")
        assert action not in ui.screen()
        ui.send("a")
        assert ui.snapshot() == seed, "edited record reused the previous review"
        ui.resize(96, 48)
        ui.wait("REVISED-DEMO")
        ui.wait(action)
        # This layout really was complete. A height-only shrink must not
        # inherit its permission; the next A needs a newly delivered review.
        ui.resize(96, 9)
        assert action not in ui.screen()
        ui.send("a")
        assert ui.snapshot() == seed
        ui.resize(35, 9)
        for _ in range(200):
            if action in ui.screen():
                break
            ui.send("j")
        ui.wait(action)
        ui.send("a", "Engagement saved")
        saved = ui.snapshot()
        assert len(saved) == 2 and all(saved[k] == v for k, v in seed.items())
        record = json.loads(saved[(saved.keys() - seed.keys()).pop()])["Record"]
        assert (record["Reference"], record["Status"], record["Authorization"]) == (
            "REVISED-DEMO", "approved", "declared")
        ui.resize(96, 48)
        ui.send("\x1b", "Saved engagements")
        ui.send("c", "Create engagement")
        ui.send("r", action)
        ui.send("\x1b", "Saved engagements")
        assert ui.snapshot() == saved
        print("edited review invalidated; complete new review saved once; cancel unchanged")
    finally:
        ui.send("q")
        ui.window.destroy()
        pump(0.05)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="adam-review-", dir="/tmp") as tmp:
        exercise(Path(sys.argv[1]).resolve(strict=True), Path(tmp))
