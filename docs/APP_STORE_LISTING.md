# PGP Client App Store Listing

Snapshot date: 2026-07-04.

This is the draft App Store Connect field reference for a future macOS
submission. It is not evidence that an App Store record exists. Before upload,
verify every field against the signed release candidate, current export
compliance decision, privacy review, and runtime extension validation.

Submission-adjacent artifacts:

- `docs/DATA_FLOW_AUDIT.md` records source-backed storage, network, clipboard,
  notification and privacy-manifest evidence.
- `docs/APP_PRIVACY_DISCLOSURE.md` converts that audit into submission guidance.
- `docs/APP_PRIVACY_ANSWERS.md` records the App Store Connect App Privacy
  questionnaire position.
- `docs/PRIVACY_POLICY_VERIFICATION.md` verifies the public privacy page against
  the source-backed audit.
- `docs/EXPORT_COMPLIANCE.md` records the export-compliance answer set and
  cryptography inventory.
- `docs/APP_STORE_ASSETS.md` records screenshot, icon and asset guardrails.

## App Store Connect Record

- App Name: `PGP Client`
- Platform: `macOS`
- Bundle Identifier: `com.thalesmms.pgpclientgo`
- Marketing Version: `1.0.0`
- Build Number: `4` in `cmd/pgp-client/FyneApp.toml` at this snapshot
- SKU: `PGPCLIENTGO-V1-001`
- SKU note: App Store Connect does not allow SKU changes after record creation.

## Category

- Primary Category: `Utilities`
- App category type: `public.app-category.utilities`
- Secondary Category: none
- Rationale: PGP Client is a local OpenPGP utility for key management, file
  protection and signature workflows.

## Age Rating

Expected rating: `4+`

| Questionnaire item | Answer |
| --- | --- |
| Cartoon or Fantasy Violence | None |
| Realistic Violence | None |
| Sexual Content or Nudity | None |
| Profanity or Crude Humor | None |
| Alcohol, Tobacco, or Drug Use or References | None |
| Mature or Suggestive Themes | None |
| Gambling or Simulated Gambling | None |
| Horror or Fear Themes | None |
| Medical or Treatment Information | None |
| Unrestricted Web Access | No |

The app uses user-configured keyserver network requests, but it does not expose
an unrestricted web browser or user-generated content feed.

## Pricing And Availability

- Price: `Free`
- App Store price tier: `0`
- Territories: draft default is all App Store territories, subject to final
  export-compliance and privacy review.
- France availability: draft `Yes`; confirm any required French encryption
  declaration before App Store availability includes France.

## Extensions Included

- `FinderSyncExtension`
- `QuickLookExtension`
- `ThumbnailExtension`
- `ShareExtension`

Do not mention these extension surfaces in submitted App Store copy until the
signed release candidate proves Finder Sync, Quick Look, Thumbnail, Share
Extension and App Group behavior at runtime. Track that release evidence in
`docs/RELEASE_TEST_MATRIX.md` and `docs/MANUAL_TESTING_GUIDE.md`.

## Export Compliance

- Uses encryption: `Yes`
- Apple-OS-only encryption: `No`
- Proprietary or unpublished cryptography: `No`
- Third-party cryptography: `Yes`
- Government or military use: `No`
- Working classification: mass-market encryption software, subject to final
  release-owner confirmation.

The source of truth for the rationale is `docs/EXPORT_COMPLIANCE.md`, backed by
`docs/PRIVACY_COMPLIANCE.md`.

## Subtitle

Character limit: 30 max

OpenPGP keys and files

Character count: 22

## Description

Character limit: 4000 max

PGP Client brings OpenPGP tools to the desktop for managing keys, protecting
files and messages, and checking digital signatures.

Manage your keys:

- Generate RSA, ECDSA and EdDSA keys
- Import public and private key material
- Export keys for sharing or backup
- Review fingerprints with copy, QR and read-aloud helpers
- Track local trust and verification notes
- Generate and apply revocation certificates

Protect messages and files:

- Encrypt text or files for one or more recipients
- Decrypt OpenPGP messages and files
- Sign messages and files with detached, inline or cleartext signatures
- Verify detached, inline and cleartext signatures
- Create encrypted backups for local recovery

PGP Client stores data locally and uses the system credential vault when you
choose to save passphrases. Keyserver operations are user-initiated and use the
server configuration you select.

Optional macOS extension copy, only after signed runtime validation:

- Finder context actions for supported PGP files
- Quick Look metadata previews for encrypted files
- Custom encrypted-file thumbnails
- Share sheet handoff for encrypting shared files

## Keywords

Character limit: 100 max, comma-separated

openpgp,pgp,encryption,decryption,signing,verification,keychain,privacy,files,keys

Character count: 82

## What's New

Initial release with OpenPGP key management, message and file encryption,
decryption, digital signing, signature verification, encrypted backups, and
keyserver workflows.

## App Store Connect URLs

Support URL:
`https://github.com/ThalesMMS/PGP-Client-go/issues`

Privacy Policy URL:
`https://github.com/ThalesMMS/PGP-Client-go/blob/main/website/privacy.html`

Website URL:
`https://github.com/ThalesMMS/PGP-Client-go`

Before submission, replace these with stable public support/privacy pages if
GitHub project pages are not acceptable for the target release. Keep the privacy
URL aligned with `website/privacy.html`, `docs/DATA_FLOW_AUDIT.md` and
`docs/PRIVACY_POLICY_VERIFICATION.md`.

## Screenshot Guardrails

- Follow `docs/APP_STORE_ASSETS.md`.
- Capture screenshots only from the exact signed release candidate.
- Use synthetic identities, synthetic keys and disposable test files.
- Do not show real private keys, real contacts, patient data or customer data.
- Do not show native extension screenshots until those extensions pass signed
  runtime validation.
- Keep light and dark variants if the final App Store screenshot set uses both.
