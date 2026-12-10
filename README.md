# unofficial-calcom-slots-go

[![license: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8.svg)
![verified 12/12](https://img.shields.io/badge/verified-12%2F12-2ea44f.svg)
[![CI](https://github.com/pietroschiona/unofficial-calcom-slots-go/actions/workflows/ci.yml/badge.svg)](https://github.com/pietroschiona/unofficial-calcom-slots-go/actions/workflows/ci.yml)

An independent Go port of Cal.com's slot computation
(`packages/features/schedules/lib/slots.ts`), upstream `calcom/cal.com` @
`ae027bb`, MIT.

This repository is MIT; see [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Not affiliated

This is an unofficial project. It is not affiliated with, endorsed by, or
sponsored by Cal.com, Inc. Cal.com is a trademark of its owner; see
[TRADEMARKS.md](TRADEMARKS.md). Vendored upstream files keep their copyright.

## Proof at a glance

| Corpus cases | Median | Floor | Claim | Date | Host |
| --- | --- | --- | --- | --- | --- |
| 12/12 | 13.34× (20 runs) | 2.0× | about 13x | 2026-11-24 | Linux 7.0.0-43-generic x86_64, Go 1.25.1 |

Corpus cases: `./verify.sh`. Median, claim, date and host: `bench/PUBLIC.json`.
Floor: `bench/evidence/results.json`; the chart check is in [VERIFY.md](VERIFY.md).

## How verification works

```mermaid
flowchart LR
  A[input case] --> B[Go port]
  A --> C[upstream at pinned commit]
  B --> D[port output]
  C --> E[expected output]
  D --> F{byte compare}
  E --> F
  F -->|equal| G[PASS]
  F -->|different| H[FAIL]
```

Both sides receive the same scenario. The expected bytes were recorded from
the upstream TypeScript running through the pinned harness before the port
existed; the comparison is byte for byte, and the exit code is compared too
when a case records one in `testdata/expected/<case>.code`. All twelve cases
here are valid inputs and exit 0.

## Verify in five minutes

Go 1.25 or newer and Node for the oracle. The first command builds the port,
installs the pinned harness (`npm ci`) and records the toolchain state. It
needs network access; the other commands do not.

```sh
export PATH="$HOME/.local/go/bin:$PATH"
./verify.sh --setup
./verify.sh
# OK unofficial-calcom-slots-go: 12/12
```

Reproduce the expected bytes from the upstream source:

```sh
git clone https://github.com/calcom/cal.com upstream-checkout
git -C upstream-checkout checkout ae027bb70e694e2d2c44569f398d6cbcee0389b1
./verify.sh --oracle --upstream upstream-checkout
# OK unofficial-calcom-slots-go: 12/12 (oracle)
```

The oracle bind-mounts `upstream-checkout`, so keep it on a path Docker shares:
Docker Desktop shares your home directory but not `/tmp`.

Neither command changes a tracked file. `--setup` builds `port/bin/slots` and
`port/bin/bench` (gitignored), installs `bench/ts/node_modules`, and writes the
toolchain state to
`${XDG_CACHE_HOME:-$HOME/.cache}/unofficial-calcom-slots-go`. The no-flag run
compiles and runs the Go tests, so it needs a Go toolchain too.
`testdata/SHA256SUMS` records every input, expected output and vendored file.

## Use it

```go
import "github.com/pietroschiona/unofficial-calcom-slots-go/port/slots"
```

```go
in, now, err := slots.ReadScenario(raw)
out, err := slots.GetSlots(in, now)
```

Build the CLI, which reads one scenario JSON and writes one JSON line:

```sh
cd port && go build -trimpath -o bin/slots ./cmd/slots
./bin/slots ../testdata/corpus/01-basic.json
```

Invalid time zones return an error; the CLI exits 2 and writes to stderr.
There is no silent fallback.

## Performance

The benchmark runs the upstream TypeScript and the Go port on the same host.
Both build their inputs once, outside the timer, and report only the
in-process slot computation (`loop_ns`); serialization and process start-up are
excluded on both sides. The published figures are in [Proof at a glance](#proof-at-a-glance).
The method and per-case numbers are in [bench/REPORT.md](bench/REPORT.md); the
recorded medians, p95 and the acceptance floor are in `bench/evidence/results.json`,
and a fresh `./bench/run.sh` writes the per-run samples to
`bench/results.json`. Both charts are generated from that evidence by
`scripts/charts.py`; see [docs/CHARTS.md](docs/CHARTS.md).

![Measured speedup](docs/img/speedup.svg)

Measured speedup per case against upstream, with the acceptance floor; one machine, one run, not a promise.

![Latency per case](docs/img/latency.svg)

Median upstream and Go-port latency per case from the same evidence; lower is better, start-up and serialization excluded.

## Limits

- Scope is slot computation plus the dayjs arithmetic it depends on; the rest
  of Cal.com is out of scope.
- Daylight-saving transitions follow dayjs; a different timezone database is a
  known source of differences.
- The corpus is a behaviour sample of twelve scenarios, not the upstream test
  suite.
- The host Node and Go runtimes differ; only computation is compared.

## Docs map

- [PROOF.md](PROOF.md) — every claim and the command that checks it.
- [UPSTREAM.md](UPSTREAM.md) — commit, files, what was ported and what was not.
- [REVIEW.md](REVIEW.md) — what was checked, by the author, and known limits.
- [bench/REPORT.md](bench/REPORT.md) — method, per-case numbers, caveats.
- [scripts/charts.py](scripts/charts.py) — regenerates both SVGs from the evidence; `--check` detects drift.
- [docs/CHARTS.md](docs/CHARTS.md) — inputs, outputs and what the charts do not prove.
- [HISTORY.md](HISTORY.md) — dated record of verification runs.
- [LICENSE](LICENSE), [NOTICE](NOTICE), [TRADEMARKS.md](TRADEMARKS.md).
