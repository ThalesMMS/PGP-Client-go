//go:build ci

package ui

import "testing"

func TestLocalizeUsesConfiguredCatalogsAndFallsBackToEnglish(t *testing.T) {
	if got := localize("pt-BR", textNavKeyring); got != "Chaves" {
		t.Fatalf("Portuguese keyring label = %q", got)
	}
	if got := localize("pt", textNavEncrypt); got != "Criptografar" {
		t.Fatalf("Portuguese encrypt label = %q", got)
	}
	for _, tt := range []struct {
		language string
		want     string
	}{
		{language: "de", want: "Verschlüsseln"},
		{language: "es", want: "Cifrar"},
		{language: "fr", want: "Chiffrer"},
		{language: "zh-Hans", want: "加密"},
	} {
		if got := localize(tt.language, textNavEncrypt); got != tt.want {
			t.Fatalf("%s encrypt label = %q, want %q", tt.language, got, tt.want)
		}
	}
	if got := localize("de", textBackupTitle); got != "Backup" {
		t.Fatalf("fallback backup label = %q", got)
	}
	if got := localize("pt-BR", "missing.translation.key"); got != "missing.translation.key" {
		t.Fatalf("missing key fallback = %q", got)
	}
}

func TestLocalizationCatalogsHaveMatchingKeys(t *testing.T) {
	catalogs := localizationCatalogs()
	for _, language := range []string{"en", "pt-BR", "de", "es", "fr", "zh-Hans"} {
		if _, ok := catalogs[language]; !ok {
			t.Fatalf("missing %s localization catalog", language)
		}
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

func TestLanguageOptionsRoundTripMacPGPLocaleSet(t *testing.T) {
	labels := languageOptions()
	want := map[string]string{
		"English":            "en",
		"Português (Brasil)": "pt-BR",
		"Deutsch":            "de",
		"Español":            "es",
		"Français":           "fr",
		"简体中文":               "zh-Hans",
	}
	if len(labels) != len(want) {
		t.Fatalf("language labels = %v", labels)
	}
	for _, label := range labels {
		code, ok := want[label]
		if !ok {
			t.Fatalf("unexpected language label %q in %v", label, labels)
		}
		if got := languageCode(label); got != code {
			t.Fatalf("languageCode(%q) = %q, want %q", label, got, code)
		}
		if got := languageLabel(code); got != label {
			t.Fatalf("languageLabel(%q) = %q, want %q", code, got, label)
		}
	}
}
