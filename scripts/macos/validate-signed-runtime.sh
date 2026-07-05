#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
APP_GROUP_ID=${APP_GROUP_ID:-group.com.thalesmms.pgpclientgo.shared}
SHARED_CONTAINER=${PGP_CLIENT_GO_APP_GROUP_CONTAINER:-${HOME:-}/Library/Group Containers/$APP_GROUP_ID}
DRY_RUN=0

usage() {
  cat <<'EOF'
Usage: scripts/macos/validate-signed-runtime.sh [options]

Options:
  --app PATH                 Signed app bundle to validate (default: PGP Client.app)
  --shared-container PATH    App Group container path containing keys.pgp
  --dry-run                  Print validation commands without running them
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

assert_bundle() {
  bundle=$1
  if [ ! -d "$bundle" ]; then
    echo "bundle not found: $bundle" >&2
    exit 1
  fi
}

run codesign --verify --deep --strict --verbose=2 "$APP_BUNDLE"
run codesign -d --entitlements :- "$APP_BUNDLE"

for target in FinderSyncExtension QuickLookExtension ThumbnailExtension ShareExtension; do
  bundle="$APP_BUNDLE/Contents/PlugIns/$target.appex"
  assert_bundle "$bundle"
  run codesign --verify --strict --verbose=2 "$bundle"
  run codesign -d --entitlements :- "$bundle"
done

run spctl -a -t exec -vv "$APP_BUNDLE"

run pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.findersync
run qlmanage -m plugins
run pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.share

run test -s "$SHARED_CONTAINER/keys.pgp"
