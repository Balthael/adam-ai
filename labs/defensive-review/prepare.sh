#!/bin/sh
# Prepare synthetic inputs only. OpenCode owns the agent, approval and inference.
set -eu
umask 077
[ "$#" -eq 0 ] || { printf 'Uso: sh prepare.sh\n' >&2; exit 2; }
src=$(CDPATH='' cd -P -- "$(dirname -- "$0")" && pwd)
base=${TMPDIR:-/tmp}
case $base in /*) ;; *) printf 'TMPDIR debe ser absoluto.\n' >&2; exit 2 ;; esac
IFS= read -r marker < /proc/sys/kernel/random/uuid
case_dir=$(mktemp -d -- "$base/adam-read-lab.XXXXXXXXXX")
trap 'rm -f -- "$case_dir/audit_event.py" "$case_dir/opencode.json"; rmdir -- "$case_dir"' EXIT
cat -- "$src/audit_event.py" > "$case_dir/audit_event.py"
printf '\n# case-marker: LAB-01-%s\n' "$marker" >> "$case_dir/audit_event.py"
cat -- "$src/lab-policy.json" > "$case_dir/opencode.json"
printf '%s\n' "$case_dir"
trap - EXIT
