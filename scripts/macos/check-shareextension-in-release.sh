#!/usr/bin/env bash
# Fast release guardrail for the Share Extension source/package contract.
#
# This mirrors the native MacPGP guard that prevents a release build from
# silently dropping ShareExtension.appex. For PGP Client Go the source of truth is
# the entitlement manifest plus the packaging/build scripts; an optional --app
# check validates an already packaged app bundle.

set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

CONFIGURATION=${CONFIGURATION:-Release}
MANIFEST=scripts/macos/entitlements-manifest.json
PACKAGE_SCRIPT=scripts/package.sh
BUILD_SCRIPT=scripts/macos/build-extensions.sh
APP_BUNDLE=${APP_BUNDLE:-}

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-shareextension-in-release.sh [--app PATH] [--manifest PATH] [--package-script PATH] [--build-script PATH]

Checks that Release builds keep ShareExtension.appex in the shipped extension
manifest, extension build script and packaging script. With --app, also checks a
packaged PGP Client.app for ShareExtension.appex and the bundled share helper.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --app)
      if [[ $# -lt 2 ]]; then
        echo "--app requires a path" >&2
        exit 2
      fi
      APP_BUNDLE=$2
      shift 2
      ;;
    --manifest)
      if [[ $# -lt 2 ]]; then
        echo "--manifest requires a path" >&2
        exit 2
      fi
      MANIFEST=$2
      shift 2
      ;;
    --package-script)
      if [[ $# -lt 2 ]]; then
        echo "--package-script requires a path" >&2
        exit 2
      fi
      PACKAGE_SCRIPT=$2
      shift 2
      ;;
    --build-script)
      if [[ $# -lt 2 ]]; then
        echo "--build-script requires a path" >&2
        exit 2
      fi
      BUILD_SCRIPT=$2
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

if [[ "$CONFIGURATION" != "Release" ]]; then
  echo "Skipping ShareExtension release guardrail for CONFIGURATION=$CONFIGURATION."
  exit 0
fi

for file in "$MANIFEST" "$PACKAGE_SCRIPT" "$BUILD_SCRIPT"; do
  if [[ ! -f "$file" ]]; then
    echo "::error::Required ShareExtension release input not found: $file" >&2
    exit 1
  fi
done

python3 - "$MANIFEST" <<'PY'
import json
import sys

manifest_path = sys.argv[1]
with open(manifest_path, "r", encoding="utf-8") as fh:
    manifest = json.load(fh)

targets = manifest.get("targets", [])
share = next((target for target in targets if target.get("name") == "ShareExtension"), None)
if not share:
    print(f"::error::ShareExtension missing from {manifest_path}", file=sys.stderr)
    sys.exit(1)
if share.get("kind") != "extension":
    print(f"::error::ShareExtension kind = {share.get('kind')!r}, want 'extension'", file=sys.stderr)
    sys.exit(1)
if share.get("bundleRelativePath") != "Contents/PlugIns/ShareExtension.appex":
    print(
        f"::error::ShareExtension bundleRelativePath = {share.get('bundleRelativePath')!r}",
        file=sys.stderr,
    )
    sys.exit(1)
PY

require_text() {
  local file=$1
  local text=$2
  if ! grep -Fq "$text" "$file"; then
    echo "::error::$file missing required ShareExtension release contract: $text" >&2
    exit 1
  fi
}

require_text "$BUILD_SCRIPT" "build_extension ShareExtension"
require_text "$BUILD_SCRIPT" "com.thalesmms.pgpclientgo.share"
require_text "$PACKAGE_SCRIPT" "Contents/Helpers"
require_text "$PACKAGE_SCRIPT" "pgp-client-cli"
require_text "$PACKAGE_SCRIPT" "scripts/macos/build-extensions.sh"
require_text "$PACKAGE_SCRIPT" "Contents/PlugIns"
require_text "$PACKAGE_SCRIPT" "*.appex"

if [[ -n "$APP_BUNDLE" ]]; then
  if [[ ! -d "$APP_BUNDLE" ]]; then
    echo "::error::Cannot check ShareExtension.appex in app bundle because the path does not exist: $APP_BUNDLE" >&2
    exit 1
  fi
  if [[ ! -d "$APP_BUNDLE/Contents/PlugIns/ShareExtension.appex" ]]; then
    echo "::error::ShareExtension.appex was not found in $APP_BUNDLE/Contents/PlugIns." >&2
    exit 1
  fi
  if [[ ! -x "$APP_BUNDLE/Contents/Helpers/pgp-client-cli" ]]; then
    echo "::error::Share encryption helper was not found or is not executable in $APP_BUNDLE/Contents/Helpers." >&2
    exit 1
  fi
fi

echo "ShareExtension release guard passed: source and packaged release contracts keep ShareExtension.appex and the share helper."
