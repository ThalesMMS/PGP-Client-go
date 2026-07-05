# PGP Client Go Manual Testing Guide

Release target: PGP Client Go macOS signed candidate
Document version: 0.1
Last updated: 2026-07-05

This guide is the release-grade manual test matrix for behavior that depends on
installed macOS state, signed runtime behavior, Finder extensions, Quick Look,
Thumbnail, Share, Services, Keychain, notifications or App Store submission
decisions.

## QA Sign-Off

- [ ] QA lead reviewed `docs/FEATURE_MATRIX.md` and `docs/RELEASE_TEST_MATRIX.md`.
- [ ] QA lead confirmed all required install states were tested.
- [ ] QA lead confirmed all required keyring states were tested.
- [ ] QA lead confirmed signed runtime validation output and release evidence bundle are archived.
- [ ] QA lead confirmed critical findings are linked as GitHub issues.
- [ ] QA lead approved this run for release consideration.

QA lead:
Date:
Release build/archive:
Commit:
Signed artifact:

## Execution Tracking

Use `Pass`, `Fail`, `Blocked`, or `Not run`. Add a new row for retests instead
of overwriting failed results.

| Test ID | Feature Area | Install State | Keyring State | Result | Tester | Date | Linked Issues |
| --- | --- | --- | --- | --- | --- | --- | --- |
| IS-FRESH | Fresh install | Fresh | Empty |  |  |  |  |
| IS-UPGRADE | Upgrade install | Upgrade | Populated |  |  |  |  |
| KS-EMPTY | Empty keyring | Fresh | Empty |  |  |  |  |
| KS-POPULATED | Populated keyring | Fresh | Populated |  |  |  |  |
| CORE-KEY | Key management | Fresh | Empty |  |  |  |  |
| CORE-KEY | Key management | Upgrade | Populated |  |  |  |  |
| CORE-ENCDEC | Encrypt and decrypt | Fresh | Populated |  |  |  |  |
| CORE-SIGNVERIFY | Sign and verify | Fresh | Populated |  |  |  |  |
| CORE-SVC | macOS Services | Release candidate | Populated |  |  |  |  |
| CORE-BACKUP | Backup and restore | Fresh | Populated |  |  |  |  |
| CORE-KEYSERVER | Keyserver operations | Fresh | Populated |  |  |  |  |
| EXT-FINDER | Finder Sync Extension | Release candidate | Populated |  |  |  |  |
| EXT-QL | Quick Look Extension | Release candidate | Populated |  |  |  |  |
| EXT-THUMB | Thumbnail Extension | Release candidate | Populated |  |  |  |  |
| EXT-SHARE | Share Extension | Release candidate | Populated |  |  |  |  |
| EXT-CROSS | App Group cross-extension state | Release candidate | Populated |  |  |  |  |
| RUNTIME | Signed runtime validation | Release candidate | Populated |  |  |  |  |
| STORE | App Store readiness | Release candidate | Populated |  |  |  |  |
| QA-SIGNOFF | Final sign-off | Release candidate | Empty |  |  |  |  |
| QA-SIGNOFF | Final sign-off | Release candidate | Populated |  |  |  |  |
| QA-SIGNOFF | Final sign-off | Release candidate | Restored |  |  |  |  |

## Prerequisites

1. Use a macOS system with Xcode Command Line Tools installed.
2. Build the signed release candidate from the exact commit under test.
3. Run and archive the automated release signal from
   `docs/RELEASE_TEST_MATRIX.md`.
4. Install or launch the signed candidate once so Launch Services registers the
   app, Services entries and extensions.
5. Enable extensions in System Settings where macOS requires it:
   Finder Extensions, Quick Look, Thumbnails and Sharing.
6. Use synthetic names, synthetic keys and disposable files only.

Important paths:

- Main config root: `~/Library/Application Support/pgp-client-go`
- App Group ID: `group.com.thalesmms.pgpclientgo.shared`
- App Group projection: `~/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared/keys.pgp`
- Isolated validation override: `PGP_CLIENT_GO_APP_GROUP_CONTAINER`

## State Setup

### Empty Keyring

An Empty Keyring state means no public or secret keys are visible in the app and
App Group `keys.pgp` is absent, empty or contains no usable public recipient.

Expected behavior:

