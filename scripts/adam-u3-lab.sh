#!/bin/sh
# The U3 entry never enables engagement management.
set -eu
exec sh "$(dirname -- "$0")/adam-lab-runtime.sh" u3 "$@"
