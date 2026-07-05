#!/usr/bin/env sh
set -eu

if [ "$(uname -s)" != "Darwin" ]; then
  echo "macOS package validation must run on macOS" >&2
  exit 1
fi

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

TMP_BIN=${TMPDIR:-/tmp}/pgp-client-macos-validate
EXT_BUILD_DIR=$(mktemp -d)
APP_TOML=cmd/pgp-client/FyneApp.toml
APP_TOML_BACKUP=$(mktemp)
cp "$APP_TOML" "$APP_TOML_BACKUP"

cleanup() {
  rm -f "$TMP_BIN"
  rm -rf "$EXT_BUILD_DIR"
  cp "$APP_TOML_BACKUP" "$APP_TOML"
  rm -f "$APP_TOML_BACKUP"
}
trap cleanup EXIT

go test -count=1 -tags ci ./internal/ui -run 'TestNewDesktopDeliversPendingFinderSyncErrors|TestOpenInitialPathsPreservesPlaintextBatch|TestOpenInitialPathsPreservesEncryptedBatch|TestOpenPathAppliesShareExtensionRecipientHandoff|TestOpenPathAppliesShareExtensionMultiFileHandoff'
go test -count=1 -tags ci ./internal/pgp -run TestSharedPublicKeyProjection
go build -trimpath -o "$TMP_BIN" ./cmd/pgp-client
go run ./tools/check-macos-extension-scaffold "$ROOT"

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  swiftc -typecheck macos/extensions/Shared/*.swift "macos/extensions/$target"/*.swift
done

scripts/macos/build-extensions.sh "$EXT_BUILD_DIR"
assert_extension_bundle() {
  bundle=$1
  target=$2

  if [ ! -f "$bundle/Contents/MacOS/$target" ]; then
    echo "missing unsigned extension executable for $target" >&2
    exit 1
  fi
  if ! file "$bundle/Contents/MacOS/$target" | grep -Fq "Mach-O 64-bit executable"; then
    echo "extension binary for $target is not a Mach-O executable" >&2
    file "$bundle/Contents/MacOS/$target" >&2
    exit 1
  fi
  for language in en pt de es fr zh-Hans; do
    if [ ! -f "$bundle/Contents/Resources/$language.lproj/Localizable.strings" ]; then
      echo "missing localized resources for $target locale $language" >&2
      exit 1
    fi
  done
}

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  assert_extension_bundle "$EXT_BUILD_DIR/$target.appex" "$target"
done

scripts/package.sh

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
PLIST="$APP_BUNDLE/Contents/Info.plist"
PLISTBUDDY=/usr/libexec/PlistBuddy
PLUTIL=/usr/bin/plutil

if [ ! -f "$PLIST" ]; then
  echo "missing packaged Info.plist at $PLIST" >&2
  exit 1
fi
if [ ! -x "$PLISTBUDDY" ]; then
  echo "missing PlistBuddy at $PLISTBUDDY" >&2
  exit 1
fi
if [ ! -x "$PLUTIL" ]; then
  echo "missing plutil at $PLUTIL" >&2
  exit 1
fi
if [ ! -f "$APP_BUNDLE/Contents/Resources/PrivacyInfo.xcprivacy" ]; then
  echo "packaged app is missing main privacy manifest" >&2
  exit 1
fi
"$PLUTIL" -lint "$APP_BUNDLE/Contents/Resources/PrivacyInfo.xcprivacy" >/dev/null
if [ ! -x "$APP_BUNDLE/Contents/Helpers/pgp-client-cli" ]; then
  echo "packaged app is missing executable share encryption helper" >&2
  exit 1
fi

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  if [ ! -d "$APP_BUNDLE/Contents/PlugIns/$target.appex" ]; then
    echo "packaged app is missing embedded extension $target" >&2
    exit 1
  fi
  assert_extension_bundle "$APP_BUNDLE/Contents/PlugIns/$target.appex" "$target"
done

assert_service() {
  index=$1
  message=$2
  label=$3

  actual_message=$("$PLISTBUDDY" -c "Print :NSServices:$index:NSMessage" "$PLIST")
  actual_label=$("$PLISTBUDDY" -c "Print :NSServices:$index:NSMenuItem:default" "$PLIST")
  send_type=$("$PLISTBUDDY" -c "Print :NSServices:$index:NSSendTypes:0" "$PLIST")
  return_type=$("$PLISTBUDDY" -c "Print :NSServices:$index:NSReturnTypes:0" "$PLIST")

  if [ "$actual_message" != "$message" ]; then
    echo "service $index message = $actual_message, want $message" >&2
    exit 1
  fi
  if [ "$actual_label" != "$label" ]; then
    echo "service $index label = $actual_label, want $label" >&2
    exit 1
  fi
  if [ "$send_type" != "NSStringPboardType" ] || [ "$return_type" != "NSStringPboardType" ]; then
    echo "service $index has unexpected pasteboard types: send=$send_type return=$return_type" >&2
    exit 1
  fi
}

assert_service 0 encryptService "Encrypt with PGP Client"
assert_service 1 decryptService "Decrypt with PGP Client"
assert_service 2 signService "Sign with PGP Client"
