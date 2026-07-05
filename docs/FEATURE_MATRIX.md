# Feature Parity Matrix

Snapshot date: 2026-07-05.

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
| Keyboard shortcuts | Native command shortcuts for generate, import, keyserver search, backup, restore, clipboard encryption/decryption and lock | Parity | Go assigns MacPGP-equivalent shortcuts for generate, import, keyserver search, backup, restore, clipboard encrypt/decrypt and lock. |
| Key generation algorithms | RSA, ECDSA P-256/P-384/P-521 and EdDSA Ed25519/X25519 | Parity | Go generates RSA 2048, 3072 or 4096-bit keys, ECDSA P-256/P-384/P-521 keys and EdDSA 256-bit keys. |
| Key generation options | Identity, expiration, passphrase protection and saved passphrase support | Parity | Go supports name, email, comment, algorithm, supported key size, expiration days, passphrase and optional system-vault storage. |
| Expiration editing | Existing supported secret keys can have expiration changed | Parity | Go edits supported secret-key expiration from key details and the CLI, including clearing expiration to "never". |
| Expiration enforcement | Expired keys are excluded/rejected for encryption and signing | Parity | Go recipient and signer selectors filter expired keys; service extraction recomputes expiration from loaded key material, and the UI refreshes cached key validity on app foreground plus macOS system-clock and calendar-day changes. |
| Revocation workflow | Generate, import and apply revocation certificates; manage revocation from key details | Parity | Go can revoke a local secret key in place, generate armored revocation certificates from key details or CLI, and apply a saved certificate to the matching local key. |
| Import keys | Public and private key import | Parity | Go accepts binary or ASCII-armored OpenPGP key bundles. |
| Export keys | Public and private key export for sharing or backup | Parity | Go exports public or private keys as ASCII-armored text by default or binary OpenPGP packets from the GUI format chooser and CLI `--armor=false`. |
| Delete keys | Delete local keyring entries | Parity | Go deletes local key material, cache entries and stored passphrases. |
| Keyring browsing | Searchable key list with key metadata and details | Parity | Go supports search, public/secret/invalid filters, sorting, key details, identities, algorithm, dates and status. |
| Fingerprint review | Fingerprint display, copy, manual comparison and verified flag | Parity | Go supports formatted fingerprint display, clipboard copy, manual comparison against a trusted-channel value and a local verified flag. |
| Fingerprint verification aids | QR display and text-to-speech read-aloud helpers for fingerprint verification | Parity | Go key details now expose QR display plus NATO-style phonetic read-aloud helpers for fingerprints, matching MacPGP's verification aids while launching the platform text-to-speech command asynchronously. |
| Local trust | Per-key trust level and trust warnings | Parity | Go stores unknown/never/marginal/full/ultimate trust, records verification metadata and warns before encrypting to unverified or weakly trusted recipients. |
| Web of Trust graph | Explicitly postponed outside MacPGP v1 scope | Parity | Not implemented in either app's current release boundary. |
| Text encryption | Encrypt messages for one or more recipients, optional signer, armored output | Parity | Go supports multiple recipients, optional embedded signature, ASCII armor, compression and copy/save output. |
| File encryption | Encrypt files for one or more recipients, optional signer, armored or binary output | Parity | Go streams file encryption and commits output atomically after success. |
| Symmetric password encryption | Not a MacPGP v1 headline surface | Extra | Go supports password-only encryption and decryption for text, files and CLI automation. |
| Text decryption | Decrypt OpenPGP messages | Parity | Go decrypts armored messages, supports private-key or password mode and reports embedded signature status. |
| Clipboard menu text actions | App menu clipboard encrypt/decrypt commands | Parity | Go exposes one-command clipboard encrypt/decrypt menu actions with MacPGP-equivalent shortcuts. Clipboard encryption uses the selected text recipients, optional signer and trust/passphrase flow; clipboard decryption retries with supplied private-key passphrases and replaces the clipboard after success. |
| File decryption | Decrypt OpenPGP files with bounded memory behavior | Parity | Go streams plaintext to a temporary file and promotes it only after successful completion. It also inspects recipient packets to avoid prompting for unrelated keys when possible. |
| Embedded signature handling | Verify embedded signatures where public keys are available | Parity | Go reports signer key ID, validity, timestamp and errors for encrypted messages/files with embedded signatures. |
| Signing | Sign messages and files | Parity | Go supports detached, inline and cleartext signatures for text and files. Path-based file signing streams detached, inline and cleartext modes. |
| Verification | Verify detached, inline and cleartext signatures | Parity | Go supports text and file verification, signer attribution and verified inline output commit only after validation. |
| ASCII armor and binary message formats | Armored and binary message/signature flows | Parity | Go supports armored or binary encryption/signing outputs for file workflows, armored text workflows and armored or binary key export. |
| Streaming large files | Path-based streaming encrypt/decrypt/sign/verify in the main app | Parity | Go streams encrypt, decrypt, detached sign, inline sign, cleartext sign and detached/inline/cleartext verify paths, with cleartext verification normalizing signed content through temporary files instead of the text verifier's in-memory decode path. |
| Transactional output safety | Temporary output and commit-only-on-success behavior | Parity | Go centralizes atomic file writes and avoids publishing verified inline output before cryptographic validation completes. |
| Cancel/lock commit gate | MacPGP invalidates pending file commits on cancel, lock, sleep and session switch | Parity | Go honors `context.Context` in copy loops, uses atomic output, exposes Cancel controls for path-based file crypto, cancels active work when the session locks, and wires macOS sleep/display-sleep/session-switch notifications into that same lock path. |
| Passphrase storage | macOS Keychain-backed saved passphrases | Parity | Go uses `go-keyring`, mapping to macOS Keychain, Linux Secret Service/KWallet and Windows Credential Manager. It clears the in-memory cache on manual lock, app background/stop and macOS sleep/display-sleep/session-switch events, and Settings can clear stored vault passphrases for local private keys. |
| Session passphrase cache and lock | Temporary cache plus lock action and system-triggered locking | Parity | Go has a configurable TTL cache, manual "Lock now", automatic cache clearing when Fyne reports app background/stop lifecycle events, registered visible password field clearing, and direct macOS NSWorkspace hooks for sleep, display sleep and session switch. |
| Session state persistence | Preserve release-visible workflow state | Parity | Go keeps Encrypt/Decrypt/Sign/Verify draft text, output text, file paths, recipient and signer selections, mode/armor/compression options and the selected message/file tab while navigating inside the app session. Like MacPGP's `SessionStateManager`, this state is ephemeral and does not restore after app relaunch. |
| Encrypted backup creation | Encrypted backup wizard | Parity | Go creates encrypted `.pgpbackup` archives containing keys, metadata and settings. |
| Backup variants | Optional unencrypted backup archive plus per-key paper backup | Parity | Go supports encrypted and unencrypted archive creation, private-key export and per-key paper backup with printable text plus QR for small armored secret keys. |
| Backup restore | Restore encrypted or unencrypted backup archives | Parity | Go restores its encrypted and unencrypted `.pgpbackup` keys, merges local metadata and can restore settings from GUI or CLI, imports MacPGP unencrypted backup payloads with checksum validation, and opens MacPGP encrypted V1/V2 backup envelopes before validating and importing their inner payloads. |
| Backup format | MacPGP V2 uses PBKDF2-HMAC-SHA256 and AES-256-GCM; reads V1 and V2 | Alternative | Go writes its own versioned `PGPCLIENTBACKUP1` Argon2id and AES-256-GCM format, while reading MacPGP plaintext payloads and encrypted V1/V2 envelopes for restore compatibility. |
| Backup reminders | Configurable reminder and notification-oriented release flow | Parity | Go has an explicit reminder opt-in, configurable interval, last-backup tracking, status and desktop reminders when a backup is missing or overdue, and macOS UserNotifications scheduling for the next reminder when the app is closed. |
| Keyserver search | Search selected enabled HKP/HKPS servers | Parity | Go supports HKP machine-readable search from a dialog server picker populated by enabled bundled presets or a custom URL, with configurable 15/30/60/90 second request timeouts and an explicit HTTP lookup opt-in. Selected-result imports fetch from the same selected server. |
| Keyserver import | Fetch and import selected public keys | Parity | Go imports from a fingerprint or key ID, updates `LastKeyserverSync` and validates selected search-result imports against the expected fingerprint before saving. |
| Keyserver upload | Publish a public key | Parity | Go uploads armored public keys to the configured keyserver. |
| Keyserver refresh | Refresh an existing local key from a keyserver | Parity | Go refreshes an existing local key by fingerprint from the configured keyserver, rejects mismatched key material and records `LastKeyserverSync`. |
| Keyserver transport policy | Secure defaults, typed errors, explicit insecure search opt-in and insecure upload prohibition | Parity | Go defaults to HTTPS, returns typed insecure-transport errors for non-opted-in HTTP keyservers, permits explicit HTTP search/import/refresh, and rejects public-key upload over HTTP before sending a request. |
| File open handoff | Open files from Finder/extensions into the correct app flow | Alternative | Go handles process arguments and drag-and-drop routing by extension/content, preserves multiple ordinary Finder/extension-opened files as an Encrypt batch and preserves multiple encrypted Finder/extension-opened files as a Decrypt batch. Keys and signatures still route to their dedicated single-file flows; Finder handoff is via "Open With", CLI or Automator Quick Actions. |
| macOS Services menu | System-wide selected-text Encrypt, Decrypt and Sign services | Parity | Go packaged macOS builds declare `NSServices` entries and register an AppKit services provider for selected-text encrypt, decrypt and cleartext sign. The Services callback now prompts for recipients before encryption and for a secret key plus passphrase before decryption or signing, then passes explicit selections into the shared operation path and writes the result back to the Services pasteboard. Encryption against imported public-only recipients is covered. |
| Finder Sync extension | Finder badges and context menu actions for supported encrypted/plain files | Partial | Go now has a Finder Sync extension scaffold with localized resources, source, Info.plist, privacy manifest and sandbox/App Group entitlements; the source resolves the containing app before falling back to bundle lookup, filters the Decrypt context action to encrypted selected files and records failed open attempts in an App Group error queue, and the main app drains that queue on startup to surface the failure. macOS packaging builds an executable `.appex` and embeds it under `Contents/PlugIns`. Local Apple Development signing proves the expected entitlements embed, but it is not yet Developer ID/Gatekeeper-validated under Finder. |
| Quick Look extension | Metadata-only encrypted-file preview | Partial | Go now has a Quick Look preview extension with localized metadata sections for encryption information, recipient key IDs parsed from bounded OpenPGP headers, file information and open-in-app guidance, plus Info.plist, privacy manifest, App Group entitlement and supported OpenPGP content types. macOS packaging builds an executable `.appex` and embeds it under `Contents/PlugIns`. Local Apple Development signing proves the expected entitlements embed, but it is not yet Developer ID/Gatekeeper-validated under Quick Look. |
| Thumbnail extension | Custom thumbnails for encrypted files | Partial | Go now has a Thumbnail extension scaffold with localized resources, source, Info.plist, privacy manifest, sandbox entitlement and supported OpenPGP content types; the provider renders only encrypted OpenPGP files after header detection and lets keys/signatures fall back to default thumbnails. macOS packaging builds an executable `.appex` and embeds it under `Contents/PlugIns`. Local Apple Development signing proves the sandbox entitlement embeds, but it is not yet Developer ID/Gatekeeper-validated by Quick Look thumbnailing. |
| Share extension | macOS share-sheet encryption UI | Partial | Go now has a Share extension with six-locale resources, source, Info.plist, privacy manifest, sandbox/App Group/read-write entitlements, a 10-file activation rule, file list UI and searchable selectable recipients loaded from the shared public `keys.pgp` projection. It accepts direct file URLs plus provider file/data representations copied into temporary files through non-blocking item-provider loading, shows localized loading, empty-key, unsupported-file, missing-helper and encryption-failure states, stages shared inputs inside the App Group container, invokes the bundled `pgp-client-cli share-encrypt` helper against the public-only key bundle, and copies `.gpg` outputs next to the shared source files with collision-safe names. The helper does not read the canonical key store and does not support password mode or signing. It is not yet Developer ID/Gatekeeper-validated from the macOS share sheet. |
| Shared App Group key projection | Public-key-only `group.com.macpgp.shared/keys.pgp` for extensions | Partial | Go now maintains an atomically rewritten public-key-only `shared/keys.pgp` projection under its config root, repairs stale projection contents on service startup and mirrors the same public-only `keys.pgp` into the macOS App Group container when `group.com.thalesmms.pgpclientgo.shared` resolves or an isolated validation container is supplied. It does not yet have a Developer ID/Gatekeeper runtime run proving App Group container access under sandboxing. |
| Reveal output in Finder | Native reveal selected output files | Parity | Go enables a Reveal action after successful file encrypt, decrypt, sign and verified-output workflows; on macOS it calls Finder selection through `open -R`, with Explorer and `xdg-open` fallbacks on other platforms. |
| Localization | Localized app and extension strings for multiple locales | Parity | Go now honors the persisted language setting for the full main-app UI catalog across English, Portuguese, German, Spanish, French and Simplified Chinese, matching MacPGP's six-locale set. The native extension scaffolds also ship English, Portuguese, German, Spanish, French and Simplified Chinese resource catalogs. CI checks catalog key parity, hard-coded UI strings, source-level non-English fallback absence and representative non-English surface translations across shared chrome, Keyring, key details/trust, key management dialogs, revocation, Settings, key generation, keyserver search/import, backup, paper backup and Encrypt/Decrypt/Sign/Verify workflows. |
| Settings | Defaults for keys, armor, passphrases, keyservers, backups and safety prompts | Parity | Go has localized preferences for language, default armor, key algorithm, algorithm-specific key size, expiration days, passphrase remembering, cache TTL, clear-vault action, delete confirmation, key ID display, enabled keyserver presets, default/custom keyserver URL, keyserver timeout, per-server HTTP keyserver opt-ins, backup reminder opt-in/interval, contextual notification permission copy and trust warnings across English, Portuguese, German, Spanish, French and Simplified Chinese. |
| CLI automation | Not a MacPGP v1 focus | Extra | Go ships `pgp-client-cli` for list, generate, import/export, revocation certificates, encrypt/decrypt, sign/verify, backup/restore, keyserver and lock operations, plus `share-encrypt` for extension/helper encryption from a public-only key bundle. |
| Cross-platform packaging | Developer ID signed/notarized DMG and App Store-oriented assets | Alternative | Go has build/package scripts for native Fyne bundles, embedded native extension bundles, the embedded Share encryption helper, a dry-run-tested Developer ID signing/notarization script for the helper, app, extensions and optional compressed DMG handoff, and a release-evidence capture script for signed-runtime QA sign-off. The signing script preflights the requested Developer ID identity before touching nested bundles. It still has no credential-produced notarized artifact or submitted App Store record. |
| Privacy/release compliance docs | App privacy answers, privacy manifests, export compliance and release guardrails | Alternative | Go has `SECURITY.md`, `THIRD_PARTY_NOTICES.md`, validation docs, a signing reference, a release test matrix, a manual testing guide, a draft App Store listing, `docs/DATA_FLOW_AUDIT.md`, `docs/APP_PRIVACY_DISCLOSURE.md`, `docs/APP_PRIVACY_ANSWERS.md`, `docs/PRIVACY_POLICY_VERIFICATION.md`, `docs/EXPORT_COMPLIANCE.md`, `docs/APP_STORE_ASSETS.md`, `website/privacy.html`, screenshot manifest/provenance tooling and release privacy/compliance guardrails covering data flows, app privacy position, exact release-critical crypto dependency metadata, export compliance, privacy-manifest applicability, screenshot provenance, release evidence capture and release checklist. macOS packaging now embeds draft privacy manifests for the main app and native extension surfaces. App Store submission artifacts remain incomplete until extension targets are signed and runtime-validated. |
| Automated tests | Xcode unit, integration and UI tests plus manual extension gates | Partial | Go has service, storage, atomic-write, backup compatibility, shared public/App Group projection, extension-ready public-bundle encryption, Finder Sync queued-error startup delivery, multi-file plaintext and encrypted initial-open routing, single- and multi-file Share handoff consumption, visible password field lock-clearing regression coverage, localization-catalog, hard-coded UI string audit and Fyne rendering tests, plus a GitHub Actions CI workflow for formatting, vet, tests and CI-tag builds. A local `scripts/pre-push` gate now mirrors the fast release guardrails before pushes, including `scripts/check-localization-parity.sh`, `scripts/check-crypto-dependency-metadata.sh` and `scripts/macos/check-darwin-bridge-boundaries.sh`, with opt-in full tests and macOS package validation. A macOS package gate compiles the non-`ci` AppKit bridge, validates and Swift-typechecks native extension scaffolds, validates extension localized resources, the Finder Sync App Group error-forwarding and encrypted-selection filtering source contract, the Quick Look bounded recipient-metadata preview source contract, the Thumbnail encrypted-only source contract and the Share searchable App Group recipient-picker, localized error-state, non-blocking provider file/data fallback and bundled helper encryption source contract, checks `scripts/macos/entitlements-manifest.json` with `scripts/macos/check-release-entitlements.sh --source`, runs `scripts/macos/check-quicklook-scope.sh` to keep Quick Look metadata-only and docs free of positive in-preview decryption claims, runs `scripts/macos/check-sensitive-state-lock.sh` so new password fields stay registered for lock clearing, runs `scripts/check-streaming-file-paths.sh` so file-mode crypto remains bounded and path-based, runs `scripts/macos/check-darwin-bridge-boundaries.sh` so Objective-C/cgo bridges stay behind Darwin+cgo build tags with CI fallbacks where needed, runs `scripts/macos/check-extension-scope-consistency.sh` so shipped-extension documentation matches the entitlement manifest, runs `scripts/macos/check-shareextension-in-release.sh` so the Share Extension and helper stay in the release packaging contract, builds executable `.appex` bundles, verifies their Mach-O executable type, packages the app, runs `scripts/macos/check-release-contents.sh` for helper, extension, Info.plist, privacy-manifest and localized-resource embedding, and verifies Services metadata. Release-script tests cover Quick Look scope drift fixtures, entitlement manifest drift fixtures, sensitive-state lock drift fixtures, streaming file-path drift fixtures, crypto dependency metadata drift fixtures, Darwin bridge-boundary drift fixtures, shipped-extension scope drift fixtures, Share Extension release-contract drift fixtures, manual testing guide structure through `scripts/check-manual-testing-guide.sh`, missing signing identity preflight, dry-run signing/notarization command ordering, App Store submission artifacts, screenshot manifest/provenance tooling, release evidence capture dry-run coverage and the signed-runtime validation gate for helper codesign, expected entitlement assertions, Gatekeeper, plug-in discovery assertions, App Group `keys.pgp` and optional packaged-helper `share-encrypt` smoke execution. It still lacks evidence from a Developer ID/notarized embedded-extension runtime run or macOS App Store release gate. |

