#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

TARGET=${1:-}
if [ -n "$TARGET" ]; then
  go run fyne.io/tools/cmd/fyne@v1.7.2 package --target "$TARGET" --src ./cmd/pgp-client
else
  go run fyne.io/tools/cmd/fyne@v1.7.2 package --src ./cmd/pgp-client
fi

if [ -f "PGP Client.app/Contents/Info.plist" ]; then
  scripts/macos/add-services-plist.sh "PGP Client.app/Contents/Info.plist"
  mkdir -p "PGP Client.app/Contents/Resources"
  cp macos/PrivacyInfo.xcprivacy "PGP Client.app/Contents/Resources/PrivacyInfo.xcprivacy"
  mkdir -p "PGP Client.app/Contents/Helpers"
  go build -trimpath -o "PGP Client.app/Contents/Helpers/pgp-client-cli" ./cmd/pgp-client-cli
  if [ "$(uname -s)" = "Darwin" ]; then
    EXT_DIR=$(mktemp -d)
    trap 'rm -rf "$EXT_DIR"' EXIT
    scripts/macos/build-extensions.sh "$EXT_DIR"
    mkdir -p "PGP Client.app/Contents/PlugIns"
    rm -rf "PGP Client.app/Contents/PlugIns"/*.appex
    cp -R "$EXT_DIR"/*.appex "PGP Client.app/Contents/PlugIns/"
  fi
fi
