# Feature Parity Matrix

Snapshot date: 2026-07-04.

This matrix compares `PGP-Client-go` with the sibling native macOS app in
`../MacPGP-dev`. It uses the current checkout, not release marketing copy alone.

Status values:

- Parity: comparable user-facing capability exists in this Go/Fyne app.
- Partial: a useful subset exists, but MacPGP has additional variants, safeguards
  or native integration.
- Alternative: this app intentionally provides a cross-platform substitute rather
  than the native MacPGP surface.
- Gap: MacPGP has the feature and this app does not.
- Extra: this app has a capability that is not a MacPGP v1 focus.

| Area | MacPGP surface in `../MacPGP-dev` | PGP Client Go status | Notes |
|---|---|---|---|
| Platform target | Native SwiftUI macOS app for Apple Silicon and modern macOS | Alternative | Go/Fyne targets macOS, Linux and Windows from one codebase. This trades native macOS extension depth for portability. |
| Main app navigation | Keyring, Encrypt, Decrypt, Sign, Verify, Settings and backup flows | Parity | The Go sidebar and menus expose the same core work areas. |
| Key generation algorithms | RSA, ECDSA P-256/P-384/P-521 and EdDSA Ed25519/X25519 | Partial | Go generates RSA 2048, 3072 or 4096-bit keys and EdDSA 256-bit keys. ECDSA P-256/P-384/P-521 generation remains missing. Imported ECC keys may be displayed if parsed by the OpenPGP stack. |
| Key generation options | Identity, expiration, passphrase protection and saved passphrase support | Parity | Go supports name, email, comment, algorithm, supported key size, expiration days, passphrase and optional system-vault storage. |
| Expiration editing | Existing supported secret keys can have expiration changed | Parity | Go edits supported secret-key expiration from key details and the CLI, including clearing expiration to "never". |
| Expiration enforcement | Expired keys are excluded/rejected for encryption and signing | Parity | Go recipient and signer selectors filter expired keys; service extraction recomputes expiration from loaded key material. |
| Revocation workflow | Generate, import and apply revocation certificates; manage revocation from key details | Partial | Go can revoke a local secret key in place and export or publish the revoked key. It does not expose standalone revocation certificate generation, import or apply flows. |
| Import keys | Public and private key import | Parity | Go accepts binary or ASCII-armored OpenPGP key bundles. |
| Export keys | Public and private key export for sharing or backup | Partial | Go exports ASCII-armored public or private keys. It does not offer a binary key export option. |
| Delete keys | Delete local keyring entries | Parity | Go deletes local key material, cache entries and stored passphrases. |
| Keyring browsing | Searchable key list with key metadata and details | Parity | Go supports search, public/secret/invalid filters, sorting, key details, identities, algorithm, dates and status. |
| Fingerprint review | Fingerprint display and verification support | Parity | Go supports formatted fingerprint display, copy, manual comparison and a local verified flag. |
| Local trust | Per-key trust level and trust warnings | Parity | Go stores unknown/never/marginal/full/ultimate trust, records verification metadata and warns before encrypting to unverified or weakly trusted recipients. |
| Web of Trust graph | Explicitly postponed outside MacPGP v1 scope | Parity | Not implemented in either app's current release boundary. |
| Text encryption | Encrypt messages for one or more recipients, optional signer, armored output | Parity | Go supports multiple recipients, optional embedded signature, ASCII armor, compression and copy/save output. |
| File encryption | Encrypt files for one or more recipients, optional signer, armored or binary output | Parity | Go streams file encryption and commits output atomically after success. |
| Symmetric password encryption | Not a MacPGP v1 headline surface | Extra | Go supports password-only encryption and decryption for text, files and CLI automation. |
| Text decryption | Decrypt OpenPGP messages | Parity | Go decrypts armored messages, supports private-key or password mode and reports embedded signature status. |
| File decryption | Decrypt OpenPGP files with bounded memory behavior | Parity | Go streams plaintext to a temporary file and promotes it only after successful completion. It also inspects recipient packets to avoid prompting for unrelated keys when possible. |
| Embedded signature handling | Verify embedded signatures where public keys are available | Parity | Go reports signer key ID, validity, timestamp and errors for encrypted messages/files with embedded signatures. |
| Signing | Sign messages and files | Parity | Go supports detached, inline and cleartext signatures for text and files. File cleartext signing currently reads the input file into memory; detached and inline file signing stream. |
| Verification | Verify detached, inline and cleartext signatures | Parity | Go supports text and file verification, signer attribution and verified inline output commit only after validation. |
| ASCII armor and binary message formats | Armored and binary message/signature flows | Parity | Go supports armored or binary encryption/signing outputs for file workflows and armored text workflows. Key export is armored-only. |
| Streaming large files | Path-based streaming encrypt/decrypt/sign/verify in the main app | Partial | Go streams encrypt, decrypt, detached sign, inline sign and detached/inline verify paths. Cleartext file signing and cleartext verification use in-memory data paths. |
| Transactional output safety | Temporary output and commit-only-on-success behavior | Parity | Go centralizes atomic file writes and avoids publishing verified inline output before cryptographic validation completes. |
| Cancel/lock commit gate | MacPGP invalidates pending file commits on cancel, lock, sleep and session switch | Partial | Go honors `context.Context` in copy loops and has atomic output, but the UI does not expose cancel controls or automatic lock-on-sleep/session-switch commit invalidation. |
| Passphrase storage | macOS Keychain-backed saved passphrases | Partial | Go uses `go-keyring`, mapping to macOS Keychain, Linux Secret Service/KWallet and Windows Credential Manager. It does not have MacPGP's macOS-specific lock/sleep integration. |
| Session passphrase cache and lock | Temporary cache plus lock action and system-triggered locking | Partial | Go has a configurable TTL cache and manual "Lock now"; it lacks MacPGP's automatic lock on sleep/session switch. |
| Session state persistence | Preserve release-visible workflow state | Gap | Go persists preferences and key metadata, but does not restore in-progress Encrypt/Decrypt/Sign/Verify form state after restart. |
| Backup creation | Encrypted backup wizard | Parity | Go creates encrypted `.pgpbackup` archives containing keys, metadata and settings. |
| Backup restore | Restore keys and optionally settings | Parity | Go restores backup keys, merges local metadata and can restore settings from GUI or CLI. |
| Backup format | MacPGP V2 uses PBKDF2-HMAC-SHA256 and AES-256-GCM; reads V1 and V2 | Alternative | Go uses its own versioned `PGPCLIENTBACKUP1` Argon2id and AES-256-GCM format. The formats are intentionally incompatible. |
| Backup reminders | Configurable reminder and notification-oriented release flow | Partial | Go tracks last backup and displays a status reminder after launch; it does not schedule native notifications. |
| Keyserver search | Search configured HKP/HKPS servers | Parity | Go supports HKP machine-readable search through an HTTPS keyserver URL. |
| Keyserver import | Fetch and import selected public keys | Parity | Go imports from a fingerprint or key ID, updates `LastKeyserverSync` and validates selected search-result imports against the expected fingerprint before saving. |
| Keyserver upload | Publish a public key | Parity | Go uploads armored public keys to the configured keyserver. |
| Keyserver refresh | Refresh an existing local key from a keyserver | Parity | Go refreshes an existing local key by fingerprint from the configured keyserver, rejects mismatched key material and records `LastKeyserverSync`. |
| Keyserver transport policy | Secure defaults, typed errors, explicit insecure search opt-in and insecure upload prohibition | Partial | Go requires HTTPS for configured servers, except localhost test cases. This is simpler and stricter, but lacks MacPGP's typed insecure-transport opt-in UX and refresh/upload policy distinctions. |
| File open handoff | Open files from Finder/extensions into the correct app flow | Alternative | Go handles process arguments and drag-and-drop routing by extension/content. Finder handoff is via "Open With", CLI or Automator Quick Actions. |
| Finder Sync extension | Finder badges and context menu actions for supported encrypted/plain files | Gap | Fyne does not ship native Finder Sync targets. Go documents `Open With`, CLI and Automator alternatives. |
| Quick Look extension | Metadata-only encrypted-file preview | Gap | Go has no Quick Look extension or encrypted-file metadata preview outside the app. |
| Thumbnail extension | Custom thumbnails for encrypted files | Gap | Go has no Thumbnail Extension target. |
| Share extension | macOS share-sheet encryption UI | Gap | Go has no Share Extension. The closest substitutes are drag-and-drop, file open routing, CLI and Automator. |
| Shared App Group key projection | Public-key-only `group.com.macpgp.shared/keys.pgp` for extensions | Gap | Go has no App Group container because it has no extension targets. |
| Reveal output in Finder | Native reveal selected output files | Gap | Go shows output paths in status text and dialogs but does not call Finder to reveal completed output. |
| Localization | Localized app and extension strings for multiple locales | Gap | Go currently presents English UI strings. The `Language` setting is persisted but no localized resource catalog is wired. |
| Settings | Defaults for keys, armor, passphrases, keyservers, backups and safety prompts | Partial | Go has preferences for default armor, RSA size, expiration days, passphrase remembering, cache TTL, delete confirmation, key ID display, keyserver, backup interval and trust warnings. MacPGP also has algorithm defaults, richer localization and notification settings. |
| CLI automation | Not a MacPGP v1 focus | Extra | Go ships `pgp-client-cli` for list, generate, import/export, encrypt/decrypt, sign/verify, backup/restore, keyserver and lock operations. |
| Cross-platform packaging | Developer ID signed/notarized DMG and App Store-oriented assets | Alternative | Go has build/package scripts for native Fyne bundles, but no Developer ID signing, notarization, App Store metadata or extension embedding pipeline. |
| Privacy/release compliance docs | App privacy answers, privacy manifests, export compliance and release guardrails | Partial | Go has `SECURITY.md`, notices and validation docs, but not Mac App Store privacy manifests, screenshot provenance or extension release guardrails. |
| Automated tests | Xcode unit, integration and UI tests plus manual extension gates | Partial | Go has service, storage, atomic-write and Fyne rendering tests. It has no native-extension or macOS App Store release-gate coverage. |

