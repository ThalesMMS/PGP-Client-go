# PGP Client Go App Privacy Answers

Snapshot date: 2026-07-05.

This document records the recommended App Store Connect App Privacy answers for
the current PGP Client Go macOS candidate. It is derived from the source-backed
audit in `docs/PRIVACY_COMPLIANCE.md` and must be reviewed again before a real
App Store submission.

## Top-Level Answer

Current recommendation:

```text
Do not select "No, we do not collect data from this app." for the current build
until the shipped keyserver configuration is reviewed against Apple's retention
and publication rules.
```

## Position Summary

PGP Client Go's local-only behavior does not create a developer-operated
collection path:

- the app includes no analytics SDKs;
- the app includes no advertising SDKs;
- the app includes no tracking technologies;
- the app includes no crash-report upload service;
- the app includes no developer-operated backend;
- key management, message processing, file processing, clipboard handling,
  backup creation and local notifications occur on the user's device.

Keyserver communication still needs App Store Connect review because:

- it is user-initiated;
- it uses public OpenPGP keyserver infrastructure, not developer-operated
  infrastructure;
- it can involve public key material, public user IDs, search terms, key IDs or
  fingerprints;
- enabled keyserver operators may retain or publish some of that data beyond
  servicing the request in real time.

## Categories That Remain Not Collected

For local-only features, the categories below remain `Not Collected`.

| Category | Answer | Rationale |
| --- | --- | --- |
| Health & Fitness | Not Collected | No health data features exist. |
| Financial Info | Not Collected | No payments, billing, credit, or financial account features exist. |
| Location | Not Collected | No location APIs or location-derived features exist. |
| Sensitive Info | Not Collected | The app handles cryptographic material locally, but it does not collect sensitive personal data for developer or advertising use. |
| Contacts | Not Collected | No Contacts framework integration exists. |
| Browsing History | Not Collected | No web browsing history collection exists. |
| Purchases | Not Collected | No in-app purchase or purchase tracking exists. |
| Usage Data | Not Collected | The app includes no telemetry, analytics, or product interaction upload path. |
| Diagnostics | Not Collected | No crash reporting or diagnostics upload service exists. |

## Categories Requiring Keyserver Review

Review these App Store Connect categories before submission if keyserver search,
fetch, refresh, or upload remains enabled:

- `Contact Info`: public key user IDs can contain names and email addresses.
- `User Content`: uploaded public keys and public user IDs may be retained or
  published by keyserver operators.
- `Search History`: keyserver search terms may be retained in server logs.
- `Identifiers`: key IDs and fingerprints appear in keyserver fetch and refresh
  requests.

## Feature Notes

### Local Storage

PGP Client Go stores app-owned data locally:

- main config root: `~/Library/Application Support/pgp-client-go`;
- public and secret OpenPGP keys;
- local trust metadata, verification metadata and settings;
- encrypted and unencrypted backup archives selected by the user;
- shared public-key projection at
  `~/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared/keys.pgp`
  when the signed macOS App Group is available.

The App Group identifier is `group.com.thalesmms.pgpclientgo.shared`.

### Passphrases

Passphrases stay local. When the user opts to remember a passphrase, the app
uses the system credential vault through `go-keyring`. The in-memory passphrase
cache is cleared by lock, lifecycle and macOS sleep/session events.

### Clipboard

Clipboard reads and writes are user-triggered through explicit copy, encrypt,
decrypt, sign, verify, or Services menu actions. Clipboard contents are not sent
to a developer service.

### Keyservers

Keyserver requests are user-initiated and can send search text, key IDs,
fingerprints, downloaded public keys or uploaded public keys to the selected
keyserver. Secret keys and passphrases are not sent to any keyserver.

HTTPS keyservers are the default. HTTP keyserver lookup requires explicit opt-in,
and public-key upload over HTTP is rejected before sending a request.

## Privacy Manifest Coverage

The main app privacy manifest is `macos/PrivacyInfo.xcprivacy`. Extension
manifests exist for:

- `macos/extensions/FinderSyncExtension/PrivacyInfo.xcprivacy`
- `macos/extensions/QuickLookExtension/PrivacyInfo.xcprivacy`
- `macos/extensions/ThumbnailExtension/PrivacyInfo.xcprivacy`
- `macos/extensions/ShareExtension/PrivacyInfo.xcprivacy`

Packaging copies the main manifest into the app bundle and copies each extension
manifest into the corresponding `.appex` resource directory. Before App Store
submission, review every submitted bundle's manifest against the signed
candidate and the App Store asset set.

## Submission Guidance

1. Do not use the blanket `No, we do not collect data from this app.` answer
   until the shipped keyserver operators' retention and publication behavior is
   reviewed.
2. If keyserver features remain enabled, review the affected categories above
   against the configured keyservers and Apple's App Privacy definition.
3. Keep this document aligned with `docs/PRIVACY_COMPLIANCE.md`,
   `docs/APP_STORE_LISTING.md` and the signed release evidence bundle.
