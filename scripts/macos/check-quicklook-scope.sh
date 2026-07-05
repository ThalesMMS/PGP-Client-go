#!/usr/bin/env bash
set -uo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

QUICKLOOK_DIR=macos/extensions/QuickLookExtension
DOCS=()

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-quicklook-scope.sh [--quicklook-dir DIR] [--doc PATH ...]

Fails if the Quick Look extension or release-visible docs drift from the
metadata-only scope. Quick Look previews may show OpenPGP metadata and guidance
to open the file in PGP Client, but must not offer in-preview decryption,
passphrase prompts, shared keyring loading or plaintext preview claims.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --quicklook-dir)
      if [[ $# -lt 2 ]]; then
        echo "--quicklook-dir requires a directory" >&2
        exit 2
      fi
      QUICKLOOK_DIR="$2"
      shift 2
      ;;
    --doc)
      if [[ $# -lt 2 ]]; then
        echo "--doc requires a path" >&2
        exit 2
      fi
      DOCS+=("$2")
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "unknown argument: $1" >&2
      usage
      exit 2
      ;;
  esac
done

if [[ ! -d "$QUICKLOOK_DIR" ]]; then
  echo "Quick Look directory not found: $QUICKLOOK_DIR" >&2
  exit 2
fi

if [[ ${#DOCS[@]} -eq 0 ]]; then
  DOCS=(
    README.md
    docs/APP_STORE_LISTING.md
    docs/FEATURE_MATRIX.md
    docs/MACOS_INTEGRATION.md
    docs/MANUAL_TESTING_GUIDE.md
    docs/RELEASE_TEST_MATRIX.md
    docs/VALIDATION.md
  )
  while IFS= read -r html; do
    [[ -n "$html" ]] && DOCS+=("$html")
  done < <(ls website/*.html 2>/dev/null || true)
fi

fail=0
note() { printf '  - %s\n' "$1"; }

swift_files=()
while IFS= read -r file; do
  swift_files+=("$file")
done < <(find "$QUICKLOOK_DIR" -maxdepth 1 -name '*.swift' -type f | sort)

if [[ ${#swift_files[@]} -eq 0 ]]; then
  echo "Quick Look scope check FAILED: no Swift files found in $QUICKLOOK_DIR"
  fail=1
fi

code_forbidden='PreviewDecrypter|SharedKeyringLoader|handleDecryption|showPassphrasePrompt|decryptedData|decryptionTask|tryDecrypt|decryptPreview|Decrypt Preview|PassphrasePrompt|passphrasePrompt|PGPDecrypter|SecretKeyring|privateKeyring|loadSecretKeys|share-encrypt'

if [[ ${#swift_files[@]} -gt 0 ]]; then
  code_hits="$(grep -rnE "$code_forbidden" "${swift_files[@]}" 2>/dev/null || true)"
  if [[ -n "$code_hits" ]]; then
    echo "Quick Look scope check FAILED: decryption path found in $QUICKLOOK_DIR"
    while IFS= read -r line; do note "$line"; done <<< "$code_hits"
    echo "  Quick Look is metadata-only. Remove the in-preview decryption path,"
    echo "  or update the scope decision and this check together."
    fail=1
  fi

  guidance_key=quicklook_open_in_app_to_decrypt
  if ! grep -rqF "$guidance_key" "${swift_files[@]}" 2>/dev/null; then
    echo "Quick Look scope check FAILED: source no longer references $guidance_key."
    fail=1
  fi
fi

for strings_file in "$QUICKLOOK_DIR"/Resources/*.lproj/Localizable.strings; do
  [[ -f "$strings_file" ]] || continue
  if ! grep -qF "\"quicklook_open_in_app_to_decrypt\"" "$strings_file"; then
    echo "Quick Look scope check FAILED: quicklook_open_in_app_to_decrypt missing from $strings_file."
    fail=1
  fi
done

positive_claims='(supports?|enables?|allows?|offers?|including|and|with) +in-preview decryption|in-preview decryption when|for in-preview decryption|read[a-z ]*keys\.pgp[a-z ]*for in-preview|decrypts? and preview|decrypt and preview|quick ?look decrypts|quick ?look can (still )?decrypt|quick ?look (may|will|could)[a-z ]*decrypt|(click|use|attempt|press|tap) +"?decrypt preview|"decrypt preview"( button)? (appears|is shown|is available|is visible)|decrypt preview with|"decrypt preview" and enter'

for doc in "${DOCS[@]}"; do
  [[ -f "$doc" ]] || continue
  suspects="$(grep -inE "$positive_claims" "$doc" 2>/dev/null || true)"
  if [[ -n "$suspects" ]]; then
    echo "Quick Look scope check FAILED: in-preview decryption claim in $doc"
    while IFS= read -r line; do note "$line"; done <<< "$suspects"
    echo "  Reword as a metadata-only / open-in-app statement, or update the"
    echo "  scope decision and this check together."
    fail=1
  fi
done

if [[ "$fail" -ne 0 ]]; then
  exit 1
fi

echo "Quick Look scope check passed: extension is metadata-only and docs agree."
