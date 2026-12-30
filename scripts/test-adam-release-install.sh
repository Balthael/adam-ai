#!/usr/bin/env bash
# Offline installer smoke test. Both inputs are distribution artifacts, never Git fixtures.
set -euo pipefail
umask 077
installer=$(cd -- "$(dirname -- "$0")/.." && pwd -P)/install.sh
asset=$(realpath -- "${1:?supply the candidate tar.gz}")
previous=$(realpath -- "${2:?supply a recognized previous Adam executable}")
t=$(mktemp -d)
trap 'rm -rf -- "$t"' EXIT
export HOME="$t/home" PATH=/usr/bin:/bin
mkdir -p "$HOME/.config/opencode" "$t/bin"
printf 'keep\n' > "$HOME/.config/opencode/opencode.json"
config=$(sha256sum "$HOME/.config/opencode/opencode.json")
target=$HOME/.local/bin/adam-ai
mkdir -p "$HOME/.local/bin"
chmod 750 "$HOME"; chmod 700 "$HOME/.local"; chmod 775 "$HOME/.local/bin"
mkdir -m 775 "$HOME/.local/bin/sub"
# A rejected package changes nothing, not even that mode.
cp -- "$asset" "$t/early.tgz"; printf x >> "$t/early.tgz"
if "$installer" --local "$t/early.tgz" </dev/null; then exit 1; fi
[[ $(stat -c %a "$HOME/.local/bin") == 775 && ! -e $target ]]
# The private parent already excludes everyone else, so no question is needed.
"$installer" --local "$asset" </dev/null >"$t/fixed"
grep -Fq '775 → 755' "$t/fixed"
[[ $(stat -c %a "$HOME/.local/bin") == 755 && -x $target ]]
[[ $(stat -c %a "$HOME/.local/bin/sub") == 775 ]] # Never recursive.
# Without that private parent the directory may be shared: refuse, change nothing.
rm -- "$target"; chmod 755 "$HOME/.local"; chmod 775 "$HOME/.local/bin"
if "$installer" --local "$asset" </dev/null; then exit 1; fi
[[ $(stat -c %a "$HOME/.local/bin") == 775 && ! -e $target ]]
chmod 700 "$HOME/.local"; chmod 755 "$HOME/.local/bin"
"$installer" --local "$asset" </dev/null
rm -- "$target"
"$installer" --local "$asset" >"$t/first"
grep -F 'PATH=' "$t/first" >/dev/null
[[ $("$target" --version) == 'Adam-AI v0.1.6-preview.12' ]]
inode=$(stat -c %i "$target")
"$installer" --local "$asset" >"$t/again"
grep -Fq 'Ya tienes Adam-AI v0.1.6-preview.12' "$t/again"
grep -Fq 'pone al día el agente, las skills y el plugin' "$t/again"
[[ $(stat -c %i "$target") == "$inode" ]]
chmod 000 "$target"
if "$installer" --local "$asset" 2>"$t/unread"; then exit 1; fi
grep -Fq 'No se puede leer' "$t/unread"
[[ $(stat -c '%i %a' "$target") == "$inode 0" ]]
chmod 700 "$target"

install -m700 "$previous" "$target"
old=$(sha256sum "$target")
cp -- "$asset" "$t/bad.tgz"; printf x >> "$t/bad.tgz"
if "$installer" --local "$t/bad.tgz"; then exit 1; fi
[[ $(sha256sum "$target") == "$old" ]]
"$installer" --local "$asset" >"$t/update"
grep -Fq "Actualizado: $("$previous" --version) → v0.1.6-preview.12" "$t/update"
grep -Fq 'Falta ese paso para actualizar también el agente, las skills y el plugin.' "$t/update"
[[ $("$target" --version) == 'Adam-AI v0.1.6-preview.12' ]]
printf 'operator-owned\n' > "$target"
if "$installer" --local "$asset"; then exit 1; fi
[[ $(cat "$target") == operator-owned ]]
mv "$target" "$t/other"; ln -s "$t/other" "$target"
if "$installer" --local "$asset"; then exit 1; fi
[[ -L $target && $(cat "$t/other") == operator-owned ]]
rm -- "$target"

# Exercise public and private downloads without a socket or real credentials.
export FIXTURE_ASSET="$asset" PATH="$t/bin:$PATH"
export CALLS="$t/calls" GH_TOKEN=unused-fixture GITHUB_TOKEN=unused-fixture
cat > "$t/bin/curl" <<'SH'
#!/bin/bash
set -eu
echo curl >> "$CALLS"
[[ -t 2 ]] && want=--progress-bar || want=--silent
[[ " $* " == *" $want "* ]]
[[ ! -v GH_TOKEN && ! -v GITHUB_TOKEN ]]
[[ $1 == --disable && ${!#} == https://github.com/Balthael/adam-ai/releases/download/v0.1.6-preview.12/adam-ai-v0.1.6-preview.12-linux-amd64.tar.gz ]]
[[ ${FAIL_FETCH:-0} == 0 ]] || exit 22
while [[ $# -gt 0 && $1 != --output ]]; do shift; done
cp -- "$FIXTURE_ASSET" "$2"
SH
cat > "$t/bin/gh" <<'SH'
#!/bin/bash
set -eu
echo gh >> "$CALLS"
[[ ! -v GH_TOKEN && ! -v GITHUB_TOKEN && $GH_PROMPT_DISABLED == 1 ]]
[[ $# == 9 && $1 == release && $2 == download && $3 == v0.1.6-preview.12 ]]
[[ $4 == --repo && $5 == github.com/Balthael/adam-ai && $6 == --pattern && $7 == adam-ai-v0.1.6-preview.12-linux-amd64.tar.gz && $8 == --output ]]
[[ ${FAIL_FETCH:-0} == 0 ]] || exit 22
cp -- "$FIXTURE_ASSET" "$9"
SH
chmod 700 "$t/bin/curl" "$t/bin/gh"
if FAIL_FETCH=1 "$installer" </dev/null; then exit 1; fi
[[ $(cat "$CALLS") == curl && ! -e $target ]]
rm -- "$CALLS"
"$installer" </dev/null
[[ $(cat "$CALLS") == curl && -x $target ]]
rm -- "$target" "$CALLS"
# In a terminal the download shows its progress.
script -qefc "$installer" /dev/null </dev/null >"$t/tty"
grep -Fq 'Descargando Adam-AI v0.1.6-preview.12' "$t/tty"
[[ $(cat "$CALLS") == curl && -x $target ]]
rm -- "$target" "$CALLS"
if printf 'n\n' | "$installer" --private; then exit 1; fi
[[ ! -e $CALLS && ! -e $target ]]
if printf 's\n' | FAIL_FETCH=1 "$installer" --private; then exit 1; fi
[[ $(cat "$CALLS") == gh && ! -e $target ]]
printf 's\n' | "$installer" --private
[[ $("$target" --version) == 'Adam-AI v0.1.6-preview.12' ]]
"$installer" --local "$asset" </dev/null
[[ $(cat "$CALLS") == $'gh\ngh' ]]
printf '#!/bin/sh\ncase "$1" in -s) echo Linux;; -m) echo aarch64;; esac\n' > "$t/bin/uname"
chmod 700 "$t/bin/uname"
if "$installer" --local "$asset"; then exit 1; fi
[[ "$config" == "$(sha256sum "$HOME/.config/opencode/opencode.json")" ]]
printf '%s\n' 'Installer and atomic update checks passed (offline).'