## Highest-Value Parity Gaps

1. Native macOS integration: Finder Sync, Quick Look, Thumbnail and Share
   Extension source, embedded bundles, Share helper packaging, App Group
   projection mirroring and local signed-entitlement evidence exist, but they
   still need a Developer ID/Gatekeeper runtime run with host-app discovery,
   helper execution and sandbox/App Group evidence.
2. Release packaging: Go does not yet have a credential-produced
   signed/notarized artifact, submitted App Store record or signed-extension
   runtime evidence.

## Evidence Reviewed

Go/Fyne app:

- `README.md`
- `docs/APP_STORE_LISTING.md`
- `docs/DATA_FLOW_AUDIT.md`
- `docs/APP_PRIVACY_DISCLOSURE.md`
- `docs/APP_PRIVACY_ANSWERS.md`
- `docs/PRIVACY_POLICY_VERIFICATION.md`
- `docs/EXPORT_COMPLIANCE.md`
- `docs/APP_STORE_ASSETS.md`
- `docs/MACOS_INTEGRATION.md`
- `docs/PRIVACY_COMPLIANCE.md`
- `docs/SIGNING_REFERENCE.md`
- `docs/RELEASE_TEST_MATRIX.md`
- `docs/MANUAL_TESTING_GUIDE.md`
- `docs/ARCHITECTURE.md`
- `cmd/pgp-client-cli/main.go`
- `cmd/pgp-client-cli/main_test.go`
- `FyneApp.toml`
- `internal/model/types.go`
- `internal/pgp/service.go`
- `internal/pgp/operations.go`
- `internal/pgp/file_ops.go`
- `internal/pgp/service_test.go`
- `internal/pgp/backup.go`
- `internal/pgp/keyserver.go`
- `internal/pgp/shared_projection.go`
- `internal/pgp/shared_projection_app_group_darwin.go`
- `internal/pgp/shared_projection_app_group_default.go`
- `internal/ui/app.go`
- `internal/ui/backup_reminder_scheduler.go`
- `internal/ui/backup_reminder_scheduler_darwin.go`
- `internal/ui/clipboard.go`
- `internal/ui/fingerprint_aids.go`
- `internal/ui/i18n.go`
- `internal/ui/key_validity_refresh.go`
- `internal/ui/key_validity_refresh_darwin.go`
- `internal/ui/keyring.go`
- `internal/ui/operations.go`
- `internal/ui/paper_backup.go`
- `internal/ui/system_lifecycle.go`
- `internal/ui/system_lifecycle_darwin.go`
- `internal/ui/text_services_callback_darwin.go`
- `internal/ui/text_services.go`
- `internal/ui/text_services_provider_darwin.go`
- `internal/ui/workflow_state.go`
- `internal/ui/settings.go`
- `macos/PrivacyInfo.xcprivacy`
- `macos/extensions`
- `macos/entitlements/PGPClient.entitlements`
- `scripts/pre-push`
- `scripts/check-localization-parity.sh`
- `scripts/check-crypto-dependency-metadata.sh`
- `scripts/macos/add-services-plist.sh`
- `scripts/macos/validate-package.sh`
- `scripts/macos/build-extensions.sh`
- `scripts/macos/check-quicklook-scope.sh`
- `scripts/macos/check-sensitive-state-lock.sh`
- `scripts/check-streaming-file-paths.sh`
- `scripts/macos/check-darwin-bridge-boundaries.sh`
- `scripts/macos/check-extension-scope-consistency.sh`
- `scripts/macos/check-shareextension-in-release.sh`
- `scripts/check-manual-testing-guide.sh`
- `scripts/macos/check-release-contents.sh`
- `scripts/macos/check-release-entitlements.sh`
- `scripts/macos/entitlements-manifest.json`
- `scripts/macos/sign-release.sh`
- `scripts/macos/capture-release-evidence.sh`
- `scripts/macos/validate-signed-runtime.sh`
- `scripts/check-screenshots.sh`
- `scripts/record-screenshot-provenance.sh`
- `scripts/package.sh`
- `scripts/hardcoded-ui-strings.allowlist`
- `tools/check-macos-extension-scaffold/main.go`
- `tools/check-macos-release-scripts/main_test.go`
- `tools/check-hardcoded-ui-strings/main.go`

