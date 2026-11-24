# Verify this port in 30 minutes

You need: Go 1.25 or newer, and Node 20 with npm. The Node packages are pinned
by `package-lock.json`.

1. Get the repository and enter it: `git clone <repository-url>`.
2. Install the reference packages and build the port once: `./verify.sh --setup`.
3. Run the check: `./verify.sh`.
   Expected: `OK unofficial-calcom-slots-go: 12/12`, then `elapsed_s:`.
   If `go` is not on your PATH, put it there first:
   `export PATH="$HOME/.local/go/bin:$PATH"`.
4. Check the corpus checksums: `sha256sum -c testdata/SHA256SUMS`.
   Expected: every line ends with `OK`.
5. Read `EVIDENCE.md`: every published number has its command and the hash of the artifact it came from.

## What the check proves

The port and the pinned TypeScript reference produce the same slots on 12
documented scenarios. The speed number is in `bench/PUBLIC.json`, with the run
data in `bench/evidence/results.json`.

## If it fails

The check is fail-closed: missing Node, a different lockfile or one wrong slot
stops it with a non-zero exit. Nothing falls back silently.