- [ ] Keyring communicates that no keys are available.
- [ ] Encrypt recipient selection is unavailable or actionable.
- [ ] Decrypt and Sign request a usable secret key or show a clear empty-state error.
- [ ] Verify explains missing public-key material when attribution cannot be made.
- [ ] Finder, Quick Look, Thumbnail and Share fail gracefully when shared keys are missing.

### Populated Keyring

A Populated Keyring state contains:

- one RSA keypair with a known passphrase;
- one ECDSA or EdDSA keypair with a known passphrase;
- one imported public-only recipient;
- one expired key for selector/exclusion checks;
- at least one encrypted backup created from this keyring;
- a non-empty public-only App Group `keys.pgp` after app launch or key mutation.

Expected behavior:

- [ ] Encryption can target the imported public-only recipient.
- [ ] Decryption can use the local secret key.
- [ ] Signing can use the local secret key with entered or saved passphrase.
- [ ] Verification can attribute signatures when the matching public key is present.
- [ ] Extensions that read `keys.pgp` see only public certificates.

## Core App Tests

### CORE-KEY-1.1: Key Generation

1. Generate RSA 2048, RSA 3072, RSA 4096, ECDSA P-256 and EdDSA keys with
   synthetic identities.
2. Include expiration, comment and passphrase variants.
3. Mark one imported public key as verified after manually comparing a known
   fingerprint.

Expected:

- [ ] Generated keys appear in Keyring with correct metadata.
- [ ] Secret keys expose signing/export-private actions.
- [ ] Public-only keys are usable as encryption recipients.
- [ ] Fingerprint copy, QR and read-aloud aids work.
- [ ] App Group `keys.pgp` refreshes after key mutations.

### CORE-KEY-1.2: Import, Export, Delete and Trust

1. Import public and private OpenPGP key bundles.
2. Export public and private keys in armored and binary forms.
3. Change trust levels and verification metadata.
4. Delete a disposable key.

Expected:

- [ ] Imports do not downgrade existing private keys.
- [ ] Exported public keys do not include secret material.
- [ ] Trust warnings appear for weak or unverified recipients.
- [ ] Deleted keys disappear from the app, local cache and App Group projection.

### CORE-KEY-1.3: Expiration and Revocation

1. Edit expiration on a supported secret key.
2. Clear expiration back to never.
3. Generate a revocation certificate.
4. Apply the certificate to the matching local key.

Expected:

- [ ] Expired keys are excluded from recipient and signer selectors.
- [ ] Revoked keys show revoked status and cannot be selected for new operations.
- [ ] App Group projection updates after expiration or revocation changes.

### CORE-KEY-1.4: Paper Backup

1. Open a small secret key's paper backup view.
2. Print or save to PDF using synthetic key material.

Expected:

- [ ] The paper backup includes enough text to recover the synthetic key.
- [ ] QR is present when size allows.
- [ ] The screen does not expose unrelated private keys.

### CORE-ENCDEC-1.1: Text and Clipboard Encryption

1. Encrypt text to one or more recipients.
2. Repeat with optional signing.
3. Use the clipboard encrypt and decrypt menu actions.

Expected:

- [ ] Armored output decrypts back to the original text.
- [ ] Embedded signature attribution is shown when public key material is present.
- [ ] Clipboard commands replace the clipboard only after successful operation.

### CORE-ENCDEC-1.2: File Encryption and Decryption

1. Encrypt a small file and a large disposable file.
2. Decrypt both outputs next to the original files.
3. Cancel one long-running operation.

Expected:

- [ ] Output files are committed only after successful completion.
- [ ] Cancelled operations leave no promoted partial output.
- [ ] Reveal in Finder selects successful output files.

### CORE-ENCDEC-1.3: Password Mode

1. Encrypt text and a file with password-only mode.
2. Decrypt with the wrong password, then the correct password.

Expected:

- [ ] Wrong password produces a clear error.
- [ ] Correct password restores the original data.
- [ ] No unrelated private-key passphrase prompt appears.

### CORE-SIGNVERIFY-1.1: Sign

1. Sign text using detached, inline and cleartext modes.
2. Sign a file using detached, inline and cleartext modes.

Expected:

- [ ] Signatures are created in the expected format.
- [ ] Output is saved or copied only after success.
- [ ] Wrong passphrase does not leave stale success output.

### CORE-SIGNVERIFY-1.2: Verify

1. Verify detached, inline and cleartext signatures.
2. Verify one tampered signature or modified file.

Expected:

