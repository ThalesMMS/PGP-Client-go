//go:build ci

package ui

import "testing"

func TestLocalizeUsesPortugueseAndFallsBackToEnglish(t *testing.T) {
	if got := localize("pt-BR", textNavKeyring); got != "Chaves" {
		t.Fatalf("Portuguese keyring label = %q", got)
	}
	if got := localize("pt", textNavEncrypt); got != "Criptografar" {
		t.Fatalf("Portuguese encrypt label = %q", got)
	}
	if got := localize("de", textNavKeyring); got != "Keyring" {
		t.Fatalf("fallback keyring label = %q", got)
	}
	if got := localize("pt-BR", "missing.translation.key"); got != "missing.translation.key" {
		t.Fatalf("missing key fallback = %q", got)
	}
}

func TestLocalizationCatalogsHaveMatchingKeys(t *testing.T) {
	catalogs := localizationCatalogs()
	if len(catalogs) < 2 {
		t.Fatalf("catalog count = %d, want at least 2", len(catalogs))
	}
	for language, catalog := range catalogs {
		for key := range englishText {
			if _, ok := catalog[key]; !ok {
				t.Fatalf("%s catalog missing key %q", language, key)
			}
		}
		for key := range catalog {
			if _, ok := englishText[key]; !ok {
				t.Fatalf("%s catalog has extra key %q", language, key)
			}
		}
	}
}
