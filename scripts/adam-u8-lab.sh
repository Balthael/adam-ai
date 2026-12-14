#!/bin/sh
# Operator entry point. No target, executable, options or approval on argv.
set -eu
umask 077
test "$#" = 0 || { echo 'Uso: sh scripts/adam-u8-lab.sh (sin argumentos)' >&2; exit 2; }
test -t 0 && test -t 1 || { echo 'Se requiere una terminal del operador.' >&2; exit 1; }
repo=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
gitdir=$(git -C "$repo" rev-parse --absolute-git-dir)
cache=${GOMODCACHE:-${GOPATH:-$HOME/go}/pkg/mod}/cache/download
test -d "$cache" && test -x /usr/bin/bwrap || { echo 'Se requieren bubblewrap y la caché Go local; no se instalará nada.' >&2; exit 1; }
mkdir -p "$gitdir/adam-ai-evidence/u8"
lab=$(mktemp -d "$gitdir/adam-ai-evidence/u8/lectura.XXXXXXXX")
build=$(mktemp -d /tmp/adam-u8-build.XXXXXXXX)
# This private directory is created by this invocation and holds only its build.
trap 'rm -rf -- "$build"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
mkdir -m 700 "$lab/home" "$lab/workspace"
printf 'Almacenamiento de este ensayo: %s\n' "$lab"
/usr/bin/bwrap --die-with-parent --new-session --unshare-all --ro-bind /usr /usr --symlink usr/bin /bin \
  --symlink usr/lib /lib --symlink usr/lib64 /lib64 --proc /proc --dev /dev --tmpfs /tmp \
  --ro-bind "$repo/go.mod" /src/go.mod --ro-bind "$repo/go.sum" /src/go.sum \
  --ro-bind "$repo/internal" /src/internal --ro-bind "$repo/cmd/adam-ai" /src/cmd/adam-ai \
  --ro-bind "$cache" /proxy --bind "$build" /build --clearenv --setenv HOME /tmp \
  --setenv PATH /usr/bin:/bin --setenv GOENV off --setenv GOAUTH off --setenv GOTELEMETRY off \
  --setenv GOTOOLCHAIN local --setenv GOWORK off --setenv GOPROXY file:///proxy \
  --setenv GOSUMDB off --setenv GOCACHE /tmp/build --setenv GOMODCACHE /tmp/modules \
  -- /usr/bin/go -C /src/cmd/adam-ai build -buildvcs=false -mod=readonly -o /build/fixture ./u8lab
/usr/bin/bwrap --die-with-parent --new-session --unshare-all --ro-bind /usr /usr --symlink usr/bin /bin \
  --symlink usr/lib /lib --symlink usr/lib64 /lib64 --proc /proc --dev /dev --tmpfs /tmp \
  --bind "$lab" /tmp/adam-u8 --ro-bind "$build/fixture" /fixture \
  --chdir /tmp/adam-u8/workspace --clearenv --setenv HOME /tmp/adam-u8/home \
  --setenv ADAM_U8_PARENT_NETNS "$(readlink /proc/self/ns/net)" -- /fixture
