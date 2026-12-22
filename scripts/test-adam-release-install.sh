#!/usr/bin/env bash
# Offline installer smoke test. Both inputs are distribution artifacts, never Git fixtures.
set -euo pipefail
umask 077
installer=$(cd -- "$(dirname -- "$0")/.." && pwd -P)/install.sh
asset=$(realpath -- "${1:?supply the candidate tar.gz}")
previous=$(realpath -- "${2:?supply the previous MVP executable}")
t=$(mktemp -d)
trap 'rm -rf -- "$t"' EXIT
export HOME="$t/home" PATH=/usr/bin:/bin
mkdir -p "$HOME/.config/opencode" "$t/bin"
printf 'keep\n' > "$HOME/.config/opencode/opencode.json"
config=$(sha256sum "$HOME/.config/opencode/opencode.json")
target=$HOME/.local/bin/adam-ai
mkdir -p "$HOME/.local/bin"
chmod 750 "$HOME"; chmod 700 "$HOME/.local"; chmod 775 "$HOME/.local/bin"
if printf 'n\n' | "$installer" --local "$asset"; then exit 1; fi
[[ $(stat -c %a "$HOME/.local/bin") == 775 && ! -e $target ]]
printf 's\n' | "$installer" --local "$asset" >"$t/approved"
[[ $(stat -c %a "$HOME/.local/bin") == 755 && -x $target ]]
rm -- "$target"
"$installer" --local "$asset" >"$t/first"
grep -F 'PATH=' "$t/first" >/dev/null
[[ $("$target" --version) == 'Adam-AI v0.1.0-preview' ]]
inode=$(stat -c %i "$target")
"$installer" --local "$asset" >/dev/null
[[ $(stat -c %i "$target") == "$inode" ]]

install -m700 "$previous" "$target"
old=$(sha256sum "$target")
cp -- "$asset" "$t/bad.tgz"; printf x >> "$t/bad.tgz"
if "$installer" --local "$t/bad.tgz"; then exit 1; fi
[[ $(sha256sum "$target") == "$old" ]]
"$installer" --local "$asset"
[[ $("$target" --version) == 'Adam-AI v0.1.0-preview' ]]
printf 'operator-owned\n' > "$target"
if "$installer" --local "$asset"; then exit 1; fi
[[ $(cat "$target") == operator-owned ]]
mv "$target" "$t/other"; ln -s "$t/other" "$target"
if "$installer" --local "$asset"; then exit 1; fi
[[ -L $target && $(cat "$t/other") == operator-owned ]]
rm -- "$target"

# Exercise the private download path without a socket or real credentials.
export FIXTURE_ASSET="$asset" PATH="$t/bin:$PATH"
export CALLS="$t/calls" GH_TOKEN=unused-fixture GITHUB_TOKEN=unused-fixture
printf '#!/bin/sh\necho unexpected-curl >> "$CALLS"; exit 22\n' > "$t/bin/curl"
cat > "$t/bin/gh" <<'SH'
#!/bin/bash
set -eu
echo gh >> "$CALLS"
[[ ! -v GH_TOKEN && ! -v GITHUB_TOKEN && $GH_PROMPT_DISABLED == 1 ]]
[[ $# == 9 && $1 == release && $2 == download && $3 == v0.1.0-preview ]]
[[ $4 == --repo && $5 == github.com/Balthael/adam-ai && $6 == --pattern && $7 == adam-ai-v0.1.0-preview-linux-amd64.tar.gz && $8 == --output ]]
[[ ${FAIL_FETCH:-0} == 0 ]] || exit 22
cp -- "$FIXTURE_ASSET" "$9"
SH
chmod 700 "$t/bin/curl" "$t/bin/gh"
if printf 'n\n' | "$installer"; then exit 1; fi
[[ ! -e $CALLS && ! -e $target ]]
if printf 's\n' | FAIL_FETCH=1 "$installer"; then exit 1; fi
[[ $(cat "$CALLS") == gh && ! -e $target ]]
printf 's\n' | "$installer"
[[ $("$target" --version) == 'Adam-AI v0.1.0-preview' ]]
"$installer" --local "$asset" </dev/null
[[ $(cat "$CALLS") == $'gh\ngh' ]]
printf '#!/bin/sh\ncase "$1" in -s) echo Linux;; -m) echo aarch64;; esac\n' > "$t/bin/uname"
chmod 700 "$t/bin/uname"
if "$installer" --local "$asset"; then exit 1; fi
[[ "$config" == "$(sha256sum "$HOME/.config/opencode/opencode.json")" ]]
printf '%s\n' 'Installer and atomic update checks passed (offline).'
