# PGP Client Go Export Compliance

Snapshot date: 2026-07-05.

This document records the recommended App Store Connect export-compliance
position for PGP Client Go's current cryptography usage. It is a release
artifact, not legal advice. The submission owner remains responsible for
confirming territory availability and any filings required by Apple, BIS, or
local counsel.

## Current Recommendation

Treat PGP Client Go as an app that uses non-exempt encryption:

- it uses encryption;
- it uses third-party cryptography not limited to Apple OS services;
- it does not use proprietary or unpublished cryptographic algorithms;
- it likely fits the mass-market software path rather than a CCATS-required
  proprietary-crypto path.

Recommended App Store Connect answers:

| Prompt / declaration field | Answer | Rationale |
| --- | --- | --- |
| Does your app use encryption? / `usesEncryption` | Yes | The app performs OpenPGP encryption, decryption, signing, verification and key operations. |
| Does your app qualify for an exemption from export-compliance documentation? / `exempt` | No | The app provides general-purpose secure communications and secure storage, not only Apple-OS cryptography or authentication-only functionality. |
| Does your app use proprietary or non-standard cryptography? / `containsProprietaryCryptography` | No | The repo evidence points to standard published cryptography: OpenPGP, AES-256-GCM, Argon2id, PBKDF2-HMAC-SHA256 and SHA-256. |
| Does your app use third-party cryptography? / `containsThirdPartyCryptography` | Yes | The app uses Go module dependencies including ProtonMail `go-crypto`, GopenPGP and `golang.org/x/crypto`. |
| Will this app be available on the French App Store? / `availableOnFrenchStore` | Yes | `docs/APP_STORE_LISTING.md` currently drafts availability for all App Store territories, subject to final release-owner confirmation. |

Submission consequence:

- Upload any required French encryption declaration in App Store Connect before
  the first TestFlight or App Review submission for this release.
- Do not answer as Apple-OS-only encryption.
- Do not answer as proprietary cryptography.

## Cryptography Inventory

### OpenPGP

The primary cryptography implementation uses:

- `github.com/ProtonMail/go-crypto`
- `github.com/ProtonMail/gopenpgp/v3`

Exact release-critical module versions for these dependencies, their
supporting crypto modules and credential-vault integration are recorded in
`THIRD_PARTY_NOTICES.md` and checked by
`scripts/check-crypto-dependency-metadata.sh`.

Source-backed operations include:

- key generation, parsing, import, export and revocation handling in
  `internal/pgp/service.go`;
- text encryption, decryption, signing and verification in
  `internal/pgp/operations.go`;
- file encryption, decryption, signing and verification in
  `internal/pgp/file_ops.go`;
- public-key-only extension helper encryption in `pgp-client-cli share-encrypt`;
- keyserver search, fetch, refresh and public-key upload in
  `internal/pgp/keyserver.go`;
- shared public-key projection for extensions in
  `internal/pgp/shared_projection.go`.

Release surface algorithms include RSA, ECDSA and EdDSA key generation plus
OpenPGP message and signature processing.

### Backup Encryption

PGP Client Go writes encrypted backup archives using:

- Argon2id key derivation from `golang.org/x/crypto/argon2`;
- AES-256-GCM from Go's standard `crypto/aes` and `crypto/cipher` packages.

The app also reads MacPGP encrypted V1/V2 backup envelopes using
PBKDF2-HMAC-SHA256 and AES-256-GCM compatibility paths.

### System Credential Vault

Saved passphrases use `github.com/zalando/go-keyring`, which maps to the
platform credential vault. That is credential storage, not the app's primary
cryptography implementation.

## EAR Classification Rationale

Recommended working position:

- Treat PGP Client Go as mass-market encryption software, likely `ECCN 5D992.c`
  (`MMKT`) under the BIS mass-market / License Exception ENC path.

Why this is the recommended position:

- the app is ordinary end-user object-code software intended for desktop
  distribution;
- the cryptography in evidence is industry-standard and published;
- the app is not an SDK, toolkit, chip component, network infrastructure
  product, or digital-forensics tool based on the current repo contents.

This is an engineering release position, not a formal legal opinion or CCATS.
If the company obtains outside-counsel or BIS guidance, that guidance supersedes
this document and should be linked from the release evidence bundle.

## France Declaration

The current App Store listing draft uses all-territory availability, so France
is in scope unless the release owner changes the territory plan before
submission. If France remains enabled, upload the French encryption declaration
before upload day and archive the status or approval proof with release
artifacts.

## Info.plist Recommendation

Recommended value:

- `ITSAppUsesNonExemptEncryption = YES`

Rationale:

- `NO` would be incorrect for the current app because it ships general-purpose
  cryptography beyond Apple-OS-only exempt usage.
- After Apple approves any required declaration, add the Apple-issued
  `ITSEncryptionExportComplianceCode` value to the submitted target
  configuration if Apple provides one.
- Do not invent an export-compliance code and do not set
  `ITSAppUsesNonExemptEncryption = NO` to bypass the questionnaire.

This repo change intentionally does not add plist keys yet. The document and
release checklist are the immediate submission-prep artifacts; plist automation
should be added only when the team is ready to manage Apple-issued codes in the
shipping target configuration.

## Submission Owner Checklist

1. Confirm the territory plan in `docs/APP_STORE_LISTING.md` is still current.
2. Reuse the answers above in App Store Connect:
   `usesEncryption = Yes`, `exempt = No`,
   `containsProprietaryCryptography = No`,
   `containsThirdPartyCryptography = Yes`.
3. Upload the French declaration before upload day if France remains enabled.
4. Record any Apple export-compliance code or approval status.
5. Archive final answers, receipts, Apple approval history and release-version
   mapping in the release evidence bundle or secure compliance store.
6. Re-review this document whenever cryptography libraries, algorithms,
   territory availability, backup encryption, or shipped targets change.
