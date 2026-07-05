#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
APP_GROUP_ID=${APP_GROUP_ID:-group.com.thalesmms.pgpclientgo.shared}
SHARED_CONTAINER=${PGP_CLIENT_GO_APP_GROUP_CONTAINER:-${HOME:-}/Library/Group Containers/$APP_GROUP_ID}
DRY_RUN=0
ENTITLEMENTS_DIR=
SHARE_SMOKE_RECIPIENT=
SHARE_SMOKE_INPUT=
SHARE_SMOKE_OUTPUT=

usage() {
  cat <<'EOF'
Usage: scripts/macos/validate-signed-runtime.sh [options]

Options:
  --app PATH                         Signed app bundle to validate (default: PGP Client.app)
  --shared-container PATH            App Group container path containing keys.pgp
  --share-smoke-recipient FINGERPRINT
                                     Recipient fingerprint for optional Share helper smoke
  --share-smoke-input PATH           Input file for optional Share helper smoke
  --share-smoke-output PATH          Output file for optional Share helper smoke
                                     (default: INPUT.gpg)
  --dry-run                          Print validation commands without running them
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --app)
      APP_BUNDLE=$2
      shift 2
      ;;
    --shared-container)
      SHARED_CONTAINER=$2
      shift 2
      ;;
    --share-smoke-recipient)
      SHARE_SMOKE_RECIPIENT=$2
      shift 2
      ;;
    --share-smoke-input)
      SHARE_SMOKE_INPUT=$2
      shift 2
      ;;
    --share-smoke-output)
      SHARE_SMOKE_OUTPUT=$2
      shift 2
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

if [ ! -d "$APP_BUNDLE" ]; then
  echo "app bundle not found: $APP_BUNDLE" >&2
  exit 1
fi

if [ "$(uname -s)" != "Darwin" ] && [ "$DRY_RUN" != "1" ]; then
  echo "signed macOS runtime validation must run on macOS" >&2
  exit 1
fi

if [ -n "$SHARE_SMOKE_RECIPIENT$SHARE_SMOKE_INPUT$SHARE_SMOKE_OUTPUT" ]; then
  if [ -z "$SHARE_SMOKE_RECIPIENT" ] || [ -z "$SHARE_SMOKE_INPUT" ]; then
    echo "--share-smoke-recipient and --share-smoke-input are required together" >&2
    exit 2
  fi
  if [ -z "$SHARE_SMOKE_OUTPUT" ]; then
    SHARE_SMOKE_OUTPUT="$SHARE_SMOKE_INPUT.gpg"
  fi
fi

cleanup() {
  if [ -n "$ENTITLEMENTS_DIR" ]; then
    rm -rf "$ENTITLEMENTS_DIR"
  fi
}
trap cleanup EXIT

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

entitlements_label() {
  basename "$1" | tr -c 'A-Za-z0-9_.-' '_'
}

entitlements_path_for() {
  bundle=$1
  label=$(entitlements_label "$bundle")
  if [ "$DRY_RUN" = "1" ]; then
    printf "/tmp/pgp-client-runtime-entitlements/%s.plist" "$label"
    return
  fi
  if [ -z "$ENTITLEMENTS_DIR" ]; then
    ENTITLEMENTS_DIR=$(mktemp -d)
  fi
  printf "%s/%s.plist" "$ENTITLEMENTS_DIR" "$label"
}

extract_entitlements() {
  bundle=$1
  path=$2
  if [ "$DRY_RUN" = "1" ]; then
    print_command codesign -d --entitlements :- "$bundle"
    return
  fi
  codesign -d --entitlements :- "$bundle" > "$path" 2>/dev/null
}

assert_entitlement_value() {
  plist=$1
  key=$2
  expected=$3
  if [ "$DRY_RUN" = "1" ]; then
    print_command /usr/libexec/PlistBuddy -c "Print :$key" "$plist"
    return
  fi
  actual=$(/usr/libexec/PlistBuddy -c "Print :$key" "$plist" 2>/dev/null || true)
  if [ "$actual" != "$expected" ]; then
    echo "entitlement $key in $plist = $actual, want $expected" >&2
    exit 1
  fi
}

