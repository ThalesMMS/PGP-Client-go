#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)

usage() {
  cat >&2 <<'EOF'
Usage: scripts/macos/check-darwin-bridge-boundaries.sh [--root DIR]

Fails if Objective-C/cgo bridge files are not constrained to Darwin+cgo builds,
or if CI-excluded non-callback bridges lack a ci default stub.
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

if [[ ! -d "$ROOT" ]]; then
  echo "repository root not found: $ROOT" >&2
  exit 2
fi

python3 - "$ROOT" <<'PY'
import pathlib
import re
import sys

root = pathlib.Path(sys.argv[1])
failures = []
bridges = []


def rel(path):
    return str(path.relative_to(root))


def line_number(text, offset):
    return text.count("\n", 0, offset) + 1


def build_expr(path, text):
    package_match = re.search(r"(?m)^package\s+\w+", text)
    header = text[: package_match.start()] if package_match else text
    match = re.search(r"(?m)^//go:build\s+(.+)$", header)
    if not match:
        return ""
    return match.group(1).strip()


def has_positive_term(expr, term):
    return re.search(r"(?<![!\w])" + re.escape(term) + r"(?!\w)", expr) is not None


def has_negated_term(expr, term):
    return re.search(r"!\s*" + re.escape(term) + r"(?!\w)", expr) is not None


def is_native_bridge(text):
    return (
        'import "C"' in text
        or "#import <AppKit/AppKit.h>" in text
        or "#import <Foundation/Foundation.h>" in text
        or "#import <UserNotifications/UserNotifications.h>" in text
    )


def go_files():
    scan_roots = [root / "cmd", root / "internal"]
    for scan_root in scan_roots:
        if not scan_root.is_dir():
            continue
        for path in sorted(scan_root.rglob("*.go")):
            if path.name.endswith("_test.go"):
                continue
            if any(part in {"vendor", ".git"} for part in path.parts):
                continue
            yield path


for path in go_files():
    text = path.read_text(encoding="utf-8")
    if not is_native_bridge(text):
        continue

    bridges.append(path)
    expression = build_expr(path, text)
    label = rel(path)

    if not path.name.endswith("_darwin.go"):
        failures.append(f"{label}: native cgo bridge file must be named *_darwin.go")
    if not expression:
        failures.append(f"{label}: native cgo bridge file is missing //go:build")
        continue
    if not has_positive_term(expression, "darwin"):
        failures.append(f"{label}: //go:build must include darwin, got {expression!r}")
    if not has_positive_term(expression, "cgo"):
        failures.append(f"{label}: //go:build must include cgo, got {expression!r}")

    if has_negated_term(expression, "ci") and not path.name.endswith("_callback_darwin.go"):
        suffix = "_darwin.go"
        base_name = path.name[: -len(suffix)] if path.name.endswith(suffix) else path.stem
        default_name = base_name + "_default.go"
        default_path = path.with_name(default_name)
        if not default_path.is_file():
            failures.append(f"{label}: CI-excluded bridge needs fallback stub {rel(default_path)}")
            continue
        default_text = default_path.read_text(encoding="utf-8")
        default_expr = build_expr(default_path, default_text)
        if not default_expr:
            failures.append(f"{rel(default_path)}: fallback stub is missing //go:build")
        elif not has_positive_term(default_expr, "ci"):
            failures.append(
                f"{rel(default_path)}: fallback for CI-excluded bridge must include ci, got {default_expr!r}"
            )

for path in go_files():
    text = path.read_text(encoding="utf-8")
    if "import \"C\"" not in text:
        continue
    expression = build_expr(path, text)
    if expression:
        continue
    for match in re.finditer(r'import\s+"C"', text):
        failures.append(f"{rel(path)}:{line_number(text, match.start())}: import \"C\" requires a build tag")

if failures:
    print("Darwin bridge boundary check FAILED:", file=sys.stderr)
    for failure in failures:
        print(f"  - {failure}", file=sys.stderr)
    sys.exit(1)

print(
    "Darwin bridge boundary check passed: "
    f"{len(bridges)} native bridge files are Darwin+cgo gated."
)
PY
