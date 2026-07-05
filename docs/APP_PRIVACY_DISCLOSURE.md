# PGP Client Go App Privacy Disclosure

Snapshot date: 2026-07-05.

This document converts the source-backed audit in `DATA_FLOW_AUDIT.md` into App
Store Connect privacy-answer guidance, privacy manifest coverage and privacy
policy checks.

## Recommended App Store Connect Answer

Do not rely on a blanket `No, we do not collect data from this app.` answer
unless the shipped keyserver configuration is separately validated against
Apple's retention and publication rules.

## Basis For That Answer

PGP Client Go does not contain:

- developer analytics;
- crash reporting SDKs;
- advertising SDKs;
- tracking code;
- a developer-operated backend;
- remote notification delivery.

The app's network behavior is limited to user-initiated requests to public
OpenPGP keyservers for search, fetch, refresh and public-key upload.

Why the servicing-request exception cannot be assumed:

- the app itself does not retain transmitted data off-device;
- the repo contains no bundled third-party partner SDK that collects user data;
- public keyservers can retain uploaded keys or request logs;
- keyserver retention must be reviewed before relying on Apple's
  servicing-request exception during App Store Connect submission.

Primary artifacts:

- `DATA_FLOW_AUDIT.md`
- `APP_PRIVACY_ANSWERS.md`
- `PRIVACY_POLICY_VERIFICATION.md`
- `website/privacy.html`

## Reviewer Notes By Feature

### Local Storage

PGP Client Go stores key material, metadata and settings locally under
`~/Library/Application Support/pgp-client-go` or a user-configured data
directory. The signed macOS build may also write a public-only App Group
projection at
`~/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared/keys.pgp`.

### Keychain

Passphrases are stored in the system credential vault only when the user chooses
to remember them. The app also has an in-memory passphrase cache that is cleared
by explicit lock, lifecycle and macOS sleep/session events.

### Clipboard

Clipboard reads and writes are explicit user actions. Clipboard contents are not
transmitted to a developer service.

### Network

Keyserver requests are user-initiated. Data that may leave the device includes:

- search text;
- key IDs and fingerprints;
- downloaded public keys;
- uploaded public keys and public user IDs.

Secret keys, passphrases, trust notes, verification metadata and backup files
are not uploaded by keyserver flows.

### Notifications

Notifications are local-only and are not backed by a remote notification service.

## Privacy Manifest Coverage

Current submission position:

- include `macos/PrivacyInfo.xcprivacy` in the main app bundle;
- include target-specific `PrivacyInfo.xcprivacy` files in Finder Sync, Quick
  Look, Thumbnail and Share Extension bundles;
- review manifests against the exact signed release candidate before submission.

## Privacy Policy Alignment

Policy status after adding `website/privacy.html`:

| Topic | Status | Notes |
| --- | --- | --- |
| No analytics / tracking | Aligned | Policy states no analytics, advertising, tracking, telemetry upload or developer-operated backend. |
| Local storage paths | Aligned | Policy names Application Support and App Group projection paths. |
| Keychain use | Aligned | Policy states passphrases are stored only when the user chooses to remember them. |
| Clipboard access | Aligned | Policy states access is user-initiated and local. |
| Keyserver network use | Aligned | Policy states requests are user-initiated and limited to public key material, search text, key IDs and fingerprints. |
| Notifications | Aligned | Policy states notifications are local-only. |

## Submission Position

Submission-ready privacy position for the current codebase:

1. App Store Connect App Privacy: do not submit the blanket `No, we do not
   collect data from this app.` answer until shipped keyserver retention and
   publication behavior is reviewed.
2. Privacy manifests: required for the main app and native extension bundles.
3. Privacy policy: `website/privacy.html` matches the audited shipped behavior.
4. Remaining privacy blocker: complete the keyserver retention review required
   for any claimed servicing-request exception.
