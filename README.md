# unofficial-calcom-slots-go

An independent Go port of Cal.com's slot computation
(`packages/features/schedules/lib/slots.ts`). Given availability ranges, an
event length, a booking notice and a few knobs, it returns the bookable start
times as absolute instants — without dayjs, Node or the Cal.com app.

- Upstream: `calcom/cal.com` @ `ae027bb70e694e2d2c44569f398d6cbcee0389b1`, MIT.
- Port: MIT, see `LICENSE` and `NOTICE`.
- What was ported, what was left out, known deviations: `UPSTREAM.md`.
- Trademark policy: `TRADEMARKS.md`.

## Layout

```
port/           Go implementation, no third-party dependencies
  slots/        slots.go — getSlots; scenario.go — fixture format
  cmd/slots/    CLI: scenario JSON → one JSON line of slots
  cmd/bench/    in-process loop benchmark
bench/ts/       upstream TypeScript (vendored verbatim), dayjs harness, oracle, bench
testdata/       frozen scenarios and upstream-generated expectations
```

## Verify

```
cd port && go test ./...
go build -trimpath -o bin/slots ./cmd/slots
./bin/slots ../../testdata/corpus/01-basic.json
```

Every expectation in `testdata/expected/` was produced by the vendored upstream
TypeScript running through `bench/ts/oracle.ts`, never by the Go code. The
harness pins dayjs 1.11.4, zod 3.25.76 and tsx 4.20.3 in `package-lock.json`.

## Benchmark

```
make install   # npm ci for the oracle harness
./bench/run.sh
```

Both sides run the same twelve scenarios 50 times and report their own
in-process loop time (`loop_ns`), so process start-up is excluded. The measured
ratio on this machine is in `bench/REPORT.md`; factory evidence is in
`bench/evidence/results.json`.

## Licence

MIT, like the upstream project. Vendored upstream files keep their copyright;
see `NOTICE`. Cal.com is a trademark of Cal.com, Inc.; this project is not
affiliated with it.
