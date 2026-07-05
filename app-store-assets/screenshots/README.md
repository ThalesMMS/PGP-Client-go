# App Store Screenshots

Store release-candidate Mac App Store screenshots in this directory.

## Structure

- `light/` contains Light appearance captures.
- `dark/` contains Dark appearance captures.

## Naming Convention

Use `{number}-{feature-area}-{appearance}.png`.

- `number` is the recommended App Store ordering.
- `feature-area` is the subject from `docs/APP_STORE_ASSETS.md`.
- `appearance` is `light` or `dark`.

Examples:

- `light/01-key-list-light.png`
- `dark/01-key-list-dark.png`

Actual screenshot files should be added during signed release-candidate
validation. Final captures should be Retina resolution at 2880x1800 or
equivalent.

## Manifest And Provenance

`manifest.json` maps every screenshot to its feature claim and the signed
release candidate it was captured from. The ordered subjects come from
`docs/APP_STORE_ASSETS.md`.

## Capture Workflow

1. Freeze the release-visible feature surface and build/sign the release
   candidate.
2. Capture each manifest subject once in Light and once in Dark from that exact
   build, at 2880x1800 or equivalent Retina resolution, using only synthetic
   identities, fingerprints, filenames and messages.
3. Record provenance from the capture machine and signed build:

   ```bash
   scripts/record-screenshot-provenance.sh \
     app-store-assets/screenshots/manifest.json \
     "/path/to/PGP Client.app" \
     <archive-identifier> "2x (Retina)" "<your name>"
   ```

4. Validate the captured set:

   ```bash
   scripts/check-screenshots.sh app-store-assets/screenshots
   scripts/check-screenshots.sh app-store-assets/screenshots --require-complete
   ```

   The check enforces required filenames, PNG type, dimensions, sequence
   integrity, absence of placeholder or stray files, and in
   `--require-complete` mode a complete set with fully populated provenance.

5. Have a reviewer manually approve the set before uploading to App Store
   Connect.
