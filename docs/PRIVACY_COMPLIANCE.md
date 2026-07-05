# PGP Client Go Privacy Compliance

Snapshot date: 2026-07-04.

This document records the release-facing privacy and export-compliance position
for the current cross-platform Go/Fyne app. It is a source-backed engineering
artifact, not legal advice. A release owner still needs to confirm store-specific
answers, territory availability and any required filings before distribution.

Submission answer sheets derived from this audit:

- `docs/DATA_FLOW_AUDIT.md`
- `docs/APP_PRIVACY_DISCLOSURE.md`
- `docs/APP_PRIVACY_ANSWERS.md`
- `docs/PRIVACY_POLICY_VERIFICATION.md`
- `docs/EXPORT_COMPLIANCE.md`
- `docs/APP_STORE_ASSETS.md`

## Scope

This app currently ships as:

- a Fyne desktop GUI;
- a `pgp-client-cli` command-line tool;
- optional platform packaging produced by the local build scripts;
- unsigned embedded macOS extension bundles when packaging on macOS;
- draft Apple privacy manifests copied into the packaged macOS app and
  extension bundles;
- a dry-run-validated macOS signing/notarization script for release owners with
  Developer ID credentials.

It does not currently ship:

- signed Apple App Extension targets;
- a signed App Group container;
- App Store Connect metadata;
- App Store-submitted Apple `PrivacyInfo.xcprivacy` manifests.

The main app manifest lives at `macos/PrivacyInfo.xcprivacy`. Native extension
scaffold files under `macos/extensions/` include target-specific draft
`PrivacyInfo.xcprivacy` manifests. Packaging copies those manifests into the
app and unsigned extension bundles. If an App Store target or signed native
extension bundle is added later, review every target-specific manifest and rerun
this audit before submission.

## Data Flow Audit

| Area | Local data handled | Network or developer collection |
| --- | --- | --- |
| Keyring | Public and secret OpenPGP key material, local trust metadata and settings under the configured app data directory | No developer-operated collection path |
| Passphrases | User-entered passphrases, optional system credential-vault entries through `go-keyring`, in-memory cache with TTL | No developer-operated collection path |
| Messages and files | Plaintext, ciphertext, signatures and verified/decrypted outputs selected by the user | No developer-operated collection path |
| Backups | Encrypted `.pgpbackup` archives containing keys, metadata and settings | No developer-operated collection path |
| Clipboard and save dialogs | User-triggered copy/save operations | No developer-operated collection path |
| Notifications | Local desktop notifications for opted-in backup reminders | No developer-operated collection path |
| Keyservers | Search terms, key IDs, fingerprints and public keys when the user searches, fetches, refreshes or uploads | Sent to the configured keyserver, not to the app developer |

The app has no analytics SDK, advertising SDK, tracking SDK, crash-report upload
service, session replay, telemetry upload path or developer-operated backend.

## App Privacy Position

For local-only behavior, the working answer is that the developer does not
collect data from the app. This is based on current source behavior: cryptography,
key storage, backups, clipboard use and notifications are local or user-directed.

Before using a blanket "data not collected" answer in a store questionnaire,
review keyserver behavior separately. Keyserver operations are user-initiated and
use public OpenPGP infrastructure, but operators of the configured server may log,
retain or publish:

- public key user IDs that may contain names or email addresses;
- public key material uploaded by the user;
- search terms;
- key IDs and fingerprints.

If keyserver features remain enabled in a store build, review categories such as
Contact Info, User Content, Search History and Identifiers against the shipped
server configuration and the store's collection definition.

## Privacy Manifests

Apple `PrivacyInfo.xcprivacy` scaffold files exist for the main app and native
extension surfaces. macOS packaging copies the main manifest into
`PGP Client.app/Contents/Resources` and each extension manifest into its `.appex`
resources, but no submitted App Store bundle is produced by the current build
scripts.

If the project adds a native macOS App Store target or signed extension release,
privacy manifests should be reviewed for every submitted bundle. At minimum,
reassess:

- file metadata access in GUI file pickers, reveal actions and any future preview
  surfaces;
- user defaults or app-group defaults if native wrappers are added;
- network client usage for keyserver operations;
- any third-party SDKs introduced by packaging or crash reporting.

## Export Compliance

Working position for store or public binary distribution:

| Prompt / declaration field | Working answer | Rationale |
| --- | --- | --- |
| Uses encryption | Yes | The app performs OpenPGP encryption/decryption, signing/verification and encrypted backups. |
| Apple-OS-only encryption | No | The app uses Go OpenPGP libraries and Argon2id/AES-GCM backup encryption, not only platform crypto APIs. |
| Proprietary or unpublished cryptography | No | The current cryptographic functions are standard published algorithms and protocols. |
| Third-party cryptography | Yes | OpenPGP and supporting crypto come from Go module dependencies. |
| Likely classification | Mass-market encryption software | Current evidence points to ordinary end-user software using standard cryptography. |

The release owner should confirm the final jurisdiction-specific position and
archive any required export-compliance filing proof with the release artifacts.

## Screenshot And Store Asset Provenance

For any store listing, screenshot, website or release-note asset:

- capture from the submitted build or a build from the same commit;
- avoid real private keys, real patient/customer data or live secret material;
- use synthetic identities, synthetic messages and disposable test keyrings;
- record the app version, commit, operating system and capture date;
- keep raw captures and edited exports in the release artifact folder.

## Release Checklist

- [ ] Run the validation commands in `docs/VALIDATION.md` on the release platform.
- [ ] Confirm `SECURITY.md` still matches shipped behavior.
- [ ] Review this document against the current source tree.
- [ ] Review `docs/DATA_FLOW_AUDIT.md`, `docs/APP_PRIVACY_DISCLOSURE.md` and
      `docs/PRIVACY_POLICY_VERIFICATION.md`.
- [ ] Review `docs/APP_PRIVACY_ANSWERS.md` and `docs/EXPORT_COMPLIANCE.md`.
- [ ] Review keyserver retention/publication behavior for the shipped default server.
- [ ] Confirm export-compliance answers and territory availability.
- [ ] Review `docs/APP_STORE_LISTING.md` against the signed release candidate.
- [ ] Review `docs/APP_STORE_ASSETS.md` before capturing App Store screenshots.
- [ ] For macOS distribution, sign and notarize with `scripts/macos/sign-release.sh`.
- [ ] Review every submitted native bundle's privacy manifest against the final signed artifact.
- [ ] Capture store screenshots only from synthetic data.
- [ ] Archive build logs, validation output, compliance decisions and asset provenance.
