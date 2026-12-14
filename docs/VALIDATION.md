# Delivery Validation

The module requires Go 1.26.12 or newer. The macOS arm64 validation
recorded below used Go 1.26.4 before this requirement changed.

Completed successfully:

```bash
go mod tidy
go fmt ./...
go vet -tags ci ./...
go test -tags ci ./...
go test -race -tags ci ./...
go build -trimpath -tags ci ./cmd/pgp-client
go build -trimpath ./cmd/pgp-client-cli
go run fyne.io/tools/cmd/fyne@v1.7.2 package --tags ci --src ./cmd/pgp-client
```

A CLI smoke test was also run with an isolated configuration directory:

1. generated two RSA 2048 keys;
2. listed JSON and selected by fingerprint;
3. encrypted for Bob with Alice's signature;
4. decrypted and validated the embedded signature;
5. created and verified a detached signature;
6. created a backup;
7. restored into an empty keyring and confirmed two keys.

The suite also covers correct recipient selection during streaming decryption, symmetric files without attempts to unlock unrelated keys, fallback after a stale vault secret, generation rollback when the vault fails and routing of files received by the GUI.
It also covers the extension-oriented `share-encrypt` path that encrypts a file
from a public-only key bundle without opening the app's canonical key store.

The native Linux GUI link was not run in this container because OpenGL/X11 development headers were unavailable. Fyne's `ci` tag validates all UI composition with the in-memory driver, including rendering the five pages. For distribution, run `make build` and `make package` on a system with the native dependencies described in the README.

Before pushing release-sensitive work, run the local quality gate:

```bash
scripts/pre-push
```

It checks Go formatting/vet, hard-coded UI strings, localization catalog parity,
screenshot manifest structure, crypto dependency notices, release entitlement
source, Quick Look scope, sensitive-state lock registration, streaming file
paths, Darwin bridge boundaries, shipped extension scope and the manual testing
guide. Set `PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS=1` to include
`go test -count=1 -tags ci ./...`, and set
`PGP_CLIENT_GO_PRE_PUSH_RUN_PACKAGE=1` to include `make validate-macos`.

On macOS, run the native package gate before distribution:

```bash
scripts/macos/check-release-entitlements.sh --source
scripts/check-crypto-dependency-metadata.sh
scripts/macos/check-quicklook-scope.sh
scripts/macos/check-sensitive-state-lock.sh
scripts/check-localization-parity.sh
scripts/check-streaming-file-paths.sh
scripts/macos/check-darwin-bridge-boundaries.sh
scripts/macos/check-extension-scope-consistency.sh
scripts/macos/check-shareextension-in-release.sh
scripts/check-manual-testing-guide.sh
make validate-macos
make validate-macos-release
make validate-macos-runtime
make capture-macos-release-evidence
```

The full release test specification is in
[`docs/RELEASE_TEST_MATRIX.md`](RELEASE_TEST_MATRIX.md). Manual gates that
depend on installed system state, Finder, Quick Look, Thumbnail, Share, Services
or App Store decisions are tracked in
[`docs/MANUAL_TESTING_GUIDE.md`](MANUAL_TESTING_GUIDE.md).

