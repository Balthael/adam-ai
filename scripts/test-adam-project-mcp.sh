#!/bin/sh
# Offline acceptance: an opt-in Go test binary, OpenCode ELF and seven official
# archives. No user profile, credentials, existing service, or external network.
set -eu
umask 077
test "$#" = 3 || { echo "usage: sh $0 TEST_BINARY OPENCODE_ELF ARCHIVE_DIRECTORY" >&2; exit 2; }
suite=$(realpath "$1"); host=$(realpath "$2"); archives=$(realpath "$3")
driver=$(realpath "$(dirname "$0")/../cmd/adam-ai/testdata/verify_project_mcp.py")
# Each shipped command already creates its own isolated network and mount
# namespace. The driver separately confines the OpenCode service.
scratch=$(mktemp -d /tmp/adam-mcp-fixture.XXXXXXXX)
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/home"
env -i HOME="$scratch/home" PATH=/usr/bin:/bin TMPDIR="$scratch" \
  ADAM_MCP_ARCHIVES="$archives" ADAM_MCP_HOST="$host" ADAM_MCP_CHECK="$driver" \
  "$suite" -test.v -test.run '^TestMCPRealProject$' -test.timeout 160s
