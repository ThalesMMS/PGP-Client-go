#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

APP_BUNDLE=${APP_BUNDLE:-PGP Client.app}
APP_GROUP_ID=${APP_GROUP_ID:-group.com.thalesmms.pgpclientgo.shared}
SHARED_CONTAINER=${PGP_CLIENT_GO_APP_GROUP_CONTAINER:-${HOME:-}/Library/Group Containers/$APP_GROUP_ID}
OUTPUT_DIR=${PGP_CLIENT_GO_RELEASE_EVIDENCE_DIR:-build/release-evidence}
DMG_PATH=${MACOS_DMG_PATH:-}
NOTARY_PROFILE=${MACOS_NOTARY_PROFILE:-}
SHARE_SMOKE_RECIPIENT=
SHARE_SMOKE_INPUT=
SHARE_SMOKE_OUTPUT=
DRY_RUN=0

usage() {
  cat <<'EOF'
Usage: scripts/macos/capture-release-evidence.sh [options]

Options:
  --app PATH                         Signed app bundle to inspect (default: PGP Client.app)
  --output-dir PATH                  Directory where evidence logs are written
                                     (default: build/release-evidence)
  --shared-container PATH            App Group container path containing keys.pgp
  --dmg PATH                         Optional signed/notarized DMG to assess
  --notary-profile NAME              Optional notarytool keychain profile for history capture
  --share-smoke-recipient FINGERPRINT
                                     Recipient fingerprint for optional Share helper smoke
  --share-smoke-input PATH           Input file for optional Share helper smoke
  --share-smoke-output PATH          Output file for optional Share helper smoke
                                     (default: INPUT.gpg)
  --dry-run                          Print evidence commands without running them
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --app)
      APP_BUNDLE=$2
      shift 2
      ;;
    --output-dir)
      OUTPUT_DIR=$2
      shift 2
      ;;
    --shared-container)
      SHARED_CONTAINER=$2
      shift 2
      ;;
    --dmg)
      DMG_PATH=$2
      shift 2
      ;;
    --notary-profile)
      NOTARY_PROFILE=$2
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
  echo "release evidence capture must run on macOS" >&2
  exit 1
fi

if [ -n "$SHARE_SMOKE_RECIPIENT$SHARE_SMOKE_INPUT$SHARE_SMOKE_OUTPUT" ]; then
  if [ -z "$SHARE_SMOKE_RECIPIENT" ] || [ -z "$SHARE_SMOKE_INPUT" ]; then
    echo "--share-smoke-recipient and --share-smoke-input are required together" >&2
    exit 2
  fi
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
}

run() {
  if [ "$DRY_RUN" = "1" ]; then
    print_command "$@"
    printf "\n"
  else
    "$@"
  fi
}

run_log() {
  log_path=$1
  shift
  if [ "$DRY_RUN" = "1" ]; then
    print_command "$@"
    printf " > "
    quote_arg "$log_path"
    printf " 2>&1\n"
  else
    "$@" > "$log_path" 2>&1
  fi
}

write_manifest() {
  manifest=$OUTPUT_DIR/manifest.txt
  if [ "$DRY_RUN" = "1" ]; then
    printf "write release evidence manifest > "
    quote_arg "$manifest"
    printf "\n"
    return
  fi
  {
    echo "PGP Client Go release evidence"
    echo "captured_at_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "app=$APP_BUNDLE"
    echo "shared_container=$SHARED_CONTAINER"
    echo "dmg=$DMG_PATH"
    echo "notary_profile=$NOTARY_PROFILE"
    echo "share_smoke_recipient=$SHARE_SMOKE_RECIPIENT"
  } > "$manifest"
}

run mkdir -p "$OUTPUT_DIR"
write_manifest

run_log "$OUTPUT_DIR/git-head.txt" git rev-parse HEAD
run_log "$OUTPUT_DIR/git-status.txt" git status --short
run_log "$OUTPUT_DIR/system.txt" sh -c "uname -a; sw_vers"
run_log "$OUTPUT_DIR/signing-identities.txt" security find-identity -v -p codesigning
run_log "$OUTPUT_DIR/codesign-app.txt" codesign -dv --verbose=4 "$APP_BUNDLE"
run_log "$OUTPUT_DIR/stapler-app.txt" xcrun stapler validate "$APP_BUNDLE"
run_log "$OUTPUT_DIR/gatekeeper-app.txt" spctl -a -t exec -vv "$APP_BUNDLE"
run_log "$OUTPUT_DIR/pluginkit-findersync.txt" pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.findersync
run_log "$OUTPUT_DIR/pluginkit-share.txt" pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.share
run_log "$OUTPUT_DIR/qlmanage-plugins.txt" qlmanage -m plugins

if [ -n "$SHARE_SMOKE_RECIPIENT" ]; then
  if [ -n "$SHARE_SMOKE_OUTPUT" ]; then
    run_log "$OUTPUT_DIR/validate-signed-runtime.log" scripts/macos/validate-signed-runtime.sh \
      --app "$APP_BUNDLE" \
      --shared-container "$SHARED_CONTAINER" \
      --share-smoke-recipient "$SHARE_SMOKE_RECIPIENT" \
      --share-smoke-input "$SHARE_SMOKE_INPUT" \
      --share-smoke-output "$SHARE_SMOKE_OUTPUT"
  else
    run_log "$OUTPUT_DIR/validate-signed-runtime.log" scripts/macos/validate-signed-runtime.sh \
      --app "$APP_BUNDLE" \
      --shared-container "$SHARED_CONTAINER" \
      --share-smoke-recipient "$SHARE_SMOKE_RECIPIENT" \
      --share-smoke-input "$SHARE_SMOKE_INPUT"
  fi
else
  run_log "$OUTPUT_DIR/validate-signed-runtime.log" scripts/macos/validate-signed-runtime.sh \
    --app "$APP_BUNDLE" \
    --shared-container "$SHARED_CONTAINER"
fi

if [ -n "$NOTARY_PROFILE" ]; then
  run_log "$OUTPUT_DIR/notary-history.txt" xcrun notarytool history --keychain-profile "$NOTARY_PROFILE"
fi

if [ -n "$DMG_PATH" ]; then
  run_log "$OUTPUT_DIR/stapler-dmg.txt" xcrun stapler validate "$DMG_PATH"
  run_log "$OUTPUT_DIR/gatekeeper-dmg.txt" spctl -a -t open --context context:primary-signature -vv "$DMG_PATH"
fi
