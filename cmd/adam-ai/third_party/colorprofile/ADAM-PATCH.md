# Passive default color detection

Source: [charmbracelet/colorprofile v0.4.3](https://github.com/charmbracelet/colorprofile/tree/v0.4.3).
The Go source, upstream tests, module manifests and MIT license are preserved;
the only source change is `Detect` and its now-unused import in `env.go`.

Lip Gloss initializes its global writer before `main`. Upstream `Detect`
can read terminfo, consult the system account service, and run `tmux info`.
This build returns `NoTTY` without I/O. Only Adam's interactive dispatcher
selects a profile via `Env` and passes it to Bubble Tea explicitly.

This exact-version replacement applies to Adam, not Gentle AI. On upgrade,
compare with the tagged source and rerun the static and interactive PTY/strace
tests with `TMUX` present. Remove it when upstream can satisfy those tests.