MacPGP:

- `../MacPGP-dev/README.md`
- `../MacPGP-dev/docs/V1_SCOPE.md`
- `../MacPGP-dev/docs/RELEASE_TEST_MATRIX.md`
- `../MacPGP-dev/docs/LOCALIZATION.md`
- `../MacPGP-dev/docs/LARGE_FILE_CRYPTO.md`
- `../MacPGP-dev/docs/SHARED_STORAGE.md`
- `../MacPGP-dev/docs/BACKUP_FORMAT.md`
- `../MacPGP-dev/MacPGP/MacPGP/Info.plist`
- `../MacPGP-dev/MacPGP/MacPGP/MacPGPApp.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Navigation/ContentView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Core/Services/FingerprintAudioService.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Core/Services/ServicesProvider.swift`
- `../MacPGP-dev/MacPGP/Shared/String+FingerprintFormatting.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features`
- `../MacPGP-dev/MacPGP/MacPGP/Core/Security/EncryptedBackupEnvelope.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/Backup/BackupFormat.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/Backup/BackupWorker.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/Backup/BackupWizardView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/Backup/PaperKeyView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/KeyDetails/KeyFingerprintView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/KeyDetails/FingerprintVerificationView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Features/Settings/KeyServerSettingsView.swift`
- `../MacPGP-dev/MacPGP/MacPGP/Core/Services`
- `../MacPGP-dev/MacPGP/FinderSyncExtension`
- `../MacPGP-dev/MacPGP/QuickLookExtension`
- `../MacPGP-dev/MacPGP/ThumbnailExtension`
- `../MacPGP-dev/MacPGP/ShareExtension`
