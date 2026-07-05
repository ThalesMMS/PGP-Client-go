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

func TestNonEnglishSettingsSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textSettingsGeneral:        "Allgemein",
			textSettingsEncryption:     "Verschlüsselung",
			textSettingsDefaultAlg:     "Standardalgorithmus",
			textSettingsDefaultSize:    "Standardschlüsselgröße",
			textSettingsDefaultExp:     "Standardablauf (Tage)",
			textSettingsDefaultArmor:   "ASCII-Armor standardmäßig verwenden",
			textSettingsSecurity:       "Sicherheit",
			textSettingsRemember:       "Speichern von Passphrasen im Systemtresor vorschlagen",
			textSettingsCache:          "Passphrasen-Cache (Min.)",
			textSettingsVault:          "Passphrasen-Tresor",
			textSettingsClearVaultMsg:  "Alle gespeicherten Passphrasen aus dem Systemtresor entfernen",
			textSettingsClearVault:     "Tresor leeren",
			textSettingsConfirmDel:     "Vor dem Löschen von Schlüsseln bestätigen",
			textSettingsWarnTrust:      "Vor Empfängern ohne lokales Vertrauen warnen",
			textSettingsInterface:      "Oberfläche",
			textSettingsShowFullID:     "Vollständige Schlüssel-ID anzeigen",
			textSettingsNetwork:        "Netzwerk und Backup",
			textSettingsKeyserver:      "Schlüsselserver",
			textSettingsEnabledServers: "Aktive Schlüsselserver",
			textSettingsDefaultServer:  "Standardserver",
			textSettingsServerTimeout:  "Zeitlimit (s)",
			textSettingsInsecureFor:    "HKP/HTTP für %s erlauben",
			textSettingsInsecureHTTP:   "HKP/HTTP-Suche und Aktualisierung erlauben",
			textSettingsBackup:         "Backup",
			textSettingsBackupEnable:   "Backup-Erinnerungen aktivieren",
			textSettingsBackupDays:     "Erinnerung (Tage)",
			textSettingsErrExpiry:      "ungültiger Standardablauf",
			textSettingsErrCache:       "Cache muss mindestens 1 Minute betragen",
			textSettingsErrBackup:      "ungültiges Backup-Intervall",
			textSettingsErrTimeout:     "ungültiges Schlüsselserver-Zeitlimit",
		},
		"es": {
			textSettingsGeneral:        "General",
			textSettingsEncryption:     "Cifrado",
			textSettingsDefaultAlg:     "Algoritmo predeterminado",
			textSettingsDefaultSize:    "Tamaño de clave predeterminado",
			textSettingsDefaultExp:     "Vencimiento predeterminado (días)",
			textSettingsDefaultArmor:   "Usar ASCII armor de forma predeterminada",
			textSettingsSecurity:       "Seguridad",
			textSettingsRemember:       "Sugerir guardar contraseñas en el almacén del sistema",
			textSettingsCache:          "Caché de contraseña (min)",
			textSettingsVault:          "Almacén de contraseñas",
			textSettingsClearVaultMsg:  "Eliminar todas las contraseñas guardadas del almacén del sistema",
			textSettingsClearVault:     "Vaciar almacén",
			textSettingsConfirmDel:     "Confirmar antes de eliminar claves",
			textSettingsWarnTrust:      "Advertir sobre destinatarios sin confianza local",
			textSettingsInterface:      "Interfaz",
			textSettingsShowFullID:     "Mostrar ID de clave completo",
			textSettingsNetwork:        "Red y copia de seguridad",
			textSettingsKeyserver:      "Servidor de claves",
			textSettingsEnabledServers: "Servidores de claves activos",
			textSettingsDefaultServer:  "Servidor predeterminado",
			textSettingsServerTimeout:  "Tiempo límite (s)",
			textSettingsInsecureFor:    "Permitir HKP/HTTP para %s",
			textSettingsInsecureHTTP:   "Permitir búsqueda y actualización HKP/HTTP",
			textSettingsBackup:         "Copia de seguridad",
			textSettingsBackupEnable:   "Activar recordatorios de copia de seguridad",
			textSettingsBackupDays:     "Recordatorio (días)",
			textSettingsErrExpiry:      "vencimiento predeterminado inválido",
			textSettingsErrCache:       "la caché debe ser de al menos 1 minuto",
			textSettingsErrBackup:      "intervalo de copia de seguridad inválido",
			textSettingsErrTimeout:     "tiempo límite del servidor de claves inválido",
		},
		"fr": {
			textSettingsGeneral:        "Général",
			textSettingsEncryption:     "Chiffrement",
			textSettingsDefaultAlg:     "Algorithme par défaut",
			textSettingsDefaultSize:    "Taille de clé par défaut",
			textSettingsDefaultExp:     "Expiration par défaut (jours)",
			textSettingsDefaultArmor:   "Utiliser l'armure ASCII par défaut",
			textSettingsSecurity:       "Sécurité",
			textSettingsRemember:       "Suggérer l'enregistrement des phrases secrètes dans le coffre système",
			textSettingsCache:          "Cache de phrase secrète (min)",
			textSettingsVault:          "Coffre de phrases secrètes",
			textSettingsClearVaultMsg:  "Supprimer toutes les phrases secrètes enregistrées du coffre système",
			textSettingsClearVault:     "Vider le coffre",
			textSettingsConfirmDel:     "Confirmer avant de supprimer des clés",
			textSettingsWarnTrust:      "Avertir pour les destinataires sans confiance locale",
			textSettingsInterface:      "Interface",
			textSettingsShowFullID:     "Afficher l'ID de clé complet",
			textSettingsNetwork:        "Réseau et sauvegarde",
			textSettingsKeyserver:      "Serveur de clés",
			textSettingsEnabledServers: "Serveurs de clés actifs",
			textSettingsDefaultServer:  "Serveur par défaut",
			textSettingsServerTimeout:  "Délai d'attente (s)",
			textSettingsInsecureFor:    "Autoriser HKP/HTTP pour %s",
			textSettingsInsecureHTTP:   "Autoriser la recherche et l'actualisation HKP/HTTP",
			textSettingsBackup:         "Sauvegarde",
			textSettingsBackupEnable:   "Activer les rappels de sauvegarde",
			textSettingsBackupDays:     "Rappel (jours)",
			textSettingsErrExpiry:      "expiration par défaut invalide",
			textSettingsErrCache:       "le cache doit être d'au moins 1 minute",
			textSettingsErrBackup:      "intervalle de sauvegarde invalide",
			textSettingsErrTimeout:     "délai d'attente du serveur de clés invalide",
		},
		"zh-Hans": {
			textSettingsGeneral:        "通用",
			textSettingsEncryption:     "加密",
			textSettingsDefaultAlg:     "默认算法",
			textSettingsDefaultSize:    "默认密钥大小",
			textSettingsDefaultExp:     "默认过期时间（天）",
			textSettingsDefaultArmor:   "默认使用 ASCII 装甲",
			textSettingsSecurity:       "安全",
			textSettingsRemember:       "建议将密码短语存储在系统保险库中",
			textSettingsCache:          "密码短语缓存（分钟）",
			textSettingsVault:          "密码短语保险库",
			textSettingsClearVaultMsg:  "从系统保险库中清除所有已存储的密码短语",
			textSettingsClearVault:     "清空保险库",
			textSettingsConfirmDel:     "删除密钥前确认",
			textSettingsWarnTrust:      "对没有本地信任的收件人发出警告",
			textSettingsInterface:      "界面",
			textSettingsShowFullID:     "显示完整密钥 ID",
			textSettingsNetwork:        "网络和备份",
			textSettingsKeyserver:      "密钥服务器",
			textSettingsEnabledServers: "已启用的密钥服务器",
			textSettingsDefaultServer:  "默认服务器",
			textSettingsServerTimeout:  "超时（秒）",
			textSettingsInsecureFor:    "允许 %s 使用 HKP/HTTP",
			textSettingsInsecureHTTP:   "允许 HKP/HTTP 搜索和刷新",
			textSettingsBackup:         "备份",
			textSettingsBackupEnable:   "启用备份提醒",
			textSettingsBackupDays:     "提醒（天）",
			textSettingsErrExpiry:      "默认过期时间无效",
			textSettingsErrCache:       "缓存必须至少为 1 分钟",
			textSettingsErrBackup:      "备份间隔无效",
			textSettingsErrTimeout:     "密钥服务器超时无效",
		},
	}

	for language, expected := range expectations {
		for key, want := range expected {
			got := localize(language, key)
			if got != want {
				t.Fatalf("%s %s = %q, want %q", language, key, got, want)
			}
			if want != englishText[key] && got == englishText[key] {
				t.Fatalf("%s %s unexpectedly fell back to English %q", language, key, got)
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
