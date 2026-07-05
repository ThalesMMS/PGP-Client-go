#!/usr/bin/env bash
# Enforces localization catalog parity for the Go/Fyne UI catalogs.
#
# The catalogs live in internal/ui/i18n.go, so the guard delegates to the
# focused ci-tag UI tests that verify every supported language has the English
# key set, non-English override catalogs avoid fallback drift, and representative
# surfaces remain translated.

set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

go test -count=1 -tags ci ./internal/ui -run 'TestLocalizeUsesConfiguredCatalogsAndFallsBackToEnglish|TestLocalizationCatalogsHaveMatchingKeys|TestNonEnglishOverrideCatalogsAvoidEnglishFallbacks|TestNonEnglish.*UsesLocalizedCatalogs'
