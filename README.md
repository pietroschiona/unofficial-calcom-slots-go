# unofficial-calcom-slots-go

An independent Go port of Cal.com's slot computation
(`packages/features/schedules/lib/slots.ts`), upstream `calcom/cal.com` @
`ae027bb`, MIT.

This repository is MIT; see [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Not affiliated

This is an unofficial project. It is not affiliated with, endorsed by, or
sponsored by Cal.com, Inc. Cal.com is a trademark of its owner; see
[TRADEMARKS.md](TRADEMARKS.md). Vendored upstream files keep their copyright.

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
existed; the comparison is byte for byte, including the exit code.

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

Neither command edits the repository. `--setup` writes only to
`${XDG_CACHE_HOME:-$HOME/.cache}/unofficial-calcom-slots-go` and to
`bench/ts/node_modules`. `testdata/SHA256SUMS` records every input, expected
output and vendored file.

## Use it

```go
import "github.com/pietroschiona/unofficial-calcom-slots-go/slots"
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

The benchmark runs the upstream TypeScript and the Go port on the same host,
both reporting their own in-process loop time (`loop_ns`) so process startup is
excluded. On the development machine the recorded 20-run median is **18.33×**;
repeated runs have landed between **18.3× and 18.9×**. Treat the claim as
**about 18×**. The numbers and raw samples are in
[bench/REPORT.md](bench/REPORT.md) and `bench/evidence/results.json`.

![Measured speedup](docs/img/speedup.svg)

Treat the number as one machine, one run, not a promise.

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
- [HISTORY.md](HISTORY.md) — dated record of verification runs.
- [LICENSE](LICENSE), [NOTICE](NOTICE), [TRADEMARKS.md](TRADEMARKS.md).