## Highest-Value Parity Gaps

1. Native macOS extensions: Finder Sync, Quick Look, Thumbnail and Share
   Extension require Xcode App Extension targets, entitlements, signing and App
   Group review. They are outside pure Fyne scope.
2. ECC key generation: MacPGP generates ECDSA and EdDSA keys; Go now generates
   EdDSA, but ECDSA P-256/P-384/P-521 generation remains missing.
3. Existing-key lifecycle tools: Go lacks standalone revocation certificate
   generation/import/apply workflows.
4. Keyserver hardening parity: Go has search/import/refresh/upload over HTTPS
   and selected-result fingerprint binding, but lacks MacPGP's richer typed
   transport-policy UX.
5. Native lifecycle behavior: Go lacks restart restoration for in-progress
   workflows, native notification scheduling and automatic lock-on-sleep or
   session-switch behavior.
6. Localization and release packaging: Go does not yet have localized resources,
   notarization/App Store assets, privacy manifests or extension release
   guardrails.

## Evidence Reviewed

Go/Fyne app:

- `README.md`
- `docs/MACOS_INTEGRATION.md`
- `docs/ARCHITECTURE.md`
- `cmd/pgp-client-cli/main.go`
- `internal/model/types.go`
- `internal/pgp/service.go`
- `internal/pgp/operations.go`
- `internal/pgp/file_ops.go`
- `internal/pgp/backup.go`
- `internal/pgp/keyserver.go`
- `internal/ui/app.go`
- `internal/ui/keyring.go`
- `internal/ui/operations.go`
- `internal/ui/settings.go`

MacPGP:

- `../MacPGP-dev/README.md`
- `../MacPGP-dev/docs/V1_SCOPE.md`
- `../MacPGP-dev/docs/RELEASE_TEST_MATRIX.md`
- `../MacPGP-dev/docs/LARGE_FILE_CRYPTO.md`
- `../MacPGP-dev/docs/SHARED_STORAGE.md`
- `../MacPGP-dev/docs/BACKUP_FORMAT.md`
- `../MacPGP-dev/MacPGP/MacPGP/Features`
- `../MacPGP-dev/MacPGP/MacPGP/Core/Services`
- `../MacPGP-dev/MacPGP/FinderSyncExtension`
- `../MacPGP-dev/MacPGP/QuickLookExtension`
- `../MacPGP-dev/MacPGP/ThumbnailExtension`
- `../MacPGP-dev/MacPGP/ShareExtension`
