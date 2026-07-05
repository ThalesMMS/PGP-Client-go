#!/usr/bin/env bash
set -uo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

usage() {
  cat >&2 <<'EOF'
Usage: scripts/check-streaming-file-paths.sh [--root DIR]

Fails if file-mode crypto paths drift from bounded path streaming back to
whole-file payload reads. Key imports, backup archives and the Share helper's
small public key bundle are intentionally outside this payload guard.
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

def read(relative):
    path = root / relative
    if not path.is_file():
        failures.append(f"missing guarded source file: {relative}")
        return ""
    return path.read_text(encoding="utf-8")

def line_number(text, offset):
    return text.count("\n", 0, offset) + 1

def function_body(source, name):
    pattern = re.compile(r"func\s+(?:\([^)]*\)\s*)?" + re.escape(name) + r"\s*\(")
    match = pattern.search(source)
    if not match:
        failures.append(f"missing function {name}")
        return ""
    open_index = source.find("{", match.end())
    if open_index == -1:
        failures.append(f"missing function body for {name}")
        return ""
    depth = 0
    for index in range(open_index, len(source)):
        char = source[index]
        if char == "{":
            depth += 1
        elif char == "}":
            depth -= 1
            if depth == 0:
                return source[open_index + 1:index]
    failures.append(f"unterminated function body for {name}")
    return ""

def require_body(name, body, patterns):
    for description, pattern in patterns:
        if not re.search(pattern, body, re.S):
            failures.append(f"{name}: missing {description}")

file_ops = read("internal/pgp/file_ops.go")
if file_ops:
    forbidden = re.compile(r"\b(?:os|ioutil)\.ReadFile\s*\(|\bio\.ReadAll\s*\(|\bReadAll\s*\(")
    for match in forbidden.finditer(file_ops):
        failures.append(
            f"internal/pgp/file_ops.go:{line_number(file_ops, match.start())}: "
            "file-mode crypto must not read whole payloads into memory"
        )

    require_body("EncryptFile", function_body(file_ops, "EncryptFile"), [
        ("path input open", r"os\.Open\(inputPath\)"),
        ("OpenPGP streaming encryption writer", r"EncryptingWriter\("),
        ("context-aware copy loop", r"copyWithContext\("),
        ("atomic output promotion", r"atomicOutput\("),
    ])
    require_body("EncryptFileWithPublicKeyBundle", function_body(file_ops, "EncryptFileWithPublicKeyBundle"), [
        ("path input open", r"os\.Open\(inputPath\)"),
        ("OpenPGP streaming encryption writer", r"EncryptingWriter\("),
        ("context-aware copy loop", r"copyWithContext\("),
        ("atomic output promotion", r"atomicOutput\("),
    ])
    require_body("DecryptFile", function_body(file_ops, "DecryptFile"), [
        ("path input open", r"os\.Open\(inputPath\)"),
        ("OpenPGP streaming decryption reader", r"DecryptingReader\("),
        ("context-aware copy loop", r"copyWithContext\("),
        ("atomic output promotion", r"atomicOutput\("),
    ])
    require_body("inspectEncryptionFile", function_body(file_ops, "inspectEncryptionFile"), [
        ("bounded header allocation", r"make\(\[\]byte,\s*128\)"),
        ("bounded header read", r"\.Read\(header\)"),
        ("packet inspection reader", r"inspectEncryptionPackets\("),
    ])
    require_body("SignFile", function_body(file_ops, "SignFile"), [
        ("path input open", r"os\.Open\(inputPath\)"),
        ("cleartext streaming encoder", r"clearsign\.Encode\("),
        ("OpenPGP streaming signing writer", r"SigningWriter\("),
        ("context-aware copy loop", r"copyWithContext\("),
        ("atomic output promotion", r"atomicOutput\("),
    ])
    require_body("VerifyFile", function_body(file_ops, "VerifyFile"), [
        ("signature path open", r"os\.Open\(signaturePath\)"),
        ("detached data path open", r"os\.Open\(dataPath\)"),
        ("OpenPGP streaming verification reader", r"VerifyingReader\("),
        ("pending verified output", r"fileutil\.NewPending\("),
        ("context-aware copy loop", r"copyWithContext\("),
    ])
    require_body("verifyCleartextFile", function_body(file_ops, "verifyCleartextFile"), [
        ("path input open", r"os\.Open\(signaturePath\)"),
        ("streamed cleartext normalization", r"streamCleartextSignedMessage\("),
        ("OpenPGP streaming verification reader", r"VerifyingReader\("),
        ("context-aware copy loop", r"copyWithContext\("),
    ])
    require_body("copyWithContext", function_body(file_ops, "copyWithContext"), [
        ("bounded 128 KiB copy buffer", r"make\(\[\]byte,\s*128\*1024\)"),
        ("incremental source reads", r"\.Read\(buffer\)"),
        ("incremental destination writes", r"\.Write\(buffer\[:n\]\)"),
        ("context cancellation check", r"ctx\.Done\(\)"),
    ])

ui_app = read("internal/ui/app.go")
if ui_app:
    require_body("openPath", function_body(ui_app, "openPath"), [
        ("bounded prefix classification", r"readPrefix\(path,\s*16\*1024\)"),
    ])
    require_body("readPrefix", function_body(ui_app, "readPrefix"), [
        ("path input open", r"os\.Open\(path\)"),
        ("bounded prefix limit", r"io\.LimitReader\(file,\s*limit\)"),
    ])

cli = read("cmd/pgp-client-cli/main.go")
if cli:
    share_body = function_body(cli, "shareEncryptFile")
    require_body("shareEncryptFile", share_body, [
        ("public key bundle read", r"os\.ReadFile\(\*keysPath\)"),
        ("streaming public-bundle file encryption", r"EncryptFileWithPublicKeyBundle\("),
    ])
    forbidden_payload_reads = [
        (r"os\.ReadFile\(fs\.Arg\([01]\)\)", "shared input/output payload read"),
        (r"os\.ReadFile\(input(?:Path)?\)", "input payload read"),
        (r"io\.ReadAll\(", "whole payload ReadAll"),
    ]
    for pattern, description in forbidden_payload_reads:
        if re.search(pattern, share_body):
            failures.append(f"shareEncryptFile: forbidden {description}; stream via EncryptFileWithPublicKeyBundle")

if failures:
    print("Streaming file-path check FAILED:", file=sys.stderr)
    for failure in failures:
        print(f"  - {failure}", file=sys.stderr)
    sys.exit(1)

print("Streaming file-path check passed: file-mode crypto remains bounded and path-based.")
PY
