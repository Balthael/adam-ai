#!/bin/sh
# Manual artifact imports with an optional isolated Engram executable.
set -eu
exec sh "$(dirname -- "$0")/adam-lab-runtime.sh" u6 "$@"
