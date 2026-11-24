# Benchmark report — Cal.com slots

Date: 2026-11-23. Machine: Linux 7.0.0-43-generic, x86_64, Node 24.22.3 with the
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

| metric | source (TypeScript) | target (Go) | ratio |
|---|---|---|---|
| median loop, 12 scenarios × 50 reps | 342.22 ms | 18.07 ms | **18.94×** |
| p95 | 357.01 ms | 18.22 ms | 19.60× |

The comparison floor is 2.0×; the run passed with 18.94×. Evidence:
`bench/evidence/results.json` (recorded run) and `bench/results.json` (repo-local
`bench/run.sh`, 18.42×, same 5-run median scheme).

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

`TZ=UTC` is part of the contract, not a convenience: dayjs' timezone plugin does
host-local arithmetic, so on a non-UTC host the upstream side produces different
instants. See `UPSTREAM.md`.

## Limits of the claim

This is a single-machine measurement of one module on twelve scenarios. It says
the Go port removes the dayjs object overhead per slot; it does not claim the
same ratio for range construction, database access or the rest of the Cal.com
stack, none of which is ported. Scenarios are small on purpose — they are a
correctness fixture first and a benchmark second.
