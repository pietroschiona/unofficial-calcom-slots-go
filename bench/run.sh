#!/usr/bin/env bash
# Serialized local benchmark: upstream TypeScript getSlots vs the Go port.
# Both sides report an in-process loop time (loop_ns), so process start-up is
# excluded. The claim is valid only for this machine.
#
# Failure is loud: a failed run or a speedup below the floor exits non-zero.
# The floor is a claim check, not a statistic.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="${HOME}/.local/go/bin:${PATH}"
export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off
if [ ! -x bench/ts/node_modules/.bin/tsx ]; then
  echo "bench: bench/ts/node_modules missing; run make install first" >&2
  exit 1
fi
(cd port && go build -trimpath -o bin/bench ./cmd/bench)
python3 - <<'PY'
import json, os, platform, statistics, subprocess
from pathlib import Path

REPEAT = 50
RUNS = 20
WARMUP = 2
MIN_SPEEDUP = float(os.environ.get("MIN_SPEEDUP", "2.0"))
CASES = ["testdata/corpus"]
SOURCE = ["sh", "./bench/source.sh", "{case}", str(REPEAT)]
TARGET = ["./port/bin/bench", "{case}", str(REPEAT)]

def scenarios(case):
    return len(sorted(Path(case).glob("*.json")))

def percentile(values, pct):
    ordered = sorted(values)
    if len(ordered) == 1:
        return ordered[0]
    rank = (len(ordered) - 1) * pct / 100
    low = int(rank)
    high = min(low + 1, len(ordered) - 1)
    weight = rank - low
    return ordered[low] * (1 - weight) + ordered[high] * weight

def measure(cmd):
    """Return (seconds, checksum); the checksum must match on both sides."""
    proc = subprocess.run(cmd, capture_output=True, text=True, timeout=600)
    if proc.returncode != 0:
        raise SystemExit(f"failed: {cmd}\n{proc.stderr}")
    for line in reversed(proc.stdout.splitlines()):
        line = line.strip()
        if line.startswith("{"):
            payload = json.loads(line)
            value = payload.get("loop_ns")
            if isinstance(value, (int, float)) and value > 0:
                return value / 1e9, payload.get("checksum")
    raise SystemExit(f"no loop_ns in output: {cmd}")

def measured(cmd):
    seconds, checksum = measure(cmd)
    return seconds, checksum

results = []
for case in CASES:
    source = [c.replace("{case}", case) for c in SOURCE]
    target = [c.replace("{case}", case) for c in TARGET]
    for _ in range(WARMUP):
        measure(source); measure(target)
    checksums = set()
    src, tgt = [], []
    for i in range(RUNS):
        if i % 2 == 0:
            a, ca = measured(source); b, cb = measured(target)
        else:
            b, cb = measured(target); a, ca = measured(source)
        src.append(a); tgt.append(b)
        checksums.update([ca, cb])
    if len(checksums) != 1 or None in checksums:
        raise SystemExit(f"{case}: checksum mismatch between sides: {sorted(checksums, key=str)}")
    s_med, t_med = statistics.median(src), statistics.median(tgt)
    results.append({
        "case": Path(case).name,
        "metric": "loop_ns",
        "scenarios": scenarios(case),
        "checksum": checksums.pop(),
        "repeat": REPEAT,
        "source_median_s": s_med,
        "target_median_s": t_med,
        "source_p95_s": percentile(src, 95),
        "target_p95_s": percentile(tgt, 95),
        "speedup": s_med / t_med if t_med else float("inf"),
        "speedup_p95": (percentile(src, 95) / percentile(tgt, 95)) if tgt else float("inf"),
        "source_samples_s": src,
        "target_samples_s": tgt,
    })

overall = statistics.median(r["speedup"] for r in results)
overall_p95 = statistics.median(r["speedup_p95"] for r in results)
payload = {
    "ok": overall >= MIN_SPEEDUP,
    "minimum_speedup": MIN_SPEEDUP,
    "runs": RUNS,
    "warmup": WARMUP,
    "metric": "loop_ns",
    "overall_speedup": overall,
    "overall_speedup_p95": overall_p95,
    "machine": {"platform": platform.platform(), "python": platform.python_version()},
    "results": results,
}
Path("bench/results.json").write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
print(json.dumps(payload, indent=2))

if overall < MIN_SPEEDUP:
    raise SystemExit(f"bench: median speedup {overall:.2f}x is below the {MIN_SPEEDUP:.1f}x floor")
PY
