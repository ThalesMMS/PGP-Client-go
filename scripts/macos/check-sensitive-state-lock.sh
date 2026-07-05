#!/usr/bin/env bash
set -uo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$ROOT"

UI_DIR=internal/ui

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-sensitive-state-lock.sh [--ui-dir DIR]

Fails if UI password entries bypass Desktop.newSensitivePasswordEntry. Visible
secret widgets must be registered so manual lock, lifecycle lock and macOS
sleep/session locks clear typed passphrases from the screen.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --ui-dir)
      if [[ $# -lt 2 ]]; then
        echo "--ui-dir requires a directory" >&2
        exit 2
      fi
      UI_DIR="$2"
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

if [[ ! -d "$UI_DIR" ]]; then
  echo "UI directory not found: $UI_DIR" >&2
  exit 2
fi

python3 - "$UI_DIR" <<'PY'
import pathlib
import re
import sys

ui_dir = pathlib.Path(sys.argv[1])
files = sorted(ui_dir.glob("*.go"))
failures = []
helper_name = "newSensitivePasswordEntry"
raw_call = "widget.NewPasswordEntry("

helper_pattern = re.compile(
    r"func\s+\([^)]*\)\s+"
    + re.escape(helper_name)
    + r"\s*\([^)]*\)\s+\*widget\.Entry\s*\{(?P<body>.*?)\n\}",
    re.S,
)

helper_found = False
helper_registers = False

for path in files:
    text = path.read_text(encoding="utf-8")
    for match in helper_pattern.finditer(text):
        helper_found = True
        body = match.group("body")
        if raw_call in body and "registerSensitiveEntry" in body:
            helper_registers = True

if not helper_found:
    failures.append(f"{ui_dir}: missing Desktop.{helper_name} helper")
elif not helper_registers:
    failures.append(f"{ui_dir}: Desktop.{helper_name} must create and register password entries")

for path in files:
    text = path.read_text(encoding="utf-8")
    allowed_ranges = [match.span("body") for match in helper_pattern.finditer(text)]
    for match in re.finditer(re.escape(raw_call), text):
        offset = match.start()
        if any(start <= offset < end for start, end in allowed_ranges):
            continue
        line = text.count("\n", 0, offset) + 1
        failures.append(
            f"{path}:{line}: use Desktop.{helper_name}() so lock clears visible secrets"
        )

if failures:
    print("Sensitive-state lock check FAILED:", file=sys.stderr)
    for failure in failures:
        print(f"  - {failure}", file=sys.stderr)
    sys.exit(1)

print("Sensitive-state lock check passed: password entries are registered for lock clearing.")
PY
