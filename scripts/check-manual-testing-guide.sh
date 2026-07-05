#!/usr/bin/env bash
set -uo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

GUIDE=${1:-docs/MANUAL_TESTING_GUIDE.md}

usage() {
  cat >&2 <<'EOF'
Usage: scripts/check-manual-testing-guide.sh [docs/MANUAL_TESTING_GUIDE.md]

Validates the release manual testing guide structure so signed-candidate manual
gates stay aligned with the release matrix and cannot be accidentally checked
off in the template.
EOF
}

case "${1:-}" in
  -h|--help)
    usage
    exit 0
    ;;
esac

if [[ ! -f "$GUIDE" ]]; then
  echo "manual testing guide not found: $GUIDE" >&2
  exit 2
fi

python3 - "$GUIDE" <<'PY'
import pathlib
import re
import sys

guide_path = pathlib.Path(sys.argv[1])
text = guide_path.read_text(encoding="utf-8")
failures = []

def require(description, condition):
    if not condition:
        failures.append(description)

def contains(description, needle):
    require(f"missing {description}: {needle}", needle in text)

contains("title", "# PGP Client Go Manual Testing Guide")
contains("release target", "Release target: PGP Client Go macOS signed candidate")
contains("document version", "Document version:")
require(
    "missing last-updated YYYY-MM-DD line",
    re.search(r"^Last updated: [0-9]{4}-[0-9]{2}-[0-9]{2}$", text, re.M) is not None,
)

for section in [
    "## QA Sign-Off",
    "## Execution Tracking",
    "## Prerequisites",
    "## State Setup",
    "## Core App Tests",
    "## Extension Tests",
    "## Store And Runtime Tests",
]:
    contains("section", section)

for item in [
    "QA lead reviewed `docs/FEATURE_MATRIX.md` and `docs/RELEASE_TEST_MATRIX.md`.",
    "QA lead confirmed all required install states were tested.",
    "QA lead confirmed all required keyring states were tested.",
    "QA lead confirmed signed runtime validation output and release evidence bundle are archived.",
    "QA lead confirmed critical findings are linked as GitHub issues.",
    "QA lead approved this run for release consideration.",
]:
    contains("QA checkbox", f"- [ ] {item}")

for field in ["QA lead:", "Date:", "Release build/archive:", "Commit:", "Signed artifact:"]:
    contains("QA sign-off field", field)

checked = re.findall(r"^[ \t]*- \[[xX]\]", text, re.M)
require("guide template contains pre-checked checklist items", not checked)
unchecked_count = len(re.findall(r"^[ \t]*- \[ \]", text, re.M))
require(f"guide has too few unchecked checklist items ({unchecked_count}, want >= 60)", unchecked_count >= 60)

tracking_rows = set()
for line in text.splitlines():
    if not line.startswith("| "):
        continue
    cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
    if cells and re.fullmatch(r"[A-Z][A-Z0-9-]*", cells[0]):
        tracking_rows.add(cells[0])

required_tracking = [
    "IS-FRESH",
    "IS-UPGRADE",
    "KS-EMPTY",
    "KS-POPULATED",
    "CORE-KEY",
    "CORE-ENCDEC",
    "CORE-SIGNVERIFY",
    "CORE-SVC",
    "CORE-BACKUP",
    "CORE-KEYSERVER",
    "EXT-FINDER",
    "EXT-QL",
    "EXT-THUMB",
    "EXT-SHARE",
    "EXT-CROSS",
    "RUNTIME",
    "STORE",
    "QA-SIGNOFF",
]
for row in required_tracking:
    require(f"missing execution tracking row for {row}", row in tracking_rows)

for status in ["Pass", "Fail", "Blocked", "Not run"]:
    contains("execution status", status)

required_blocks = [
    "CORE-KEY-1.1",
    "CORE-KEY-1.2",
    "CORE-KEY-1.3",
    "CORE-KEY-1.4",
    "CORE-ENCDEC-1.1",
    "CORE-ENCDEC-1.2",
    "CORE-ENCDEC-1.3",
    "CORE-SIGNVERIFY-1.1",
    "CORE-SIGNVERIFY-1.2",
    "CORE-SVC-1.1",
    "CORE-BACKUP-1.1",
    "CORE-KEYSERVER-1.1",
    "EXT-FINDER-1.1",
    "EXT-FINDER-1.2",
    "EXT-FINDER-1.3",
    "EXT-QL-1.1",
    "EXT-QL-1.2",
    "EXT-THUMB-1.1",
    "EXT-THUMB-1.2",
    "EXT-SHARE-1.1",
    "EXT-SHARE-1.2",
    "EXT-SHARE-1.3",
    "EXT-CROSS-1.1",
    "RUNTIME-1.1",
    "RUNTIME-1.2",
    "RUNTIME-1.3",
    "STORE-1.1",
    "STORE-1.2",
    "QA-SIGNOFF",
]

headings = list(re.finditer(r"^### ([A-Z][A-Z0-9-]*(?:-[0-9]+\.[0-9]+)?): .+$", text, re.M))
blocks = {}
for index, match in enumerate(headings):
    block_id = match.group(1)
    start = match.end()
    end = headings[index + 1].start() if index + 1 < len(headings) else len(text)
    blocks[block_id] = text[start:end]

for block_id in required_blocks:
    require(f"missing manual test block {block_id}", block_id in blocks)

for block_id, body in blocks.items():
    if block_id not in required_blocks:
        continue
    require(f"{block_id} has no numbered steps", re.search(r"^\d+\. ", body, re.M) is not None or block_id == "QA-SIGNOFF")
    require(f"{block_id} missing Expected section", "Expected:" in body or block_id == "QA-SIGNOFF")
    if block_id != "QA-SIGNOFF":
        require(f"{block_id} has no expected checklist items", re.search(r"^[ \t]*- \[ \]", body, re.M) is not None)

for required in [
    "scripts/macos/validate-signed-runtime.sh",
    "scripts/macos/capture-release-evidence.sh",
    "--share-smoke-recipient",
    "PGP_CLIENT_GO_APP_GROUP_CONTAINER",
    "group.com.thalesmms.pgpclientgo.shared",
    "docs/FEATURE_MATRIX.md",
    "docs/RELEASE_TEST_MATRIX.md",
]:
    contains("release evidence reference", required)

if failures:
    print("Manual testing guide check FAILED:", file=sys.stderr)
    for failure in failures:
        print(f"  - {failure}", file=sys.stderr)
    sys.exit(1)

print(f"Manual testing guide check passed: {guide_path}")
PY