`make validate-macos` compiles the non-`ci` AppKit bridge, runs the shared
public-key projection, Finder Sync queued-error startup delivery, multi-file
plaintext and encrypted initial-open routing and single- and multi-file Share
handoff-consumption regression tests, the public-bundle encryption primitive
used by Share Extension helper encryption, checks the native extension scaffold
manifests, Swift-typechecks the Finder Sync, Quick Look, Thumbnail and Share
scaffold sources, validates that Finder Sync forwards open failures through the
shared App Group error queue and filters Decrypt actions to encrypted Finder
selections, validates that Quick Look uses the localized
metadata-preview surface with bounded recipient key ID extraction, validates
that Thumbnail renders only encrypted OpenPGP files and validates that Share uses the App Group
searchable recipient-picker, localized error states, non-blocking provider
file/data fallback loading and bundled `share-encrypt` helper source contract,
checks the canonical entitlement manifest with
`scripts/macos/check-release-entitlements.sh --source`, runs
`scripts/macos/check-quicklook-scope.sh` to keep Quick Look metadata-only and
docs free of positive in-preview decryption claims, runs
`scripts/check-crypto-dependency-metadata.sh` to keep release-critical crypto
and credential dependency notices synchronized with `go.mod`/`go.sum`, runs
`scripts/macos/check-sensitive-state-lock.sh` to ensure visible password fields
are registered for lock clearing, runs `scripts/check-streaming-file-paths.sh`
to keep file-mode crypto on bounded path streaming, runs
`scripts/macos/check-darwin-bridge-boundaries.sh` to keep Objective-C/cgo
bridges constrained to Darwin+cgo files with CI fallbacks where needed, runs
`scripts/macos/check-extension-scope-consistency.sh` to keep the shipped
extension docs aligned with the entitlement manifest, runs
`scripts/macos/check-shareextension-in-release.sh` to keep the Share Extension
and bundled helper in the release packaging contract, builds unsigned executable
`.appex` bundles for those four surfaces, verifies their Mach-O executable type, packages
`PGP Client.app`, runs `scripts/macos/check-release-contents.sh` to verify the
main app `PrivacyInfo.xcprivacy`, `pgp-client-cli` under `Contents/Helpers`,
all four extension bundles under `Contents/PlugIns`, their executable payloads,
Info.plists, privacy manifests and localized resources, and verifies the
generated `NSServices` entries for selected-text Encrypt, Decrypt and Sign.

`make validate-macos-release` runs
`scripts/check-crypto-dependency-metadata.sh`,
`scripts/check-manual-testing-guide.sh` and the release-script dry-run tests.
The dependency metadata guard keeps `THIRD_PARTY_NOTICES.md` aligned with
`go.mod` and `go.sum`. The manual-guide checker keeps QA sign-off, execution
tracking and required manual gate blocks aligned with the release matrix. The
dry-run tests create a fake app bundle and confirm
`scripts/macos/sign-release.sh` signs the embedded Share encryption helper and
four embedded `.appex` bundles with their target entitlements before signing the
main app, and emits the expected notarytool, stapler and Gatekeeper assessment
commands when a notary profile is configured. The dry-run coverage also checks
the compressed DMG creation, notarization, stapling and Gatekeeper assessment
branch. The non-dry-run tests use fake signing tools to confirm a missing
`MACOS_SIGN_IDENTITY` fails before any `codesign` invocation. The same
release-script test package also checks that the manual release test matrix and
guide keep the signed-runtime, extension, App Group and final QA sign-off gates
documented.

`make validate-macos-runtime` must be run against a signed candidate on macOS.
It verifies the app, embedded helper and embedded extensions with `codesign`,
asserts the expected sandbox, App Group, file-access and network entitlements,
runs Gatekeeper assessment, asserts `pluginkit` and `qlmanage` discovery for
Finder Sync, Share, Quick Look and Thumbnail surfaces, and checks that the App
Group container contains a non-empty `keys.pgp` projection. Use
`PGP_CLIENT_GO_APP_GROUP_CONTAINER` or `--shared-container PATH` when validating
an isolated test container. To prove the signed Share helper executes from the
packaged app, pass `--share-smoke-recipient FINGERPRINT` and
`--share-smoke-input PATH`; the validator then runs
`Contents/Helpers/pgp-client-cli share-encrypt` against the App Group
`keys.pgp` and writes `PATH.gpg` unless `--share-smoke-output PATH` is supplied.

`make capture-macos-release-evidence` wraps the signed-runtime validator with an
archival evidence bundle. It records git state, signing identities, app
codesign details, stapler validation, Gatekeeper assessment, plug-in discovery,
the full signed-runtime validator log, optional notary history and optional DMG
assessment output. Use `scripts/macos/capture-release-evidence.sh --dry-run` to
inspect the bundle commands without requiring a signing certificate.

App Store screenshot assets are guarded separately. Use
`scripts/check-screenshots.sh app-store-assets/screenshots` while captures are
in progress, `scripts/record-screenshot-provenance.sh` after capturing from the
signed candidate, and
`scripts/check-screenshots.sh app-store-assets/screenshots --require-complete`
as the release gate before uploading screenshots.

Local Apple Development signing can prove that the executable extension bundles
retain the expected entitlements, but Gatekeeper still rejects that identity for
release runtime validation. Full distribution parity requires a Developer ID or
App Store signed candidate that passes Gatekeeper and host-app extension
discovery, with the optional Share helper smoke enabled for a disposable input
file.
