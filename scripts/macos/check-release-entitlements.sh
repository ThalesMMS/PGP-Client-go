#!/usr/bin/env sh
set -eu

MANIFEST=scripts/macos/entitlements-manifest.json
MODE=
PAYLOAD=

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-release-entitlements.sh (--source | --plist-dir DIR | --app PATH) [--manifest PATH]

Validates macOS app and extension entitlements against the canonical manifest.

Modes:
  --source         Validate checked-in .entitlements source files.
  --plist-dir DIR  Validate fixture or extracted <Target>.plist files.
  --app PATH       Extract signed entitlements from a packaged app with codesign.
EOF
}

set_mode() {
  if [ -n "$MODE" ]; then
    echo "provide exactly one of --source, --plist-dir or --app" >&2
    exit 2
  fi
  MODE=$1
  PAYLOAD=$2
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --source)
      set_mode source ""
      shift
      ;;
    --plist-dir)
      if [ "$#" -lt 2 ]; then
        echo "--plist-dir requires a directory" >&2
        exit 2
      fi
      set_mode plist-dir "$2"
      shift 2
      ;;
    --app)
      if [ "$#" -lt 2 ]; then
        echo "--app requires an app bundle path" >&2
        exit 2
      fi
      set_mode app "$2"
      shift 2
      ;;
    --manifest)
      if [ "$#" -lt 2 ]; then
        echo "--manifest requires a path" >&2
        exit 2
      fi
      MANIFEST=$2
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

if [ -z "$MODE" ]; then
  usage
  exit 2
fi
if [ ! -f "$MANIFEST" ]; then
  echo "manifest not found: $MANIFEST" >&2
  exit 2
fi
if [ "$MODE" = "plist-dir" ] && [ ! -d "$PAYLOAD" ]; then
  echo "plist directory not found: $PAYLOAD" >&2
  exit 2
fi
if [ "$MODE" = "app" ] && [ ! -d "$PAYLOAD" ]; then
  echo "app bundle not found: $PAYLOAD" >&2
  exit 2
fi

python3 - "$MANIFEST" "$MODE" "$PAYLOAD" <<'PY'
import json
import os
import plistlib
import subprocess
import sys

manifest_path, mode, payload = sys.argv[1], sys.argv[2], sys.argv[3]

with open(manifest_path, "rb") as fh:
    manifest = json.load(fh)

app_group = manifest.get("appGroup")
targets = manifest.get("targets", [])
expected_names = {target["name"] for target in targets}
failures = []


def capability_keys(entitlements):
    return {
        key
        for key in entitlements
        if key.startswith("com.apple.security.") or key == "keychain-access-groups"
    }


def load_source(target):
    path = target.get("sourcePath")
    if not path or not os.path.isfile(path):
        failures.append(f"{target['name']}: source entitlements not found: {path}")
        return None
    try:
        with open(path, "rb") as fh:
            return plistlib.load(fh)
    except Exception as exc:
        failures.append(f"{target['name']}: cannot parse {path}: {exc}")
        return None


def load_plist_dir(target):
    path = os.path.join(payload, f"{target['name']}.plist")
    if not os.path.isfile(path):
        failures.append(f"{target['name']}: entitlements not found: {path}")
        return None
    try:
        with open(path, "rb") as fh:
            return plistlib.load(fh)
    except Exception as exc:
        failures.append(f"{target['name']}: cannot parse {path}: {exc}")
        return None


def target_bundle_path(target):
    if target.get("kind") == "app":
        return payload
    rel = target.get("bundleRelativePath")
    if not rel:
        failures.append(f"{target['name']}: missing bundleRelativePath in manifest")
        return None
    return os.path.join(payload, rel)


def load_signed_app(target):
    bundle = target_bundle_path(target)
    if not bundle:
        return None
    if not os.path.isdir(bundle):
        failures.append(f"{target['name']}: bundle not found: {bundle}")
        return None
    proc = subprocess.run(
        ["codesign", "-d", "--entitlements", ":-", bundle],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=False,
    )
    if proc.returncode != 0:
        stderr = proc.stderr.decode("utf-8", "replace").strip()
        failures.append(f"{target['name']}: failed to read signed entitlements from {bundle}: {stderr}")
        return None
    try:
        return plistlib.loads(proc.stdout)
    except Exception as exc:
        failures.append(f"{target['name']}: cannot parse signed entitlements from {bundle}: {exc}")
        return None


def load_entitlements(target):
    if mode == "source":
        return load_source(target)
    if mode == "plist-dir":
        return load_plist_dir(target)
    if mode == "app":
        return load_signed_app(target)
    failures.append(f"unknown mode: {mode}")
    return None


def validate_values(name, entitlements, required):
    for key in required:
        value = entitlements.get(key)
        if key == "com.apple.security.application-groups":
            if value != [app_group]:
                failures.append(f"{name}: com.apple.security.application-groups = {value!r}, want [{app_group!r}]")
        elif key == "keychain-access-groups":
            if not isinstance(value, list) or not value:
                failures.append(f"{name}: keychain-access-groups must be a non-empty array")
        elif value is not True:
            failures.append(f"{name}: {key} = {value!r}, want true")


def validate_target(target):
    name = target["name"]
    entitlements = load_entitlements(target)
    if entitlements is None:
        return
    if not isinstance(entitlements, dict):
        failures.append(f"{name}: entitlements plist must be a dictionary")
        return

    required = set(target.get("required", []))
    forbidden = set(target.get("forbidden", []))
    caps = capability_keys(entitlements)

    missing = sorted(required - caps)
    extra = sorted(caps - required)
    present_forbidden = sorted(forbidden & set(entitlements))

    if missing:
        failures.append(f"{name}: missing required entitlements: {missing}")
    if extra:
        failures.append(f"{name}: unexpected entitlement drift: {extra}")
    if present_forbidden:
        failures.append(f"{name}: forbidden entitlements present: {present_forbidden}")
    validate_values(name, entitlements, required)


for target in targets:
    validate_target(target)

if mode == "plist-dir":
    actual = {
        filename[:-len(".plist")]
        for filename in os.listdir(payload)
        if filename.endswith(".plist")
    }
    missing = sorted(expected_names - actual)
    unexpected = sorted(actual - expected_names)
    if missing:
        failures.append(f"missing entitlement plists: {missing}")
    if unexpected:
        failures.append(f"unexpected entitlement plists: {unexpected}")

if failures:
    print("Release entitlement check FAILED:")
    for failure in failures:
        print(f"  - {failure}")
    sys.exit(1)

print(f"Release entitlement check passed ({mode}).")
PY