assert_entitlement_missing() {
  plist=$1
  key=$2
  if [ "$DRY_RUN" = "1" ]; then
    print_command sh -c "! /usr/libexec/PlistBuddy -c 'Print :$key' '$plist'"
    return
  fi
  if /usr/libexec/PlistBuddy -c "Print :$key" "$plist" >/dev/null 2>&1; then
    echo "entitlement $key should not be present in $plist" >&2
    exit 1
  fi
}

assert_command_output_contains() {
  expected=$1
  shift
  if [ "$DRY_RUN" = "1" ]; then
    print_command "$@"
    print_command grep -F "$expected"
    return
  fi
  output=$("$@" 2>&1)
  printf "%s\n" "$output"
  if ! printf "%s\n" "$output" | grep -Fq "$expected"; then
    echo "output from $* did not contain $expected" >&2
    exit 1
  fi
}

assert_bundle() {
  bundle=$1
  if [ ! -d "$bundle" ]; then
    echo "bundle not found: $bundle" >&2
    exit 1
  fi
}

run codesign --verify --deep --strict --verbose=2 "$APP_BUNDLE"
app_entitlements=$(entitlements_path_for "$APP_BUNDLE")
extract_entitlements "$APP_BUNDLE" "$app_entitlements"
assert_entitlement_value "$app_entitlements" "com.apple.security.app-sandbox" "true"
assert_entitlement_value "$app_entitlements" "com.apple.security.application-groups:0" "$APP_GROUP_ID"
assert_entitlement_value "$app_entitlements" "com.apple.security.files.user-selected.read-write" "true"
assert_entitlement_value "$app_entitlements" "com.apple.security.network.client" "true"

SHARE_HELPER="$APP_BUNDLE/Contents/Helpers/pgp-client-cli"
run test -x "$SHARE_HELPER"
run codesign --verify --strict --verbose=2 "$SHARE_HELPER"

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  bundle="$APP_BUNDLE/Contents/PlugIns/$target.appex"
  assert_bundle "$bundle"
  run codesign --verify --strict --verbose=2 "$bundle"
  entitlements=$(entitlements_path_for "$bundle")
  extract_entitlements "$bundle" "$entitlements"
  assert_entitlement_value "$entitlements" "com.apple.security.app-sandbox" "true"
  case "$target" in
    FinderSyncExtension|QuickLookExtension|ShareExtension)
      assert_entitlement_value "$entitlements" "com.apple.security.application-groups:0" "$APP_GROUP_ID"
      ;;
    ThumbnailExtension)
      assert_entitlement_missing "$entitlements" "com.apple.security.application-groups"
      ;;
  esac
  if [ "$target" = "ShareExtension" ]; then
    assert_entitlement_value "$entitlements" "com.apple.security.files.user-selected.read-write" "true"
  fi
done

run spctl -a -t exec -vv "$APP_BUNDLE"

assert_command_output_contains com.thalesmms.pgpclientgo.findersync pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.findersync
assert_command_output_contains com.thalesmms.pgpclientgo.quicklook qlmanage -m plugins
assert_command_output_contains com.thalesmms.pgpclientgo.thumbnail qlmanage -m plugins
assert_command_output_contains com.thalesmms.pgpclientgo.share pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.share

run test -s "$SHARED_CONTAINER/keys.pgp"
if [ -n "$SHARE_SMOKE_RECIPIENT" ]; then
  run test -f "$SHARE_SMOKE_INPUT"
  run test ! -e "$SHARE_SMOKE_OUTPUT"
  run "$SHARE_HELPER" share-encrypt --keys "$SHARED_CONTAINER/keys.pgp" --recipient "$SHARE_SMOKE_RECIPIENT" "$SHARE_SMOKE_INPUT" "$SHARE_SMOKE_OUTPUT"
fi
