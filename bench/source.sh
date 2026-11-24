#!/usr/bin/env bash
# Runs the upstream TypeScript getSlots inside the pinned harness.
# TZ=UTC is part of the contract: dayjs' timezone plugin does host-local
# arithmetic, so the oracle only reproduces the upstream result on UTC hosts.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
INPUT="$(realpath "${1:?input}")"
REPEAT="${2:?repeat}"
cd "$REPO/bench/ts"
TZ=UTC exec ./node_modules/.bin/tsx bench.ts "$INPUT" "$REPEAT"
