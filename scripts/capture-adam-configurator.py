"""Capture the real product terminal on a private Xvfb display, without a lab profile."""

import os
from pathlib import Path
import sys
import tempfile
import time

import gi

gi.require_version("Gtk", "3.0")
gi.require_version("Gdk", "3.0")
gi.require_version("Vte", "2.91")
from gi.repository import Gdk, GLib, Gtk, Vte


def capture(binary, output):
    with tempfile.TemporaryDirectory(prefix="adam-product-capture-") as home:
        window, term = Gtk.Window(), Vte.Terminal()
        term.set_size(104, 32)
        window.add(term)
        window.show_all()
        env = [f"HOME={home}", "TERM=xterm-256color", "LANG=C.UTF-8", "PATH=/usr/bin:/bin"]
        term.spawn_sync(Vte.PtyFlags.DEFAULT, home, [str(binary)], env,
                        GLib.SpawnFlags.DEFAULT, None, None, None)

        def save(name, expected):
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline:
                while Gtk.events_pending():
                    Gtk.main_iteration_do(False)
                text = term.get_text_format(Vte.Format.TEXT) or ""
                if all(fragment in text for fragment in expected):
                    break
                time.sleep(.02)
            else:
                raise RuntimeError("Product screen missing: " + ", ".join(expected))
            surface = window.get_window()
            image = Gdk.pixbuf_get_from_window(surface, 0, 0, surface.get_width(), surface.get_height())
            if not image or not image.savev(str(output / (name + ".png")), "png", [], []):
                raise RuntimeError("Screenshot unavailable")
            (output / (name + ".txt")).write_text(text.rstrip() + "\n")

        try:
            save("01-configurator", ("Start installation", "Advanced setup", "Manage installation", "Advanced diagnostics", "Quit"))
            term.feed_child(b"4")
            save("02-diagnostics", ("Architecture:", "Distribution:", "Passive observation only"))
        finally:
            term.feed_child(b"q")
            window.destroy()


if __name__ == "__main__":
    if len(sys.argv) != 3 or not os.environ.get("DISPLAY") or not os.environ.get("XAUTHORITY"):
        raise SystemExit("Use private xvfb-run: capture-adam-configurator.py BINARY NEW_OUTPUT_DIR")
    destination = Path(sys.argv[2])
    destination.mkdir(mode=0o700)
    capture(Path(sys.argv[1]).resolve(strict=True), destination)
