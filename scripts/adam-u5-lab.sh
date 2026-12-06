#!/bin/sh
# An isolated engagement lab with session-only synthetic permission reviews.
set -eu
exec sh "$(dirname -- "$0")/adam-lab-runtime.sh" u5 "$@"
