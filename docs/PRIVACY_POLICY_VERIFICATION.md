# PGP Client Go Privacy Policy Verification

Snapshot date: 2026-07-05.

This document compares `website/privacy.html` against the source-backed findings
in `DATA_FLOW_AUDIT.md`.

## Verification Summary

Overall status: `Verified`

Expected outcome: no policy discrepancy remains for the current shipped app
behavior. Re-run this verification before App Store submission, and whenever
keyserver behavior, storage paths, privacy manifests, notifications, analytics
or extension behavior changes.

## Section Review

| Privacy Policy Topic | Policy Claim | Audit Comparison | Status |
| --- | --- | --- | --- |
| No analytics / tracking | The app does not use analytics, advertising SDKs, tracking technologies or developer-operated data collection services | Matches the audit. No telemetry, tracking or developer collection path was found. | Verified |
| Local storage paths | Application Support data is stored under `~/Library/Application Support/pgp-client-go`; public App Group projection is stored at `~/Library/Group Containers/group.com.thalesmms.pgpclientgo.shared/keys.pgp`; settings and metadata remain local | Matches the audit. Named paths and storage types are correct for shipped behavior. | Verified |
| Clipboard access | Clipboard access happens only for explicit user actions such as copy, Services, clipboard encryption and clipboard decryption | Matches the audit. Clipboard access is event-driven and user-initiated. | Verified |
| Keyserver network access | Keyserver access is user-initiated and limited to search, fetch, refresh and public-key upload; secret keys and passphrases are not uploaded | Matches the audit. `internal/pgp/keyserver.go` only sends keyserver query material or public keys. | Verified |
| Notification behavior | Notifications are local-only and not backed by remote notifications or a developer notification service | Matches the audit. Current release-facing notification behavior is local backup reminders and local app feedback. | Verified |

## Detailed Findings

### No Analytics Or Tracking

Policy text states there is no analytics, advertising, tracking, telemetry
upload or developer-operated backend. The source audit found no SDK or service
that contradicts that policy claim.

Status: `Verified`

### Local Storage Paths

Policy text covers:

- `~/Library/Application Support/pgp-client-go`;
- public and secret OpenPGP keys;
- local trust and verification metadata;
- settings;
- public-only App Group `keys.pgp`;
- system credential vault passphrase storage when the user opts in.

Audit result:

- these storage locations and data classes are present in the current source;
- the App Group projection is public-only in the audited implementation;
- `PGP_CLIENT_GO_APP_GROUP_CONTAINER` is a validation override, not a
  developer collection path.

Status: `Verified`

### Clipboard Access

Policy text says clipboard access occurs only when the user explicitly uses
clipboard-related features.

Audit result:

- clipboard reads and writes fit user-triggered copy, encryption, decryption,
  signing, verification and Services flows;
- no background clipboard upload path was found.

Status: `Verified`

### Keyserver Network Access

Policy text says:

- requests are user-initiated;
- searches may send search text;
- fetch and refresh send key identifiers;
- uploads send public keys only;
- secret keys and passphrases are not uploaded.

Audit result:

- matches `internal/pgp/keyserver.go`;
- matches configured HTTPS defaults and explicit HTTP opt-in behavior;
- matches the lack of any secret-key upload path.

Status: `Verified`

### Notification Behavior

Policy text says notifications are local and not backed by a developer service.

Audit result:

- current release-facing notification behavior is local backup reminders and
  local app feedback;
- no remote notification service was found.

Status: `Verified`

## Discrepancies

No current discrepancy was identified between `website/privacy.html` and
`DATA_FLOW_AUDIT.md`.

## Conclusion

The current privacy policy accurately reflects:

- the absence of analytics and tracking;
- the local storage model;
- clipboard behavior;
- public keyserver communication;
- local notification behavior.

Overall accuracy: `Verified`
