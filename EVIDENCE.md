# Evidence

Every number below has one command and one artifact. The hash is the SHA-256
of the artifact, truncated to 16 hex characters; if the artifact changes
without the manifest being updated, `scripts/build-evidence.py --check` fails.

Host: Linux 7.0.0-43-generic x86_64, Go 1.25.1

| Claim | Command | Last run | Artifact | SHA-256 |
|---|---|---|---|---|
| about 18x | `./bench/run.sh` | 2026-11-24 | `bench/evidence/results.json` | `8ecb179c3f2b901f` |
| 12/12 corpus cases identical | `./verify.sh` | 2026-11-24 | `testdata/SHA256SUMS` | `d527733934ce56e2` |

Reproduce from a clean clone; no cache, no absolute path.

