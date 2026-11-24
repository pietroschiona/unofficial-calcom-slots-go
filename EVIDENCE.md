# Evidence

Every number below has one command that reproduces it and one artifact the
number was taken from. The hash is the SHA-256 of that artifact, truncated
to 16 hex characters; recompute it with `sha256sum <artifact>` and compare
with the table. `bench/EVIDENCE.json` holds the same entries.

Host: Linux 7.0.0-43-generic x86_64, Go 1.25.1

| Claim | Command | Last run | Artifact | SHA-256 |
|---|---|---|---|---|
| about 13x | `./bench/run.sh` | 2026-11-24 | `bench/evidence/results.json` | `826d947a1f81a389` |
| 12/12 corpus cases identical | `./verify.sh` | 2026-11-24 | `testdata/SHA256SUMS` | `d527733934ce56e2` |

Reproduce from a clean clone; no cache, no absolute path.