- [ ] Valid signatures show signer, timestamp and status.
- [ ] Tampered content fails validation.
- [ ] Verified inline output is written only after validation completes.

### CORE-SVC-1.1: macOS Services

1. Select text in TextEdit or another Services-aware app.
2. Run Encrypt with PGP Client, Decrypt with PGP Client and Sign with PGP Client.

Expected:

- [ ] Services entries appear after Launch Services registration.
- [ ] Encrypt prompts for recipients.
- [ ] Decrypt and Sign prompt for a secret key and passphrase as needed.
- [ ] Selected text is replaced only after success.

### CORE-BACKUP-1.1: Backup and Restore

1. Create encrypted and unencrypted backups from a populated keyring.
2. Restore into an empty test profile.
3. Import a MacPGP-compatible backup fixture if available.

Expected:

- [ ] Restored keys and settings match the source test profile.
- [ ] Wrong backup password fails without partial import.
- [ ] Backup reminder status updates after backup creation.

### CORE-KEYSERVER-1.1: Keyserver

1. Search using an enabled HTTPS keyserver or a local test server.
2. Import, refresh and upload a disposable public key where policy allows.
3. Try an HTTP server without opt-in, then with explicit opt-in for search.

Expected:

- [ ] HTTPS is the default.
- [ ] HTTP search requires explicit opt-in.
- [ ] HTTP upload is rejected before sending.
- [ ] Mismatched refreshed key material is rejected.

## Extension Tests

### EXT-FINDER-1.1: Finder Sync Actions

1. Enable Finder Sync Extension in System Settings.
2. Select plaintext and encrypted disposable files in Finder.
3. Open the PGP Client context menu actions.

Expected:

- [ ] Encrypt action appears for selected files.
- [ ] Decrypt action filters mixed selections to encrypted files.
- [ ] Main app opens with the expected file batch.

### EXT-FINDER-1.2: Finder Failure Forwarding

1. Temporarily move or rename the app bundle.
2. Trigger Finder Sync open behavior.
3. Restore and launch the app.

Expected:

- [ ] Finder Sync records the failure in App Group defaults.
- [ ] Main app surfaces the pending error on startup.
- [ ] The error queue clears after delivery.

### EXT-FINDER-1.3: App Group Consistency

1. Generate, import, revoke and delete disposable keys.
2. Inspect the App Group projection after each mutation.

Expected:

- [ ] `keys.pgp` exists when recipient keys are available.
- [ ] `keys.pgp` contains public certificates only.
- [ ] Extensions recover gracefully when the projection is absent.

### EXT-QL-1.1: Quick Look Metadata Preview

1. Select an encrypted `.gpg` or `.asc` file in Finder.
2. Press Space to open Quick Look.

Expected:

- [ ] Preview shows encrypted-file metadata.
- [ ] Recipient key IDs are listed when present in the bounded header.
- [ ] No decrypt UI or plaintext preview is offered.

### EXT-QL-1.2: Quick Look Fallbacks

1. Preview public keys, private keys and signatures with OpenPGP-looking names.

Expected:

- [ ] Non-encrypted OpenPGP files are not mislabeled as encrypted messages.
- [ ] Unsupported files fall back to system behavior.

### EXT-THUMB-1.1: Encrypted Thumbnails

1. Enable thumbnail extension support.
2. View encrypted disposable files in Finder icon view.

Expected:

- [ ] Encrypted files render the custom lock thumbnail.
- [ ] Finder refresh does not crash or hang.

### EXT-THUMB-1.2: Thumbnail Fallback

1. View public keys, private keys and signatures.

Expected:

- [ ] The extension does not render encrypted thumbnails for non-encrypted files.
- [ ] Unsupported files fall back to system thumbnails.

### EXT-SHARE-1.1: Share Sheet Discovery

1. Enable the Share Extension in System Settings > Extensions > Sharing.
2. Share one or more disposable files from Finder or another app.

Expected:

- [ ] PGP Client appears in the share sheet.
- [ ] Shared files load without blocking the UI.
- [ ] Empty or unsupported input shows a localized error.

### EXT-SHARE-1.2: Recipient Selection and Encryption

1. Share one or more plaintext files.
2. Search for a recipient from App Group `keys.pgp`.
3. Encrypt using the Share Extension.

Expected:

- [ ] Recipient search filters by name or fingerprint.
- [ ] The bundled helper encrypts without opening the canonical key store.
- [ ] `.gpg` outputs appear next to the source files.
- [ ] Existing output names receive collision-safe suffixes.

