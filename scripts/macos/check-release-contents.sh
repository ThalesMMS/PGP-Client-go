#!/usr/bin/env sh
set -eu

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
REQUIRE_MACH_O=0

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-release-contents.sh [--app PATH] [--require-mach-o]

Validates that a packaged PGP Client.app contains the release-critical macOS
artifacts: main privacy manifest, Share encryption helper, all native extension
bundles, extension privacy manifests and localized resources.
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --app)
      if [ "$#" -lt 2 ]; then
        echo "--app requires a path" >&2
        exit 2
      fi
      APP_BUNDLE=$2
      shift 2
      ;;
    --require-mach-o)
      REQUIRE_MACH_O=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      exit 2
      ;;
  esac
done

failures=0

fail() {
  echo "$1" >&2
  failures=$((failures + 1))
}

check_dir() {
  path=$1
  label=$2
  if [ ! -d "$path" ]; then
    fail "missing $label: $path"
  fi
}

check_file() {
  path=$1
  label=$2
  if [ ! -f "$path" ]; then
    fail "missing $label: $path"
  fi
}

check_exec() {
  path=$1
  label=$2
  if [ ! -x "$path" ]; then
    fail "missing executable $label: $path"
    return
  fi
  if [ "$REQUIRE_MACH_O" -eq 1 ]; then
    if ! command -v file >/dev/null 2>&1; then
      fail "cannot verify Mach-O executable for $label because file(1) is unavailable"
      return
    fi
    if ! file "$path" | grep -Fq "Mach-O"; then
      fail "$label is not a Mach-O executable: $path"
    fi
  fi
}

check_localizations() {
  bundle=$1
  target=$2
  for language in en pt de es fr zh-Hans; do
    check_file "$bundle/Contents/Resources/$language.lproj/Localizable.strings" "$target localized resources for $language"
  done
}

check_extension() {
  target=$1
  bundle="$APP_BUNDLE/Contents/PlugIns/$target.appex"
  check_dir "$bundle" "$target extension bundle"
  check_file "$bundle/Contents/Info.plist" "$target Info.plist"
  check_exec "$bundle/Contents/MacOS/$target" "$target executable"
  check_file "$bundle/Contents/Resources/PrivacyInfo.xcprivacy" "$target privacy manifest"
  check_localizations "$bundle" "$target"
}

check_dir "$APP_BUNDLE" "app bundle"
check_file "$APP_BUNDLE/Contents/Info.plist" "main app Info.plist"
check_file "$APP_BUNDLE/Contents/Resources/PrivacyInfo.xcprivacy" "main app privacy manifest"
check_exec "$APP_BUNDLE/Contents/Helpers/pgp-client-cli" "Share encryption helper"

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  check_extension "$target"
done

if [ "$failures" -ne 0 ]; then
  echo "Release contents validation failed with $failures issue(s)." >&2
  exit 1
fi

echo "Release contents validation passed: $APP_BUNDLE"
