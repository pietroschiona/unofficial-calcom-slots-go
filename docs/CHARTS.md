# The benchmark charts

Two SVGs in `docs/img/` are generated, not drawn by hand:

- `speedup.svg` — measured speedup per recorded case, with the acceptance floor.
- `latency.svg` — median upstream and Go-port latency per recorded case.

## Input and output

`python3 scripts/charts.py` reads `bench/evidence/results.json` and checks it
against `bench/PUBLIC.json`, then writes both SVGs into `docs/img/`. It uses
only the Python standard library and the repository root is resolved from the
script location, so the command works from any directory.

The rule is simple: **no number in the SVG is typed by hand**. Case names,
order, medians, run counts, warmup, metric and the acceptance floor all come
from `bench/evidence/results.json`. The generator fails closed (exit 2) if the
evidence is missing, incomplete or inconsistent with `bench/PUBLIC.json`; there
is no fallback value.

## Check for drift

```sh
python3 scripts/charts.py --check
# charts: ok   (exit 0)
```

`--check` regenerates both files in a temporary directory and compares the
bytes with the committed SVGs. On the first difference it prints
`charts: FAIL docs/img/<name>.svg (run: python3 scripts/charts.py)` and exits 3.
It never writes into the repository. The same check runs in CI and in
`make verify`, so an edited SVG or stale data cannot pass silently.

## After a new measurement

Run `make charts` (or `python3 scripts/charts.py`), then commit the regenerated
SVGs together with the new `bench/evidence/results.json`. If only the evidence
changes and the SVGs are not regenerated, `--check` fails with exit 3. Run
`make charts-check` before committing.

## Why a fixed light surface

Both charts use an opaque white background and dark text, with no media query
for dark mode. GitHub renders an embedded image in a context the page theme
does not reliably reach; a fixed, high-contrast light card stays legible in
both themes. Series colours are constant: orange for upstream, blue for the Go
port, grey only for the reference floor and secondary text.

## What the charts do not prove

They report one machine and one recorded measurement, summarised as a median
of the runs; they are not a promise of speedup on a different host, input or
version. Latency excludes process start-up and serialization on both sides.
The raw samples and the method are in `bench/evidence/results.json` and
`bench/REPORT.md`; the published claim is in `bench/PUBLIC.json`.

## Unit tests

`make charts-test` runs `tests/test_charts.py`: fractional tick labels, the
fail-closed axis, and byte-identical output across two builds. CI runs it.
