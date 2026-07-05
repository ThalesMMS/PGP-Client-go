# macOS Signing Reference

Snapshot date: 2026-07-04.

This project does not use an Xcode archive as its primary package path. The
current macOS flow is:

1. build the Fyne app bundle with `scripts/package.sh`;
2. build executable Finder Sync, Quick Look, Thumbnail and Share Extension
   bundles and embed them under `PGP Client.app/Contents/PlugIns`;
3. sign the embedded Share encryption helper;
4. sign the four embedded extensions with their target entitlements;
5. sign the containing app with `macos/entitlements/PGPClient.entitlements`;
6. optionally create a compressed DMG;
7. submit the app ZIP or DMG to Apple notarization, staple the ticket and run
   Gatekeeper assessment.

## Entitlements

The main app signing entitlements live in
`macos/entitlements/PGPClient.entitlements` and include:

- App Sandbox;
- App Group `group.com.thalesmms.pgpclientgo.shared`;
- user-selected files read-write;
- network client access for keyserver operations.

Extension entitlements live next to each extension scaffold:

- `macos/extensions/FinderSyncExtension/FinderSyncExtension.entitlements`
- `macos/extensions/QuickLookExtension/QuickLookExtension.entitlements`
- `macos/extensions/ThumbnailExtension/ThumbnailExtension.entitlements`
- `macos/extensions/ShareExtension/ShareExtension.entitlements`

Finder Sync, Quick Look and Share Extension include the shared App Group.
Thumbnail Extension is sandbox-only. Share Extension also has user-selected
read-write file access.

The canonical entitlement surface is recorded in
`scripts/macos/entitlements-manifest.json`. Run
`scripts/macos/check-release-entitlements.sh --source` before signing to verify
the checked-in app and extension entitlement files still match that manifest.
The same checker can also inspect fixture plist directories with `--plist-dir`
or a signed packaged app with `--app "PGP Client.app"` to catch missing,
unexpected or value-drifted capability entitlements.

The extension binaries must be Mach-O executables, not dynamic libraries.
`scripts/macos/build-extensions.sh` generates a small `NSExtensionMain` wrapper
for each target so `codesign` can embed the extension entitlements and the
runtime validator can assert them.

## Local Validation

Run these before signing:

```bash
scripts/macos/check-release-entitlements.sh --source
make validate-macos
make validate-macos-release
```

`make validate-macos-release` dry-runs `scripts/macos/sign-release.sh` against a
fake app bundle and checks that the embedded `.appex` bundles are signed before
the containing app. It also checks that the notarytool, stapler and Gatekeeper
assessment commands are emitted when a notary profile is configured, including
the DMG creation and DMG assessment branch. The non-dry-run signing path first
checks `security find-identity -v -p codesigning` for the requested
`MACOS_SIGN_IDENTITY` so a missing certificate fails before any nested bundle is
partially signed.

After signing a candidate, run the runtime gate:

```bash
make validate-macos-runtime
```

For isolated validation of the shared projection path, pass the App Group
container explicitly. To prove the signed packaged Share helper can execute
against that projection, also pass a recipient fingerprint and a disposable
input file; the default output is `INPUT.gpg`:

```bash
scripts/macos/validate-signed-runtime.sh \
  --app "PGP Client.app" \
  --shared-container "$HOME/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared" \
  --share-smoke-recipient RECIPIENT_FINGERPRINT \
  --share-smoke-input /path/to/disposable-smoke-input.txt
```

To archive release evidence for QA sign-off, capture a bundle after signing and
notarization. The command records git state, local signing identities, app
codesign details, stapler validation, Gatekeeper assessment, plug-in discovery,
the signed runtime validator log, optional notary history and optional DMG
assessment:

```bash
MACOS_NOTARY_PROFILE="pgp-client-notary" \
  scripts/macos/capture-release-evidence.sh \
    --app "PGP Client.app" \
    --output-dir build/release-evidence/PGP-Client-Go-CANDIDATE \
    --shared-container "$HOME/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared" \
    --notary-profile "$MACOS_NOTARY_PROFILE" \
    --dmg "build/dmg/PGP-Client.dmg" \
    --share-smoke-recipient RECIPIENT_FINGERPRINT \
    --share-smoke-input /path/to/disposable-smoke-input.txt
```

## Signing

Create the package:

```bash
scripts/package.sh
```

For a signed but not notarized local candidate:

```bash
MACOS_SIGN_IDENTITY="Developer ID Application: Example Team (TEAMID)" \
  scripts/macos/sign-release.sh --skip-notarization
```

The identity string must match an installed code signing identity from:

```bash
security find-identity -v -p codesigning
```

For a notarized app-bundle candidate using a stored notarytool keychain profile:

```bash
MACOS_SIGN_IDENTITY="Developer ID Application: Example Team (TEAMID)" \
MACOS_NOTARY_PROFILE="pgp-client-notary" \
  scripts/macos/sign-release.sh
```

For a publishable Developer ID DMG candidate:

```bash
MACOS_SIGN_IDENTITY="Developer ID Application: Example Team (TEAMID)" \
MACOS_NOTARY_PROFILE="pgp-client-notary" \
  scripts/macos/sign-release.sh --dmg "build/dmg/PGP-Client.dmg"
```

Use `--dry-run` to inspect commands without requiring a certificate:

```bash
MACOS_SIGN_IDENTITY="Developer ID Application: Example Team (TEAMID)" \
  scripts/macos/sign-release.sh --dry-run --skip-notarization
scripts/macos/validate-signed-runtime.sh \
  --dry-run \
  --app "PGP Client.app" \
  --share-smoke-recipient RECIPIENT_FINGERPRINT \
  --share-smoke-input /tmp/pgp-client-share-smoke.txt
scripts/macos/capture-release-evidence.sh \
  --dry-run \
  --app "PGP Client.app" \
  --output-dir build/release-evidence/dry-run \
  --share-smoke-recipient RECIPIENT_FINGERPRINT \
  --share-smoke-input /tmp/pgp-client-share-smoke.txt
```

## Remaining Release Work

The scripts cover the Developer ID app and DMG handoff path, a signed runtime
validation gate that can optionally execute the embedded Share helper against
the App Group `keys.pgp` projection, and a repeatable evidence-capture bundle
for QA sign-off. They do not yet produce App Store Connect metadata, validate
provisioning profiles, upload an App Store archive, or provide evidence from an
actually credential-signed runtime session. Those remain release-blocking checks
before claiming full MacPGP distribution parity.
