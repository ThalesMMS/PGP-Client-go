#!/usr/bin/env bash
# Fails when the documented shipped-extension list diverges from the macOS
# release manifest. This keeps docs, packaging expectations and entitlement
# guardrails aligned when extension targets are added or removed.

set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

MANIFEST=scripts/macos/entitlements-manifest.json
DOC=docs/MACOS_INTEGRATION.md

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-extension-scope-consistency.sh [--manifest PATH] [--doc PATH]

Compares extension targets in scripts/macos/entitlements-manifest.json with the
`## Shipped Extensions` section in docs/MACOS_INTEGRATION.md.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --manifest)
      if [[ $# -lt 2 ]]; then
        echo "--manifest requires a path" >&2
        exit 2
      fi
      MANIFEST=$2
      shift 2
      ;;
    --doc)
      if [[ $# -lt 2 ]]; then
        echo "--doc requires a path" >&2
        exit 2
      fi
      DOC=$2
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

if [[ ! -f "$MANIFEST" ]]; then
  echo "manifest not found: $MANIFEST" >&2
  exit 2
fi
if [[ ! -f "$DOC" ]]; then
  echo "scope document not found: $DOC" >&2
  exit 2
fi

python3 - "$MANIFEST" "$DOC" <<'PY'
import json
import re
import sys
from pathlib import Path

manifest_path = Path(sys.argv[1])
doc_path = Path(sys.argv[2])

try:
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
except Exception as exc:
    print(f"cannot parse manifest {manifest_path}: {exc}", file=sys.stderr)
    sys.exit(2)

targets = manifest.get("targets", [])
if not isinstance(targets, list):
    print(f"manifest {manifest_path} must contain a targets array", file=sys.stderr)
    sys.exit(2)

configured = sorted(
    {
        target.get("name")
        for target in targets
        if isinstance(target, dict) and target.get("kind") == "extension" and target.get("name")
    }
)

doc_text = doc_path.read_text(encoding="utf-8")
section_match = re.search(
    r"^##[ \t]+Shipped Extensions[ \t]*$(.*?)(?=^##[ \t]+|\Z)",
    doc_text,
    flags=re.MULTILINE | re.DOTALL,
)
if not section_match:
    print(f"no '## Shipped Extensions' section found in {doc_path}", file=sys.stderr)
    sys.exit(1)

documented = sorted(set(re.findall(r"`([A-Za-z0-9_]+Extension)`", section_match.group(1))))

print("Configured shipped extensions (manifest):")
for name in configured:
    print(f"  - {name}")
print(f"Documented shipped extensions ({doc_path}):")
for name in documented:
    print(f"  - {name}")

if not configured:
    print(f"no extension targets found in {manifest_path}", file=sys.stderr)
    sys.exit(1)
if not documented:
    print(f"no extension names found under '## Shipped Extensions' in {doc_path}", file=sys.stderr)
    sys.exit(1)

if configured != documented:
    configured_set = set(configured)
    documented_set = set(documented)
    print(
        "shipping-extension documentation diverges from the release manifest",
        file=sys.stderr,
    )
    missing = sorted(configured_set - documented_set)
    extra = sorted(documented_set - configured_set)
    if missing:
        print(f"configured but not documented in {doc_path}:", file=sys.stderr)
        for name in missing:
            print(f"  - {name}", file=sys.stderr)
    if extra:
        print("documented as shipping but absent from the manifest:", file=sys.stderr)
        for name in extra:
            print(f"  - {name}", file=sys.stderr)
    sys.exit(1)

print("Extension scope consistency check passed: docs match the release manifest.")
PY
