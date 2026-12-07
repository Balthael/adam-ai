#!/bin/sh
# Shared implementation. The public launcher supplies a fixed profile.
set -eu
umask 0022
case "${1:-}" in
  u3) profile=u3; engagements=0 ;;
  u4) profile=u4; engagements=1 ;;
  u5) profile=u5; engagements=1 ;;
  u6) profile=u6; engagements=1 ;;
  *) echo "Expected a lab profile: u3, u4, u5 or u6." >&2; exit 2 ;;
esac
shift
test "$#" -le 1 || { echo "Usage: sh scripts/adam-$profile-lab.sh [binary]" >&2; exit 2; }
test -t 0 && test -t 1 || { echo "A terminal is required." >&2; exit 1; }
command -v bwrap >/dev/null || { echo "Requires an existing bubblewrap installation." >&2; exit 1; }
repo=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=${TMPDIR:-/tmp}
case "$(realpath -- "$tmp")/" in /tmp/*) ;; *) echo "TMPDIR must be under /tmp." >&2; exit 1;; esac
lab=$(mktemp -d "$tmp/adam-$profile.XXXXXXXX")
mkdir -m 700 "$lab/home" "$lab/workspace"
echo "Isolated lab on disk: $lab (retained for inspection). No host configuration is mounted."
if test "$#" = 0; then
  cache=${ADAM_AI_MODULE_CACHE:-${GOMODCACHE:-${GOPATH:-$HOME/go}/pkg/mod}}
  test -d "$cache/cache/download" || { echo "No offline module cache. Pass a locally built binary instead." >&2; exit 1; }
  bwrap --die-with-parent --unshare-all --ro-bind /usr /usr --symlink usr/bin /bin \
    --symlink usr/lib /lib --symlink usr/lib64 /lib64 --proc /proc --dev /dev --tmpfs /tmp \
    --ro-bind "$repo" /src --ro-bind "$cache/cache/download" /proxy --bind "$lab" /lab \
    --clearenv --setenv HOME /lab/home --setenv PATH /usr/bin:/bin --setenv GOENV off \
    --setenv GOTOOLCHAIN local --setenv GOWORK off --setenv GOPROXY file:///proxy \
    --setenv GOSUMDB off --setenv GOAUTH off --setenv GOCACHE /tmp/cache --setenv GOMODCACHE /tmp/modules \
    -- go -C /src/cmd/adam-ai build -buildvcs=false -mod=readonly -o /lab/adam-ai .
  bin=$lab/adam-ai
else
  bin=$(realpath -- "$1")
fi
test -f "$bin" && test -x "$bin" || { echo "Expected an executable file." >&2; exit 1; }
base=/tmp/adam-$profile
memory=
if test "$profile" = u6; then
  # Only a packaged executable is mounted, never its configuration or database.
  for candidate in /usr/bin/engram /usr/local/bin/engram /home/linuxbrew/.linuxbrew/bin/engram; do
    if test -f "$candidate" && test -x "$candidate"; then memory=$(realpath -- "$candidate"); break; fi
  done
  (umask 077; printf '%s\n' 'Synthetic inventory card. Local demonstration only.' > "$lab/workspace/sample.txt")
fi
set --
if test "$profile" = u5 || test "$profile" = u6; then set -- --setenv ADAM_AI_U5_LAB 1; fi
if test "$profile" = u6; then
  set -- "$@" --setenv ADAM_AI_U6_LAB 1 --setenv XDG_DATA_HOME "$base/home/.local/share" \
    --setenv XDG_CONFIG_HOME "$base/home/.config" --setenv XDG_CACHE_HOME "$base/home/.cache"
fi
# Keep mount arguments before --clearenv and runtime variables after it.
if test -n "$memory"; then set -- --ro-bind "$memory" /engram --clearenv "$@"; else set -- --clearenv "$@"; fi
exec bwrap --die-with-parent --unshare-all --ro-bind /usr /usr --symlink usr/bin /bin \
  --symlink usr/lib /lib --symlink usr/lib64 /lib64 --proc /proc --dev /dev --tmpfs /tmp \
  --bind "$lab" "$base" --ro-bind "$bin" /adam --chdir "$base/workspace" "$@" \
  --setenv HOME "$base/home" --setenv XDG_STATE_HOME "$base/home/.local/state" \
  --setenv ADAM_AI_LAB "$base" --setenv ADAM_AI_U4_LAB "$engagements" \
  --setenv PATH /usr/bin:/bin --setenv TERM "${TERM:-xterm-256color}" -- /adam
