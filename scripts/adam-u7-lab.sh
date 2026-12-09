#!/bin/sh
# The native verifier is optional. Only the ELF is mounted in a separate namespace.
set -eu
exec sh "$(dirname -- "$0")/adam-lab-runtime.sh" u7 "$@"