### EXT-SHARE-1.3: Share Failure States

1. Test with no `keys.pgp`.
2. Test after temporarily removing `Contents/Helpers/pgp-client-cli`.
3. Test cancellation.

Expected:

- [ ] Missing keys show a no-key recovery state.
- [ ] Missing helper shows a helper-unavailable state.
- [ ] Cancel closes the extension without writing outputs.

### EXT-CROSS-1.1: Shared App Group Runtime

1. Run and archive the evidence capture, which wraps
   `scripts/macos/validate-signed-runtime.sh`:

```bash
scripts/macos/capture-release-evidence.sh \
  --app "PGP Client.app" \
  --output-dir build/release-evidence/PGP-Client-Go-CANDIDATE \
  --shared-container "$HOME/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared" \
  --share-smoke-recipient RECIPIENT_FINGERPRINT \
  --share-smoke-input /path/to/disposable-smoke-input.txt
```

Expected:

- [ ] Codesign verification passes for app, helper and extensions.
- [ ] Gatekeeper assessment passes.
- [ ] `pluginkit` and `qlmanage` discover the extension bundles.
- [ ] App Group `keys.pgp` is non-empty.
- [ ] Share helper smoke writes encrypted output.

## Store And Runtime Tests

### RUNTIME-1.1: Notarized App Candidate

1. Sign and notarize using `scripts/macos/sign-release.sh`.
2. Staple the ticket.
3. Capture release evidence with `scripts/macos/capture-release-evidence.sh`.

Expected:

- [ ] App candidate is accepted by Gatekeeper.
- [ ] Stapler validation succeeds.
- [ ] No unsigned nested code remains.

### RUNTIME-1.2: Notarized DMG Candidate

1. Build a DMG using `scripts/macos/sign-release.sh --dmg`.
2. Submit, staple and assess the DMG.
3. Include `--dmg PATH` when running `scripts/macos/capture-release-evidence.sh`.

Expected:

- [ ] DMG is accepted by Gatekeeper.
- [ ] Drag-installed app launches without quarantine surprises.
- [ ] Extensions remain discoverable after install.

### RUNTIME-1.3: Sleep, Lock and Session Switch

1. Start a path-based file operation with a passphrase cached.
2. Trigger sleep, display sleep or session switch.
3. Return to the app.

Expected:

- [ ] Session cache is cleared.
- [ ] Pending file commits are cancelled or remain atomic.
- [ ] User-facing state is clear after return.

### STORE-1.1: App Store Listing

1. Review `docs/APP_STORE_LISTING.md` against the signed release candidate.
2. Review `docs/APP_STORE_ASSETS.md` before screenshot capture.
3. Compare extension copy to runtime validation output.

Expected:

- [ ] No extension claim is submitted before signed runtime validation passes.
- [ ] Bundle identifier, version, build number, category, age rating and URLs are current.
- [ ] Screenshots use synthetic data and the signed candidate.

### STORE-1.2: Privacy And Export Compliance

1. Review `docs/PRIVACY_COMPLIANCE.md`.
2. Review `docs/DATA_FLOW_AUDIT.md`.
3. Review `docs/APP_PRIVACY_DISCLOSURE.md`.
4. Review `docs/APP_PRIVACY_ANSWERS.md`.
5. Review `docs/PRIVACY_POLICY_VERIFICATION.md`.
6. Review `docs/EXPORT_COMPLIANCE.md`.
7. Confirm keyserver behavior and export-compliance answers for target territories.

Expected:

- [ ] Privacy answers match shipped behavior.
- [ ] Public privacy policy matches the source-backed audit.
- [ ] Export-compliance decision is archived with release artifacts.
- [ ] France availability decision is recorded before App Store availability includes France.

### QA-SIGNOFF: Final Release Decision

Before release:

- [ ] All automated release commands completed successfully.
- [ ] Empty, populated and restored keyring states were exercised.
- [ ] Finder Sync, Quick Look, Thumbnail and Share Extension manual gates passed or have linked release-blocking issues.
- [ ] Signed runtime validation output and the `scripts/macos/capture-release-evidence.sh` bundle are archived.
- [ ] App Store listing, privacy, export and screenshot guardrails are reviewed.
- [ ] Critical bugs are linked and triaged.
- [ ] QA lead approved this release candidate.
