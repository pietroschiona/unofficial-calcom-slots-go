#!/bin/sh
# Oracle for one scenario: runs the vendored upstream Cal.com getSlots through
# the pinned TypeScript harness, with the host clock pinned to UTC.
# It never installs or builds: run ./verify.sh --setup first.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
INPUT=$(realpath "${1:?input}")
shift
cd "$ROOT/bench/ts"
[ -x node_modules/.bin/tsx ] \
  || { echo "oracle: harness not installed; run ./verify.sh --setup" >&2; exit 2; }
TZ=UTC exec ./node_modules/.bin/tsx oracle.ts "$INPUT" "$@"
