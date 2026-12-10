# Verify this port in 30 minutes

You need: Go 1.25 or newer, and Node 20 or newer with npm (checked on Node 24,
npm 11). The Node packages are pinned by `package-lock.json`.

1. Get the repository and enter it:
   `git clone https://github.com/pietroschiona/unofficial-calcom-slots-go`.
2. Install the reference packages and build the port once: `./verify.sh --setup`.
   `go` is not on the PATH of a stock machine; put it there with
   `export PATH="$HOME/.local/go/bin:$PATH"`.
3. Run the check: `./verify.sh`.
   Expected: `OK unofficial-calcom-slots-go: 12/12`, then `elapsed_s:`.
4. Check that the charts match the recorded evidence: `python3 scripts/charts.py --check`.
   Expected: `charts: ok` (exit 0); a mismatch exits 3 and points at the stale file.
5. Check the corpus checksums: `sha256sum -c testdata/SHA256SUMS`.
   Expected: every line ends with `OK`.
6. Reproduce the recorded slots from upstream (claim 4 in `PROOF.md`):
   `./verify.sh --oracle --upstream DIR`, where `DIR` is a checkout of
   https://github.com/calcom/cal.com at the commit in `UPSTREAM.md`.
   Expected: `OK unofficial-calcom-slots-go: 12/12 (oracle)`.
   The oracle bind-mounts `DIR`, so it must sit on a path Docker shares:
   Docker Desktop shares your home directory but not `/tmp`, and a checkout
   under `/tmp` stops with "mounts denied".
7. Read `EVIDENCE.md`: every published number has its command and the hash of the artifact it came from.

## What the check proves

The port and the pinned TypeScript reference produce the same slots on 12
documented scenarios. The speed number is in `bench/PUBLIC.json`, with the run
data in `bench/evidence/results.json`.

## If it fails

The check is fail-closed: missing Node, a different lockfile or one wrong slot
stops it with a non-zero exit. Nothing falls back silently.
