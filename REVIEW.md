# Review

## Automated review — 2026-11-24

Reviewer: **Codex CLI 0.172.0**, run as `codex exec --sandbox read-only`,
model `opencode-go/deepseek-v4.1-flash`. This is an **automated** reviewer, not
a human: no person has signed this repository, and nothing here should be read
as a human endorsement. The agent could read files and run commands but not
modify the tree.

Command, for anyone re-running it: `scripts/independent-review.sh <repo> <out>`
in the private factory, or directly
`codex exec -s read-only -C . "<the review prompt>"`. Reproducing the *checks*
needs only `./verify.sh`.

Scope: the working tree, the port, corpus and gate, the benchmark scripts and
evidence, the documentation claims, and the CI configuration.

Limits: the sandbox had no writable build cache, no Docker socket and no
network, so the agent did not run `go test`, `go vet`, `./verify.sh`, the
negative gate or the benchmark end to end; it used the prebuilt binary and the
recorded artifacts. It also could not fetch the pinned upstream commit, so the
oracle run it did proves parity with the vendored files, not with GitHub.

### What the reviewer found, and what was done

1. **High — upstream licence unverified.** The reviewer could not reach GitHub
   and read public announcements suggesting Cal.com had left MIT, so it
   flagged the licence claim as unsupported.
   **Closed with evidence**: `UPSTREAM.md` now records the check and its
   result. `curl -fsSL https://raw.githubusercontent.com/calcom/cal.com/ae027bb70e694e2d2c44569f398d6cbcee0389b1/LICENSE | sha256sum`
   returns `95f3d2c4…`, byte-identical to this repository's `LICENSE`. The
   claim is about the pinned commit, not about later revisions.
2. **High — the benchmark compared different work.** The TypeScript side timed
   `getSlotItems` (input building + serialization included) while Go timed
   `GetSlots` alone, inflating the ratio.
   **Fixed**: `bench/ts/run.ts` exports `prepare` and `compute`; both sides now
   build inputs once, outside the timer, and time only the slot computation.
   The fair recorded run is **13.34×**, not 18.33×; `bench/REPORT.md` states the
   correction and the old figure is withdrawn everywhere. `bench/run.sh` also
   fails when the two sides' checksums differ, so the ratio is computed on
   identical work.
3. **Medium — out-of-office output was not faithful outside the corpus.**
   Narrow Go structs dropped unknown `fromUser`/`toUser` fields, invented
   `displayName: null`, and omitted `showNotePublicly: null`.
   **Fixed**: the user objects and `showNotePublicly` are kept as raw JSON from
   the input, compacted, so unknown fields survive and present keys stay
   present; `notes` still requires a truthy `showNotePublicly`, as upstream
   does. `port/slots/slots_test.go` pins both behaviours; the corpus stays
   12/12.
4. **Medium — the evidence manifest named things that do not exist.** It
   referenced `scripts/build-evidence.py`, which is not in the repository, and
   implied that `./bench/run.sh` writes `bench/evidence/results.json`.
   **Fixed**: `EVIDENCE.md` now says the command reproduces the claim and the
   artifact is the recorded run the number came from; the hash is recomputed by
   hand with `sha256sum`.
5. **Medium — the gate could accept a stale binary, and `HEAD` was not the
   reviewed tree.** `verify.sh` checked only `HEAD` and the binary hash, not
   the sources; the tree was dirty during the review.
   **Fixed**: `verify.sh --setup` records a SHA-256 of every tracked Go source
   plus `go.mod`, and the gate fails when the sources change without a new
   setup. The changes reviewed here are committed; a clone of `HEAD` is the
   reviewed tree. The README's "including the exit code" is accurate in
   mechanism: `verify.sh` compares `<case>.code` when present; all twelve
   corpus cases are valid inputs and exit 0, so no `.code` file exists.

## Checked

- Every corpus case is byte-compared, including the exit code when a case
  records one.
- The oracle imports the vendored `slots.ts` unchanged and reproduces all
  twelve expected outputs.
- The baseline clock is pinned to `TZ=UTC`; the port fails closed on an invalid
  time zone (exit 2).
- The port uses only the Go standard library.
- Expected outputs are never produced by the Go code (`UPSTREAM.md`).

## Known limits

- The corpus is a behaviour sample, not the upstream test suite.
- Out-of-office fields are copied as JSON, not modelled as Go types; a caller
  that wants to inspect them must decode them itself.
- The benchmark number is local to one machine and one corpus, and the recorded
  run is the one in `bench/evidence/results.json`.
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` and `./verify.sh --oracle --upstream DIR` are the commands a
reviewer runs first. If either fails, the claim in `PROOF.md` does not hold.
`./scripts/verify-negative.sh` proves the gate can fail.
