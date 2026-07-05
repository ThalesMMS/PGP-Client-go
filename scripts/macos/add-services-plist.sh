#!/usr/bin/env sh
set -eu

PLIST=${1:?usage: add-services-plist.sh /path/to/Info.plist}
PLISTBUDDY=/usr/libexec/PlistBuddy

if [ ! -x "$PLISTBUDDY" ]; then
  echo "PlistBuddy not found; skipping macOS Services metadata" >&2
  exit 0
fi

"$PLISTBUDDY" -c "Delete :NSServices" "$PLIST" >/dev/null 2>&1 || true
"$PLISTBUDDY" -c "Add :NSServices array" "$PLIST"

add_service() {
  index=$1
  message=$2
  label=$3

  "$PLISTBUDDY" -c "Add :NSServices:$index dict" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSMessage string $message" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSMenuItem dict" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSMenuItem:default string $label" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSSendTypes array" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSSendTypes:0 string NSStringPboardType" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSReturnTypes array" "$PLIST"
  "$PLISTBUDDY" -c "Add :NSServices:$index:NSReturnTypes:0 string NSStringPboardType" "$PLIST"
}

add_service 0 encryptService "Encrypt with PGP Client"
add_service 1 decryptService "Decrypt with PGP Client"
add_service 2 signService "Sign with PGP Client"
