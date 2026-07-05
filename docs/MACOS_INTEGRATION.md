# macOS Integration

## Application

Package on macOS to produce `PGP Client.app`:

```bash
make package
```

Move the bundle to `/Applications` and open it once so Launch Services registers the package metadata and declared type association.

## Services Menu

Packaged macOS builds declare Services menu actions for selected text:

- **Encrypt with PGP Client**
- **Decrypt with PGP Client**
- **Sign with PGP Client**

The app registers an AppKit services provider at runtime. Encrypt prompts for
one or more usable recipient keys before replacing the selected text. Decrypt and
Sign prompt for a usable secret key plus passphrase, then pass those explicit
selections into the shared Services operation path. Missing requirements are
reported as errors, cancelled pickers leave the selected text unchanged, and
successful operations write the result back to the Services pasteboard.

## Shared Public Key Projection

The service maintains a public-key-only bundle at:

```text
<PGP Client config root>/shared/keys.pgp
```

On macOS, the same public-only bundle is also mirrored to the signed App Group
container when Foundation can resolve `group.com.thalesmms.pgpclientgo.shared`:

```text
<App Group container>/keys.pgp
```

For deterministic validation, `PGP_CLIENT_GO_APP_GROUP_CONTAINER` can override
the App Group container directory. Both files are rewritten atomically on service
startup and after key generation, import, keyserver import, revocation,
expiration edits and deletion. Private keys are exported into this bundle as
public certificates, so stale shared projections are repaired back to public-only
material before future metadata previews or extension processes read them.

## Open Files In PGP Client

The graphical executable interprets paths received on the command line:

- keys with `.key`/`.pub` extension or ASCII-armored content: import;
- PGP messages: decryption;
- `.sig`, ASCII-armored or cleartext signatures: verification;
- other files: encryption.

For compatibility with older or diagnostic Share handoff records, the graphical
app can still consume `share-handoff.json` from the App Group container for
matching opened files, filter recipient fingerprints to known encrypt-capable
local keys and preselect them in the file encryption workflow. The handoff is
removed after a matching file open so stale recipient selections are not reused.

When macOS launches the app with multiple ordinary files, the app preserves the
full launch batch in the file encryption workflow so the selected recipients
apply to the same set of files. Keys, signatures and encrypted files still route
to their import, verify or decrypt flows.

When macOS launches the app with multiple encrypted files, the app preserves the
full launch batch in the file decryption workflow and writes each decrypted file
next to its encrypted input by default.

In Finder, **Open With > PGP Client** uses this flow when the association is available. You can also drag the file into the window.

## Quick Action Through Automator

1. Open Automator and create a **Quick Action**.
2. Configure it to receive **files or folders** in Finder.
3. Add **Run Shell Script**.
4. Select `/bin/zsh` and pass input **as arguments**.
5. Paste:

```zsh
for file in "$@"; do
  open -a "PGP Client" -- "$file"
done
```

The equivalent script is in `scripts/macos/open-with-pgp-client.sh`.

## Direct CLI Automation

Install `pgp-client-cli` in a directory on `PATH` and use full fingerprints:

```bash
pgp-client-cli encrypt \
  --recipient RECIPIENT_FINGERPRINT \
  document.pdf document.pdf.gpg
```

For an encryption Quick Action without secret-key use, configure `PGP_CLIENT_RECIPIENT` and use `scripts/macos/encrypt-selected.sh`. Do not write passphrases inside Automator scripts.

Extension or sandbox helper surfaces that receive only the public App Group
projection can encrypt without opening the canonical app key store:

```bash
pgp-client-cli share-encrypt \
  --keys "$APP_GROUP_CONTAINER/keys.pgp" \
  --recipient RECIPIENT_FINGERPRINT \
  document.pdf document.pdf.gpg
```

This command accepts only public-recipient encryption options. It deliberately
does not support password mode or signing because those flows need secret
material owned by the main app.

## Native Extensions

Finder Sync, Quick Look, Thumbnail and Share Extension are separate bundles loaded by macOS. Scaffold source, Info.plist files, privacy manifests and entitlement files live under `macos/extensions/`.

## Shipped Extensions

- `FinderSyncExtension`
- `QuickLookExtension`
- `ThumbnailExtension`
- `ShareExtension`

