# Review

## Status

Self-review by the author. No independent reviewer has signed this repository.
What follows is what was checked, not an endorsement by a third party.

## Checked

- Every branch of `getSlots` that the corpus reaches is exercised by at least
  one scenario, and every scenario is byte-compared.
- The oracle runs the vendored upstream files unchanged; their SHA-256 values
  match the pinned commit (`bench/evidence/upstream-check.log`). The one local
  shim, `lib-sentryWrapper.ts`, is documented and excluded from the pin.
- The harness versions are pinned in `bench/ts/package.json` and
  `package-lock.json`, and both files are covered by
  `testdata/SHA256SUMS`.
- The port uses only the Go standard library.
- Expected outputs are never produced by the Go code (`UPSTREAM.md`).

## Known limits

- The corpus is a behaviour sample, not the upstream test suite.
- `TZ=UTC` is part of the contract; on a non-UTC host the upstream side
  produces different output, as documented.
- The benchmark number is local to one machine and one corpus.
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` and `./verify.sh --oracle --upstream DIR` are the commands a
reviewer runs first. If either fails, the claim in `PROOF.md` does not hold.
