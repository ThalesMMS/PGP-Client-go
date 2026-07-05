#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
SIGN_IDENTITY=${MACOS_SIGN_IDENTITY:-}
NOTARY_PROFILE=${MACOS_NOTARY_PROFILE:-}
NOTARY_ZIP=${MACOS_NOTARY_ZIP:-build/notary/PGP Client.zip}
DRY_RUN=0
SKIP_NOTARIZATION=0

usage() {
  cat <<'EOF'
Usage: scripts/macos/sign-release.sh [options]

Options:
  --app PATH              App bundle to sign (default: PGP Client.app)
  --identity NAME         Developer ID signing identity, or MACOS_SIGN_IDENTITY
  --notary-profile NAME   notarytool keychain profile, or MACOS_NOTARY_PROFILE
  --notary-zip PATH       ZIP path used for notarization dry-run/submission
  --skip-notarization     Sign and verify only
  --dry-run               Print commands without running codesign/notarytool
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --app)
      APP_BUNDLE=$2
      shift 2
      ;;
    --identity)
      SIGN_IDENTITY=$2
      shift 2
      ;;
    --notary-profile)
      NOTARY_PROFILE=$2
      shift 2
      ;;
    --notary-zip)
      NOTARY_ZIP=$2
      shift 2
      ;;
    --skip-notarization)
      SKIP_NOTARIZATION=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [ -z "$SIGN_IDENTITY" ]; then
  echo "MACOS_SIGN_IDENTITY or --identity is required" >&2
  exit 2
fi

if [ ! -d "$APP_BUNDLE" ]; then
  echo "app bundle not found: $APP_BUNDLE" >&2
  exit 1
fi

if [ "$(uname -s)" != "Darwin" ] && [ "$DRY_RUN" != "1" ]; then
  echo "macOS release signing must run on macOS" >&2
  exit 1
fi

quote_arg() {
  case "$1" in
    *[!A-Za-z0-9_./:=@%+-]*|'')
      printf "'%s'" "$(printf "%s" "$1" | sed "s/'/'\\\\''/g")"
      ;;
    *)
      printf "%s" "$1"
      ;;
  esac
}

print_command() {
  first=1
  for arg in "$@"; do
    if [ "$first" -eq 0 ]; then
      printf " "
    fi
    quote_arg "$arg"
    first=0
  done
  printf "\n"
}

run() {
  if [ "$DRY_RUN" = "1" ]; then
    print_command "$@"
  else
    "$@"
  fi
}

sign_bundle() {
  bundle=$1
  entitlements=$2

  if [ ! -d "$bundle" ]; then
    echo "bundle not found: $bundle" >&2
    exit 1
  fi
  if [ ! -f "$entitlements" ]; then
    echo "entitlements file not found: $entitlements" >&2
    exit 1
  fi
  run codesign --force --timestamp --options runtime --entitlements "$entitlements" --sign "$SIGN_IDENTITY" "$bundle"
}

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  sign_bundle "$APP_BUNDLE/Contents/PlugIns/$target.appex" "macos/extensions/$target/$target.entitlements"
done

sign_bundle "$APP_BUNDLE" "macos/entitlements/PGPClient.entitlements"
run codesign --verify --deep --strict --verbose=2 "$APP_BUNDLE"

if [ "$SKIP_NOTARIZATION" = "1" ]; then
  exit 0
fi

if [ -z "$NOTARY_PROFILE" ]; then
  echo "MACOS_NOTARY_PROFILE, --notary-profile or --skip-notarization is required" >&2
  exit 2
fi

if [ "$DRY_RUN" != "1" ]; then
  mkdir -p "$(dirname "$NOTARY_ZIP")"
fi

run ditto -c -k --keepParent "$APP_BUNDLE" "$NOTARY_ZIP"
run xcrun notarytool submit "$NOTARY_ZIP" --keychain-profile "$NOTARY_PROFILE" --wait
run xcrun stapler staple "$APP_BUNDLE"
run spctl -a -t exec -vv "$APP_BUNDLE"