`scripts/macos/check-extension-scope-consistency.sh` compares this shipped list
with the extension targets in `scripts/macos/entitlements-manifest.json`, so
release-visible docs and the package manifest must change together.

## Native Extension Runtime Notes

The scaffold uses the app group identifier `group.com.thalesmms.pgpclientgo.shared` and custom content type identifiers for encrypted and armored OpenPGP files. Each extension includes localized `Localizable.strings` resources for English, Portuguese, German, Spanish, French and Simplified Chinese. `scripts/macos/build-extensions.sh` compiles unsigned executable `.appex` bundles under `build/macos-extensions` by default, using an `NSExtensionMain` wrapper so `codesign` can embed their entitlements, and copies those localized resources into each bundle. `scripts/package.sh` embeds those bundles into `PGP Client.app/Contents/PlugIns` when packaging on macOS and embeds `pgp-client-cli` under `Contents/Helpers` for Share Extension encryption. `scripts/macos/check-shareextension-in-release.sh` keeps the Share Extension and helper in that release packaging contract before a full package build. `scripts/macos/check-release-contents.sh` validates the packaged app inventory for the helper, all four embedded extensions, Info.plists, privacy manifests and localized resources. `make validate-macos` checks the extension manifests, Swift-typechecks the source stubs, builds the unsigned bundles and runs that packaged-content guard.

Finder Sync resolves the containing app from the embedded extension bundle before falling back to Launch Services bundle lookup. Its Decrypt action filters mixed Finder selections down to encrypted files before opening the main app, while Encrypt forwards the selected files as-is. If the app cannot be found or `NSWorkspace` cannot open the selected files, the extension stores a bounded error record under `com.thalesmms.pgpclientgo.finderSync.errors` in the shared App Group defaults instead of dropping the failure. On startup, the main app drains that App Group defaults key and surfaces pending Finder Sync failures to the user before clearing the queue.

Thumbnail Extension renders custom lock thumbnails only for encrypted OpenPGP
files after header detection. Public keys, private keys and signatures that
share OpenPGP-looking extensions fall back to the system thumbnail instead of
being mislabeled as encrypted.

Quick Look remains metadata-only and does not decrypt. Its preview reads a
bounded OpenPGP header prefix, unwraps ASCII armor when present and lists public
recipient key IDs found in PKESK packets alongside format, size and creation
metadata. `scripts/macos/check-quicklook-scope.sh` keeps that scope explicit by
failing if the extension regains a decryption UI/path or release-visible docs
claim positive in-preview decryption support.

The Share Extension reads the public-only App Group `keys.pgp` projection to show selectable recipients, offers a localized recipient search field, accepts direct file URLs plus provider file/data representations copied into temporary files through asynchronous item-provider loading and shows localized loading, empty-key, unsupported-file, missing-helper and encryption-failure states instead of silently completing those failures. When recipients are selected, it stages shared files inside the App Group container, runs the bundled `Contents/Helpers/pgp-client-cli share-encrypt` helper against that public key bundle, then copies each `.gpg` output next to the shared source file with collision-safe names. The helper path does not open the canonical app key store and does not support password mode or signing.

`scripts/macos/sign-release.sh` signs the embedded Share encryption helper and extensions with their target entitlements before signing the containing app with `macos/entitlements/PGPClient.entitlements`, then optionally submits the app or a compressed DMG for notarization and staples the ticket. `make validate-macos-runtime` runs the signed-candidate gate for codesign verification, expected entitlement assertions, helper verification, Gatekeeper assessment, plug-in discovery assertions and the shared `keys.pgp` App Group projection. `scripts/macos/validate-signed-runtime.sh` can also execute the packaged helper with `--share-smoke-recipient` and `--share-smoke-input` to prove signed helper encryption against App Group `keys.pgp`. `scripts/macos/capture-release-evidence.sh` archives the signed-runtime validator log alongside git state, signing identity, codesign, stapler, Gatekeeper, plug-in discovery, optional notary history and optional DMG assessment output for QA sign-off. The remaining work is to run that flow with real Developer ID credentials and validate Finder Sync, Quick Look, Thumbnail, Share Extension helper encryption and App Group behavior under macOS sandboxing.
