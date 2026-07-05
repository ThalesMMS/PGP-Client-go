# PGP Client Go Release Test Matrix

Snapshot date: 2026-07-05.

This document is the release test specification for the macOS signed candidate.
Automated coverage comes from Go tests, the macOS package gates and release
script dry-runs. Manual gates are executed through
`docs/MANUAL_TESTING_GUIDE.md` because Finder, Quick Look, Thumbnail, Services,
Share and Gatekeeper behavior depends on installed macOS state.

Status values:

- Covered: automated coverage or a manual gate exists.
- Partial: the source/package contract is covered, but signed runtime evidence
  is still required.
- Gap: no release signal exists yet.

| Feature Area | Flow | Coverage Type | Test Location | Status |
| --- | --- | --- | --- | --- |
| Key Management | Generate, import, export, delete, expiration, revocation, trust and fingerprint review | Automated + Manual Gate | `go test -tags ci ./internal/pgp ./internal/ui`; `docs/MANUAL_TESTING_GUIDE.md` IDs `CORE-KEY-1.1` through `CORE-KEY-1.4` | Covered |
| Encryption/Decryption | Text, files, clipboard, password mode, signer attribution and atomic output behavior | Automated + Manual Gate | `go test -tags ci ./internal/pgp ./internal/ui`; `docs/MANUAL_TESTING_GUIDE.md` IDs `CORE-ENCDEC-1.1` through `CORE-ENCDEC-1.3` | Covered |
| Signing/Verification | Detached, inline and cleartext signing and verification for text and files | Automated + Manual Gate | `go test -tags ci ./internal/pgp ./internal/ui`; `docs/MANUAL_TESTING_GUIDE.md` IDs `CORE-SIGNVERIFY-1.1` through `CORE-SIGNVERIFY-1.2` | Covered |
| Services Menu | Selected-text Encrypt, Decrypt and Sign through macOS Services | Automated source contract + Manual Gate | `make validate-macos`; `docs/MANUAL_TESTING_GUIDE.md` ID `CORE-SVC-1.1` | Partial |
| Backup/Restore | Encrypted and unencrypted backup creation, restore and MacPGP backup import compatibility | Automated + Manual Gate | `go test -tags ci ./internal/pgp`; `docs/MANUAL_TESTING_GUIDE.md` ID `CORE-BACKUP-1.1` | Covered |
| Keyserver | Search, import, refresh, upload, HTTPS default and HTTP opt-in behavior | Automated + Manual Gate | `go test -tags ci ./internal/pgp ./internal/ui`; `docs/MANUAL_TESTING_GUIDE.md` ID `CORE-KEYSERVER-1.1` | Covered |
| Finder Sync Extension | Context actions, encrypted-file filtering, app discovery and failure forwarding | Automated source/package contract + Manual Gate | `make validate-macos`; `docs/MANUAL_TESTING_GUIDE.md` IDs `EXT-FINDER-1.1` through `EXT-FINDER-1.3` | Partial |
| Quick Look Extension | Metadata-only encrypted-file preview with recipient key IDs and no decrypt UI | Automated source/package contract + Manual Gate | `make validate-macos`; `docs/MANUAL_TESTING_GUIDE.md` IDs `EXT-QL-1.1` through `EXT-QL-1.2` | Partial |
| Thumbnail Extension | Encrypted-file thumbnail rendering and non-encrypted OpenPGP fallback behavior | Automated source/package contract + Manual Gate | `make validate-macos`; `docs/MANUAL_TESTING_GUIDE.md` IDs `EXT-THUMB-1.1` through `EXT-THUMB-1.2` | Partial |
| Share Extension | Share-sheet discovery, recipient search, helper encryption and collision-safe `.gpg` output | Automated source/package contract + Manual Gate | `make validate-macos`; `docs/MANUAL_TESTING_GUIDE.md` IDs `EXT-SHARE-1.1` through `EXT-SHARE-1.3` | Partial |
| Shared App Group | Public-only `keys.pgp` projection under the signed App Group container | Automated + Signed Runtime Gate | `go test -tags ci ./internal/pgp`; `make validate-macos-runtime`; `docs/MANUAL_TESTING_GUIDE.md` ID `EXT-CROSS-1.1` | Partial |
| Signed Runtime | Codesign, entitlements, Gatekeeper, plug-in discovery and Share helper smoke | Signed Runtime Gate + Evidence Capture + Manual Sign-Off | `scripts/macos/validate-signed-runtime.sh`; `scripts/macos/capture-release-evidence.sh`; `docs/MANUAL_TESTING_GUIDE.md` IDs `RUNTIME-1.1` through `RUNTIME-1.3` | Partial |
| App Store Readiness | Privacy/export answers, screenshots, listing copy and extension-copy gate | Manual Gate + Automated Guide Check | `scripts/check-manual-testing-guide.sh`; `docs/APP_STORE_LISTING.md`; `docs/DATA_FLOW_AUDIT.md`; `docs/APP_PRIVACY_DISCLOSURE.md`; `docs/APP_PRIVACY_ANSWERS.md`; `docs/PRIVACY_POLICY_VERIFICATION.md`; `docs/EXPORT_COMPLIANCE.md`; `docs/APP_STORE_ASSETS.md`; `docs/PRIVACY_COMPLIANCE.md`; `docs/MANUAL_TESTING_GUIDE.md` IDs `STORE-1.1` through `QA-SIGNOFF` | Partial |

## Automated Release Signal

Run these before manual release sign-off:

```bash
scripts/pre-push
go test -count=1 -tags ci ./...
go vet -tags ci ./...
scripts/check-hardcoded-ui-strings.sh
scripts/check-localization-parity.sh
scripts/check-crypto-dependency-metadata.sh
make build-ci
scripts/macos/check-release-entitlements.sh --source
scripts/macos/check-quicklook-scope.sh
scripts/macos/check-sensitive-state-lock.sh
scripts/check-streaming-file-paths.sh
scripts/macos/check-darwin-bridge-boundaries.sh
scripts/macos/check-extension-scope-consistency.sh
scripts/macos/check-shareextension-in-release.sh
scripts/check-manual-testing-guide.sh
make validate-macos
scripts/macos/check-release-contents.sh --app "PGP Client.app"
make validate-macos-release
go test ./tools/check-macos-release-scripts -count=1
scripts/check-screenshots.sh app-store-assets/screenshots
git diff --check
```

`scripts/pre-push` mirrors the fast local guardrails used before release work is
pushed. Set `PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS=1` when the push should include
the full Go test suite, and `PGP_CLIENT_GO_PRE_PUSH_RUN_PACKAGE=1` when the push
should also run `make validate-macos`.

Run this against the signed candidate on macOS:

```bash
make validate-macos-runtime
make capture-macos-release-evidence
```

For archived Share Extension helper execution and Gatekeeper evidence, capture a
release evidence bundle with a disposable plaintext file and a known recipient
fingerprint:

```bash
scripts/macos/capture-release-evidence.sh \
  --app "PGP Client.app" \
  --output-dir build/release-evidence/PGP-Client-Go-CANDIDATE \
  --shared-container "$HOME/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared" \
  --share-smoke-recipient RECIPIENT_FINGERPRINT \
  --share-smoke-input /path/to/disposable-smoke-input.txt
```

## Manual Gates

Manual gates remain required for the extension and App Store rows because they
depend on system settings, Launch Services, Finder state, Quick Look caching,
the macOS share sheet, user-selected file sandbox grants and signed-candidate
installation state that local source checks cannot fully prove.
