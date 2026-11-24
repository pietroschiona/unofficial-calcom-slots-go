# Benchmark report — Cal.com slots

Date: 2026-11-24. Machine: Linux 7.0.0-43-generic, x86_64, Node 24.22.3 with the
pinned harness in `bench/ts` (dayjs 1.11.4, zod 3.25.76, tsx 4.20.3), host
clock pinned to `TZ=UTC`.

## What is compared

Both sides receive the same twelve scenarios (`testdata/corpus`) and run 50
repetitions per measured loop. Each side builds its inputs **once, outside the
timer**, then times only the slot computation and prints `loop_ns` as JSON:
TypeScript times `getSlots` over pre-built Dayjs inputs, Go times `GetSlots`
over parsed inputs. Input building, serialization, process start-up and module
loading are outside the measured window on both sides.

Both sides report a `checksum` (slots emitted × repeat). `bench/run.sh` fails if
the two checksums differ, so the ratio is computed on identical work. The
recorded run reports `2750` (55 slots per round × 50 repetitions).

## Result

Recorded run: 2 warmup runs per side, then 20 measured runs per side,
alternating order.

| metric | source (TypeScript) | target (Go) | ratio |
|---|---|---|---|
| median loop, 12 scenarios × 50 reps | 310.21 ms | 23.25 ms | **13.34×** |
| p95 | 331.73 ms | 27.34 ms | 12.13× |

The comparison floor is 2.0×; the run passed with 13.34×. Evidence:
`bench/evidence/results.json` (recorded run, with the per-run samples). A local
`./bench/run.sh` writes its own run to `bench/results.json`.

**Correction (2026-11-24).** An earlier recording reported 18.33×. That harness
timed `getSlotItems`, which also built the Dayjs inputs and serialized every
slot on the TypeScript side, while the Go side timed `GetSlots` alone. The two
sides were not doing the same work, so the 18.33× figure is withdrawn; this
report replaces it with the fair measurement above.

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

Canonical claim (source: `bench/PUBLIC.json`): **about 13×**.
