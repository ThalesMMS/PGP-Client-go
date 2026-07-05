#!/usr/bin/env bash
# Validates the App Store screenshot set against its manifest.
#
# Usage:
#   scripts/check-screenshots.sh [assets-dir] [--require-complete]

set -uo pipefail

assets_dir="app-store-assets/screenshots"
require_complete=0
for arg in "$@"; do
  case "$arg" in
    --require-complete) require_complete=1 ;;
    *) assets_dir="$arg" ;;
  esac
done

manifest="$assets_dir/manifest.json"
fail=0
err() { echo "::error::$*" >&2; fail=1; }

if [[ ! -f "$manifest" ]]; then
  echo "::error::Screenshot manifest not found: $manifest" >&2
  exit 1
fi

parsed="$(python3 - "$manifest" <<'PY'
import json
import sys

try:
    with open(sys.argv[1]) as handle:
        manifest = json.load(handle)
except Exception as exc:
    print("FATAL\t%s" % exc)
    sys.exit(0)

try:
    print("DIMS\t%s" % manifest["target"]["requiredDimensions"])
    sequences = []
    for screenshot in manifest["screenshots"]:
        sequences.append(int(screenshot["sequence"]))
        for appearance, relative in screenshot["files"].items():
            print(
                "FILE\t%s\t%d\t%s\t%s"
                % (
                    relative,
                    int(bool(screenshot.get("optional", False))),
                    screenshot["subject"],
                    appearance,
                )
            )
    if len(set(sequences)) != len(sequences):
        print("ERROR\tDuplicate sequence numbers in manifest")
    if sorted(sequences) != list(range(1, len(sequences) + 1)):
        print("ERROR\tSequence numbers must be contiguous starting at 1")
    for key, value in manifest["build"].items():
        if str(value).startswith("TBD"):
            print("TBD\t%s" % key)
except (KeyError, TypeError, ValueError) as exc:
    print("FATAL\tManifest missing required field: %s" % exc)
PY
)"

if grep -q $'^FATAL\t' <<<"$parsed"; then
  err "Invalid manifest: $(grep $'^FATAL\t' <<<"$parsed" | cut -f2-)"
  exit 1
fi

required_dims="$(grep $'^DIMS\t' <<<"$parsed" | head -1 | cut -f2)"

while IFS=$'\t' read -r tag rest; do
  [[ "$tag" == "ERROR" ]] && err "$rest"
done <<<"$parsed"

declared_files=()
while IFS=$'\t' read -r tag rel optional subject appearance; do
  [[ "$tag" == "FILE" ]] || continue
  declared_files+=("$rel")
  path="$assets_dir/$rel"

  if [[ ! -f "$path" ]]; then
    if [[ "$require_complete" -eq 1 && "$optional" != "1" ]]; then
      err "Required screenshot missing: $rel"
    else
      echo "  pending: $rel"
    fi
    continue
  fi

  png_check="$(python3 - "$path" "$required_dims" <<'PY'
import struct
import sys

path, required = sys.argv[1:3]
try:
    with open(path, "rb") as handle:
        header = handle.read(24)
    if len(header) < 24 or header[:8] != b"\x89PNG\r\n\x1a\n" or header[12:16] != b"IHDR":
        print("ERROR\tNot a PNG file (empty or placeholder)")
        sys.exit(0)
    width, height = struct.unpack(">II", header[16:24])
    actual = "%dx%d" % (width, height)
    if actual != required:
        print("ERROR\tWrong dimensions: %s (expected %s)" % (actual, required))
        sys.exit(0)
    print("OK\t%s" % actual)
except Exception as exc:
    print("ERROR\tCould not inspect PNG: %s" % exc)
PY
)"
  if grep -q $'^ERROR\t' <<<"$png_check"; then
    err "$(grep $'^ERROR\t' <<<"$png_check" | cut -f2-) for $rel"
    continue
  fi
  actual_dims="$(grep $'^OK\t' <<<"$png_check" | cut -f2)"
  echo "  ok: $rel ($actual_dims)"
done <<<"$parsed"

while IFS= read -r found; do
  rel="${found#"$assets_dir/"}"
  if ! printf '%s\n' "${declared_files[@]}" | grep -qxF "$rel"; then
    err "Stray screenshot file not listed in manifest: $rel"
  fi
done < <(find "$assets_dir" -type f -name '*.png' 2>/dev/null)

if [[ "$require_complete" -eq 1 ]]; then
  while IFS=$'\t' read -r tag key; do
    [[ "$tag" == "TBD" ]] && err "Build provenance not populated: build.$key is still TBD"
  done <<<"$parsed"
fi

if [[ "$fail" -ne 0 ]]; then
  echo "Screenshot validation FAILED." >&2
  exit 1
fi

if [[ "$require_complete" -eq 1 ]]; then
  echo "Screenshot validation passed: complete, provenanced, correctly sized set."
else
  echo "Screenshot validation passed (captured files valid; missing captures are allowed pre-release)."
fi
