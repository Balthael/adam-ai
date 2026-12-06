"""Exercise a real, private VTE display. Optional snapshots contain synthetic data only."""

import runpy
import subprocess
import sys
import tempfile
from pathlib import Path

support = runpy.run_path(str(Path(__file__).with_name("test-adam-review-pty.py")))
ReviewPTY, pump = support["ReviewPTY"], support["pump"]


def exercise(binary, lab, snapshots=None):
    def capture(name):
        if snapshots:
            # Only run on the isolated Xvfb display created for this test.
            subprocess.run(["xwd", "-silent", "-root", "-out", str(snapshots / (name + ".xwd"))],
                           stdin=subprocess.DEVNULL, check=True)

    ui = ReviewPTY(binary, lab, cards=True)
    try:
        ui.send("7c", "Create engagement")
        ui.send("r", "A Approve & save")
        ui.send("a", "Engagement saved")
        records = ui.snapshot()
        ui.send("p", "No request in this session")
        ui.send("c", "Create card request")
        ui.send("\x1b", "No request in this session")
        ui.send("c", "Create card request")
        ui.resize(35, 9)
        ui.send("ra", "Review card request")
        ui.resize(96, 48)
        ui.wait("A Approve")
        ui.send("b", "Create card request")
        ui.send("l")
        ui.resize(35, 9)
        ui.send("ra", "Review card request")
        ui.resize(96, 48)
        ui.wait("Limit: 2 card(s)")
        ui.wait("A Approve")
        capture("01-pending")
        ui.resize(96, 9)
        ui.send("a", "Review card request")
        assert "A Approve" not in ui.screen()
        ui.resize(96, 48)
        ui.wait("A Approve")
        ui.send("a", "Policy satisfied")
        capture("02-satisfied")
        ui.send("d", "Approval digest: v1:")
        ui.send("\x1b", "Permission review")
        ui.send("r", "X Revoke")
        ui.send("x", "revoked")
        capture("03-revoked")
        ui.send("c", "Create card request")
        ui.send("tr", "explicit exclusion")
        capture("04-excluded")
        ui.send("c", "Create card request")
        ui.send("r", "A Approve")
        ui.send("n", "reviewer denied")
        ui.send("c", "Create card request")
        ui.send("r", "A Approve")
        ui.send("a", "Policy satisfied")
        assert ui.snapshot() == records, "card operation wrote to the engagement store"
    finally:
        ui.send("q")
        ui.window.destroy()
        pump(0.08)

    other = ReviewPTY(binary, lab, cards=True, reopen=True)
    try:
        other.send("7\r", "Review engagement")
        other.send("p", "No request in this session")
        assert other.snapshot() == records
    finally:
        other.send("q")
        other.window.destroy()
    print("VTE: edit/resize blocked early approval; visible review, deny, revoke and exclusion verified.")
    print("Restart with the SAME engagement store: no session approval; record bytes unchanged.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="adam-card-", dir="/tmp") as d:
        exercise(Path(sys.argv[1]).resolve(strict=True), Path(d),
                 Path(sys.argv[2]).resolve(strict=True) if len(sys.argv) == 3 else None)
