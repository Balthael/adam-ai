#!/bin/sh
# The U4 entry adds local engagement management to the isolated lab.
set -eu
exec sh "$(dirname -- "$0")/adam-lab-runtime.sh" u4 "$@"
