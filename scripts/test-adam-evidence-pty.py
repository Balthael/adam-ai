"""Check manual import on a private GTK/VTE terminal. Never capture the desktop."""

import hashlib
from pathlib import Path
import runpy
import sys
import tempfile

import gi

gi.require_version("Gdk", "3.0")
from gi.repository import Gdk

support = runpy.run_path(str(Path(__file__).with_name("test-adam-review-pty.py")))
ReviewPTY, pump = support["ReviewPTY"], support["pump"]


def exercise(binary, lab, images):
    ui = ReviewPTY(binary, lab, cards=True, evidence=True)
    data = lab / "home/.local/share"
    source = lab / "workspace/sample.txt"
    payload = b"synthetic manual evidence; fixture marker: NOT_FOR_MEMORY_U6\n"
    source.write_bytes(payload)
    digest = hashlib.sha256(payload).hexdigest()

    def capture(name):
        window = ui.window.get_window()
        frame = Gdk.pixbuf_get_from_window(window, 0, 0, window.get_width(), window.get_height())
        assert frame and frame.savev(str(images / (name + ".png")), "png", [], [])

    try:
        ui.send("7c", "Create engagement")
        ui.send("r", "A Approve & save")
        ui.send("a", "Engagement saved")
        records = ui.snapshot()
        ui.send("v", "No evidence registered")
        ui.send("i", "Import artifact")
        ui.send("r", "Y Import copy")
        ui.send("\x1b", "No evidence registered")
        assert not data.exists(), "cancel created evidence or memory state"

        ui.send("i", "Import artifact")
        ui.resize(35, 9)
        ui.send("ry", "Review manual import")
        assert not data.exists(), "queued keys imported unseen rows"
        ui.resize(96, 48)
        ui.wait("Y Import copy")
        capture("01-import-review")
        ui.send("y", "Intact")
        capture("02-intact")
        ui.send("d", "Recorded SHA-256")
        ui.wait(digest)
        capture("03-details")
        ui.send("\x1b", "Evidence status")
        matches = [p for p in data.rglob("*") if p.is_file() and p.read_bytes() == payload]
        assert len(matches) == 1 and not matches[0].samefile(source)
        copy = matches[0]
        ui.send("m", "No matching reference registered")
        ui.send("s", "Reference recovered and matched")
        capture("04-memory")
        # No artifact bytes (including a unique marker) in Engram's private files.
        dbs = list(lab.rglob("engram.db"))
        assert len(dbs) == 1
        for path in dbs[0].parent.iterdir():
            if path.is_file():
                assert b"NOT_FOR_MEMORY_U6" not in path.read_bytes()
        ui.send("\x1b", "Evidence status")
        ui.send("\x1b", "sample.txt")
        ui.send("\x1b", "Review engagement")
        ui.send("\x1b", "Saved engagements")
        ui.send("\x1b", "Start setup")
        ui.send("1", "Select component")
        ui.send("\r", "No tools, credentials")
        ui.send("\r", "Installation Plan")
        ui.send("\r", "Approve installation?")
        ui.send("y", "Installation complete")
        ui.send("b", "Start setup")
        ui.send("6", "File verified")
        ui.send("r", "Removal Plan")
        ui.send("\r", "Press Y")
        ui.send("y", "Other project files and settings were preserved.")
        assert ui.snapshot() == records and copy.read_bytes() == source.read_bytes() == payload
    finally:
        ui.send("q")
        ui.window.destroy()
        pump(0.08)

    ui = ReviewPTY(binary, lab, evidence=True, reopen=True)
    try:
        ui.send("7\r", "Review engagement")
        ui.send("v", "sample.txt")
        ui.send("\r", "Intact")
        ui.send("m", "Reference recovered and matched")
        ui.send("\x1b", "Evidence status")
        copy.write_bytes(b"altered synthetic copy")
        ui.send("v", "Modified")
        capture("05-modified")
        ui.send("m", "Reference not checked")
        assert source.read_bytes() == payload and ui.snapshot() == records
    finally:
        ui.send("q")
        ui.window.destroy()
    print("VTE: cancellation and unseen pages did not import; explicit confirmation made an independent copy.")
    print("U3 removal preserved engagement, copy and retrievable Engram reference across restart.")
    print("Tampering detected; source preserved; artifact marker absent from isolated Engram files.")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("Usage: test-adam-evidence-pty.py <binary> <private-screenshot-directory>")
    with tempfile.TemporaryDirectory(prefix="adam-evidence-", dir="/tmp") as d:
        exercise(Path(sys.argv[1]).resolve(strict=True), Path(d), Path(sys.argv[2]).resolve(strict=True))
