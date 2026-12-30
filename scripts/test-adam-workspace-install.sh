#!/usr/bin/env bash
# Offline regression for the checkout directory, not just the installation prefix.
set -eu -o pipefail
umask 077
root=$(cd -- "$(dirname -- "$0")/.." && pwd -P)
asset=$(realpath -e -- "${1:?candidate release archive required}")
scratch=$(mktemp -d -- /tmp/adam-checkout.XXXXXXXX)
trap 'rm -rf -- "$scratch"' EXIT
export HOME="$scratch/home" PATH=/usr/bin:/bin GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_ALLOW_PROTOCOL=file
unset XDG_STATE_HOME XDG_CONFIG_HOME XDG_DATA_HOME
mkdir -m 700 "$HOME"
cd "$HOME"
(umask 0002; git -c advice.detachedHead=false clone --quiet --no-local "$root" adam-ai)
cd adam-ai
[[ $(stat -c %a .) == 775 ]]
# A local candidate may not be committed yet. Install with the exact candidate
# launcher; don't touch the mode of the clone, create a commit or use the network.
if ! cmp -s -- install.sh "$root/install.sh"; then cat -- "$root/install.sh" >install.sh; fi
export RELEASE_ARCHIVE="$asset"
mkdir -p "$HOME/.config/opencode/"{agents,skills/demo}
printf 'keep\n' >"$HOME/.config/opencode/skills/demo/SKILL.md"
printf 'keep\n' >"$HOME/.config/opencode/agents/keep.md"
printf '{"model":"keep/me","mcp":{"servers":{}}}\n' >"$HOME/.config/opencode/opencode.json"
snapshot() { (cd "$HOME/.config" && find . -type f -print0 | sort -z | xargs -0 sha256sum); }
before=$(snapshot)
child_mode=$(stat -c %a README.md)
# On a terminal that never answers, the installer still finishes on its own.
timeout 60 script -qefc './install.sh --local "$RELEASE_ARCHIVE"' /dev/null </dev/null >"$scratch/setup"
bin="$HOME/.local/bin/adam-ai"
grep -Fq 'Instalado: Adam-AI' "$scratch/setup"
! grep -Fq '¿' "$scratch/setup" || exit 1
[[ $("$bin" --version) == 'Adam-AI v0.1.6-preview.11' && $(stat -c %a .) == 775 ]]
if printf 'personal\n' | "$bin" --check-mcp-workspace; then exit 1; fi
[[ $(stat -c %a .) == 775 ]]
git config --local core.sharedRepository group
if printf 'personal\n' | script -qefc '"$HOME/.local/bin/adam-ai" --check-mcp-workspace' /dev/null >"$scratch/shared"; then exit 1; fi
! grep -Fq 'Escribe «personal»' "$scratch/shared" || exit 1
[[ $(stat -c %a .) == 775 ]]
git config --local --unset core.sharedRepository
if printf '\n' | script -qefc '"$HOME/.local/bin/adam-ai" --check-mcp-workspace' /dev/null >"$scratch/decline"; then exit 1; fi
grep -Fq 'Escribe «personal»' "$scratch/decline"
[[ $(stat -c %a .) == 775 ]]
printf 'personal\n' | script -qefc '"$HOME/.local/bin/adam-ai" --check-mcp-workspace' /dev/null >"$scratch/accept"
grep -Fq 'Ningún servidor iniciado' "$scratch/accept"
[[ $(stat -c %a .) == 755 && $(stat -c %a README.md) == "$child_mode" && $(snapshot) == "$before" ]]
"$bin" --check-mcp-workspace </dev/null
printf '%s\n' 'Fresh umask 0002 clone: installed without questions; explicit check declined, then approved; profile preserved.'
