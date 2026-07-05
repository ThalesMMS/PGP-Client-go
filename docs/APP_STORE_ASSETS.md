# PGP Client Go App Store Assets

Snapshot date: 2026-07-05.

This document is the source of truth for PGP Client Go App Store visual assets.
Use it when preparing icons, screenshots, App Store Connect uploads, release
checklists and final review sign-off.

Authority:

- `docs/APP_STORE_LISTING.md` defines submitted copy.
- `docs/FEATURE_MATRIX.md` defines the current MacPGP parity boundary.
- `docs/RELEASE_TEST_MATRIX.md` and `docs/MANUAL_TESTING_GUIDE.md` define the
  signed-candidate evidence required before native extension claims appear in
  public-facing assets.

## Asset Inventory

### App Icon

- Current source: `Icon.png`
- App metadata source: `cmd/pgp-client/FyneApp.toml`
- Release rule: treat generated package icons as build artifacts. If design
  approval replaces the icon before release, update this document, the package
  metadata and the App Store listing together.

### Screenshots

- Store screenshots under `app-store-assets/screenshots/`.
- Required appearance variants:
  - `app-store-assets/screenshots/light/`
  - `app-store-assets/screenshots/dark/`
- Naming convention: `{number}-{feature-area}-{appearance}.png`.
- Example light filename: `app-store-assets/screenshots/light/01-key-list-light.png`.
- Example dark filename: `app-store-assets/screenshots/dark/01-key-list-dark.png`.
- Required screenshot size:
  - minimum accepted size: 1280x800;
  - preferred Retina capture size: 2880x1800 or equivalent.
- Capture rule: every screenshot must come from the exact signed release
  candidate build intended for submission.
- Manifest: `app-store-assets/screenshots/manifest.json` maps screenshot files
  to feature claims and release provenance.
- Provenance command: `scripts/record-screenshot-provenance.sh`.
- Validation command: `scripts/check-screenshots.sh`.

Recommended subject filenames:

- `01-key-list-light.png` / `01-key-list-dark.png`
- `02-key-details-light.png` / `02-key-details-dark.png`
- `03-message-encryption-light.png` / `03-message-encryption-dark.png`
- `04-message-decryption-light.png` / `04-message-decryption-dark.png`
- `05-file-encryption-light.png` / `05-file-encryption-dark.png`
- `06-key-generation-light.png` / `06-key-generation-dark.png`
- `07-settings-light.png` / `07-settings-dark.png`
- `08-finder-share-extension-light.png` /
  `08-finder-share-extension-dark.png` if signed extension capture is feasible

## Required Screenshot Subjects

Each required subject must be captured once in light appearance and once in dark
appearance from the same signed release candidate.

### 01. Key List

- Show the main key list with realistic synthetic keys.
- Prefer a populated state that demonstrates import or generated keys already
  present, not an empty first-run screen.

### 02. Key Details

- Show a real key details view for one synthetic key.
- Acceptable content includes fingerprint display, export/delete actions,
  expiration status, trust controls, QR and read-aloud helpers.
- Do not show real private keys or real user identities.

### 03. Message Encryption

- Show the message encryption workflow with sample plaintext already entered.
- Include at least one selected synthetic recipient.
- Prefer a state that makes text encryption clear rather than focusing on
  advanced options.

### 04. Message Decryption

- Show a sample armored ciphertext ready to decrypt or a completed decrypt
  result from the signed release candidate.
- Do not expose private or customer content.

### 05. File Encryption Workflow

- Show a disposable sample file selected with at least one recipient chosen.
- If a result area is visible, use a completed or ready-to-run state that
  reflects shipped behavior.

### 06. Key Generation Dialog

- Show realistic synthetic name and email values.
- Capture before final creation so no passphrase secret is visible.

### 07. Settings / Preferences

- Show a stable settings state that reflects shipped options such as language,
  default key algorithm, keyserver configuration, passphrase cache and backup
  reminder settings.

### 08. Finder and Share Extension Integration (Optional)

- Capture Finder context actions only after signed runtime validation passes
  for Finder Sync and App Group behavior.
- Capture Share sheet encryption only after signed runtime validation passes
  with the packaged helper and App Group `keys.pgp` projection.
- Treat this as optional support material, not a substitute for the required
  in-app screenshot set.

## Exclusion Rules

The following must not appear in any App Store screenshot, icon review artifact
or other store visual asset:

- debug banners, terminal output, local file paths, development notes or test
  harness windows;
- real private keys, real contacts, patient data, customer data or production
  secrets;
- native extension claims before signed runtime validation and release evidence
  capture pass for that exact candidate;
- App Store copy that implies a submitted App Store record, notarized artifact,
  or Developer ID validation exists before the evidence bundle proves it.

## Pre-Capture Verification Checklist

- [ ] Verify the build is the exact signed release candidate intended for App
      Store submission.
- [ ] Run `make validate-macos`, `make validate-macos-release`,
      `make validate-macos-runtime` and `make capture-macos-release-evidence`.
- [ ] Confirm `docs/APP_STORE_LISTING.md`, `docs/APP_PRIVACY_ANSWERS.md` and
      `docs/EXPORT_COMPLIANCE.md` are reviewed for the same candidate.
- [ ] Validate the empty or partial screenshot set with
      `scripts/check-screenshots.sh app-store-assets/screenshots`.
- [ ] Prepare synthetic test keys, messages and disposable files.
- [ ] Set macOS appearance to the target mode before each capture.
- [ ] Use a capture resolution that preserves 2880x1800 Retina output or
      equivalent and never drops below 1280x800.

## Post-Capture Verification Checklist

- [ ] Verify both light and dark variants exist for every required subject.
- [ ] Verify filenames follow the documented ordering convention.
- [ ] Verify every screenshot came from the exact signed release candidate.
- [ ] Verify optional Finder or Share screenshots reflect real signed-candidate
      behavior from the same release evidence bundle.
- [ ] Record screenshot provenance with
      `scripts/record-screenshot-provenance.sh`.
- [ ] Run
      `scripts/check-screenshots.sh app-store-assets/screenshots --require-complete`.
- [ ] Verify screenshots contain only synthetic data.
- [ ] Archive raw captures, edited exports, capture date, commit, version,
      operating system and the linked release evidence bundle.

## Repo Notes

- Do not treat ad hoc local screenshots as submission assets.
- Add screenshot files only when they are captured from a signed release
  candidate and pass the checklist above.
- Keep this document updated if the required screenshot set or final approval
  rules change before release.
