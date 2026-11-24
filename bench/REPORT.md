# Benchmark report — Cal.com slots

Date: 2026-11-24. Machine: Linux 7.0.0-43-generic, x86_64, Node 24.22.3 with the
pinned harness in `bench/ts` (dayjs 1.11.4, zod 3.25.76, tsx 4.20.3), host
clock pinned to `TZ=UTC`.

## What is compared

Both sides run the same twelve scenarios (`testdata/corpus`) 50 times per run.
Each side times only its own in-process loop and prints `loop_ns` as JSON:
TypeScript times `getSlots` over pre-built scenario objects, Go times `GetSlots`
over the same parsed inputs. Process start-up, `npm`/`npx` and module loading are
outside the measured window on both sides.

Both report `checksum` 2750 (slots emitted × repeat), so the two sides are
compared on identical work; `bench/ts/bench.ts` exits non-zero if the checksum
drifts from the pre-computed slot count.

## Result

Recorded run: 2 warmup runs per side, then 20 measured runs per side,
alternating order.

| metric | source (TypeScript) | target (Go) | ratio |
|---|---|---|---|
| median loop, 12 scenarios × 50 reps | 335.20 ms | 18.29 ms | **18.33×** |
| p95 | 348.75 ms | 19.27 ms | 18.10× |

The comparison floor is 2.0×; the run passed with 18.33×. Evidence:
`bench/evidence/results.json` (recorded run). A local `./bench/run.sh` writes
its own run to `bench/results.json`. An earlier 10-run series measured 18.94×,
so the claim is "about 18×", not a decimal to chase.

## Why the Go side is faster here

The upstream loop spends its time in dayjs: every slot start is a Dayjs object,
`add`/`minute`/`isAfter` round-trip through getters and offset bookkeeping, and
`startOf("hour")` re-parses a formatted string. The Go port keeps each candidate
as a wall-clock `time.Time` plus a pinned offset (a value type, no allocation per
step) and never formats a string inside the loop except the dedupe key. No
corpus-specific shortcut, caching or lookup table was added.

## How to reproduce

```
make install     # npm ci in bench/ts
./bench/run.sh
```

Canonical claim (source: `bench/PUBLIC.json`): **about 18×**.
