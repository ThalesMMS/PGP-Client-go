#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
NOTICE=

usage() {
  cat >&2 <<'EOF'
Usage: scripts/check-crypto-dependency-metadata.sh [--root DIR] [--notice FILE]

Fails if release-critical dependency versions in THIRD_PARTY_NOTICES.md drift
from go.mod/go.sum. This keeps crypto and credential dependency notices
source-backed for release and export-compliance review.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --root)
      if [[ $# -lt 2 ]]; then
        echo "--root requires a directory" >&2
        exit 2
      fi
      ROOT="$2"
      shift 2
      ;;
    --notice)
      if [[ $# -lt 2 ]]; then
        echo "--notice requires a file" >&2
        exit 2
      fi
      NOTICE="$2"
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

if [[ -z "$NOTICE" ]]; then
  NOTICE="$ROOT/THIRD_PARTY_NOTICES.md"
fi

if [[ ! -d "$ROOT" ]]; then
  echo "repository root not found: $ROOT" >&2
  exit 2
fi

python3 - "$ROOT" "$NOTICE" <<'PY'
from pathlib import Path
import re
import sys

root = Path(sys.argv[1])
notice_path = Path(sys.argv[2])
go_mod_path = root / "go.mod"
go_sum_path = root / "go.sum"

required = [
    ("fyne.io/fyne/v2", "BSD 3-Clause License", "desktop GUI toolkit"),
    ("github.com/ProtonMail/go-crypto", "BSD 3-Clause License", "OpenPGP packet handling"),
    ("github.com/ProtonMail/gopenpgp/v3", "MIT License", "high-level OpenPGP operations"),
    ("github.com/cloudflare/circl", "BSD 3-Clause License", "X25519/ECC support"),
    ("github.com/zalando/go-keyring", "MIT License", "platform credential vault integration"),
    ("golang.org/x/crypto", "BSD 3-Clause License", "Argon2id and PBKDF2"),
    ("golang.org/x/image", "BSD 3-Clause License", "image decoding and rendering support"),
    ("golang.org/x/net", "BSD 3-Clause License", "networking support"),
]

errors = []


def fail(message):
    errors.append(message)


for path, label in ((go_mod_path, "go.mod"), (go_sum_path, "go.sum"), (notice_path, "THIRD_PARTY_NOTICES.md")):
    if not path.is_file():
        fail(f"{label} not found: {path}")

if errors:
    for error in errors:
        print(f"::error::{error}", file=sys.stderr)
    sys.exit(1)


def parse_go_mod(text):
    modules = {}
    for raw_line in text.splitlines():
        line = raw_line.strip()
        if not line or line.startswith("//") or line == ")":
            continue
        if line.startswith("require "):
            line = line[len("require ") :].strip()
            if line == "(":
                continue
        match = re.match(r"([^\s]+)\s+(v[^\s]+)", line)
        if match:
            modules[match.group(1)] = match.group(2)
    return modules


go_mod_text = go_mod_path.read_text(encoding="utf-8")
go_sum_text = go_sum_path.read_text(encoding="utf-8")
notice = notice_path.read_text(encoding="utf-8")
modules = parse_go_mod(go_mod_text)

if "Release-Critical Dependency Versions" not in notice:
    fail(f"{notice_path}: missing Release-Critical Dependency Versions section")

for module, license_name, purpose in required:
    version = modules.get(module)
    if not version:
        fail(f"go.mod is missing release-critical dependency {module}")
        continue

    checksum_prefix = f"{module} {version} "
    if checksum_prefix not in go_sum_text:
        fail(f"go.sum is missing checksum entry for {module} {version}")

    rows = [line.strip() for line in notice.splitlines() if f"`{module}`" in line]
    if not rows:
        fail(f"{notice_path}: missing notice row for {module}")
        continue
    if len(rows) > 1:
        fail(f"{notice_path}: has multiple notice rows for {module}")
        continue

    row = rows[0]
    if f"`{version}`" not in row:
        fail(f"{notice_path}: {module} notice row must record {version}")
    if license_name not in row:
        fail(f"{notice_path}: {module} notice row must record {license_name}")
    if purpose.lower() not in row.lower():
        fail(f"{notice_path}: {module} notice row should describe {purpose}")

if errors:
    print("Crypto dependency metadata check FAILED:", file=sys.stderr)
    for error in errors:
        print(f"  - {error}", file=sys.stderr)
    sys.exit(1)

print("Crypto dependency metadata check passed:")
for module, _, _ in required:
    print(f"  - {module} {modules[module]}")
PY
