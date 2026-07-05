# Third-Party Notices

This project depends on Go modules and their transitive dependencies. The exact
dependency graph and module checksums are recorded in `go.mod` and `go.sum`.

## Release-Critical Dependency Versions

These dependencies are called out because they affect the release cryptography,
credential-storage, or desktop-runtime surface. Keep this table synchronized
with `go.mod` and `go.sum`; `scripts/check-crypto-dependency-metadata.sh`
enforces the recorded module versions.

| Module | Version | License | Release use |
| --- | --- | --- | --- |
| `fyne.io/fyne/v2` | `v2.7.4` | BSD 3-Clause License | Desktop GUI toolkit |
| `github.com/ProtonMail/go-crypto` | `v1.4.1` | BSD 3-Clause License | OpenPGP packet handling |
| `github.com/ProtonMail/gopenpgp/v3` | `v3.4.1` | MIT License | High-level OpenPGP operations |
| `github.com/cloudflare/circl` | `v1.6.3` | BSD 3-Clause License | X25519/ECC support |
| `github.com/zalando/go-keyring` | `v0.2.8` | MIT License | Platform credential vault integration |
| `golang.org/x/crypto` | `v0.51.0` | BSD 3-Clause License | Argon2id and PBKDF2 |
| `golang.org/x/image` | `v0.41.0` | BSD 3-Clause License | Image decoding and rendering support |
| `golang.org/x/net` | `v0.55.0` | BSD 3-Clause License | Networking support |

## Redistribution

Redistributions must preserve the license notices required by each dependency.
When any release-critical module version changes, update this file in the same
change and rerun `scripts/check-crypto-dependency-metadata.sh`.
