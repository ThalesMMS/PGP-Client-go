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

func TestNonEnglishKeyGenerationSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textKeygenTitle:         "Neuen Schlüssel erzeugen",
			textKeygenName:          "Name",
			textKeygenNameHelp:      "Vollständiger Name",
			textKeygenEmail:         "E-Mail",
			textKeygenComment:       "Kommentar",
			textKeygenOptional:      "Optional",
			textKeygenAlgorithm:     "Algorithmus",
			textKeygenKeySize:       "Schlüsselgröße",
			textKeygenExpiration:    "Ablauf (Tage, 0 = nie)",
			textKeygenPassphrase:    "Passphrase",
			textKeygenRecommended:   "Empfohlen",
			textKeygenConfirm:       "Bestätigen",
			textKeygenRepeat:        "Passphrase wiederholen",
			textKeygenStoreVault:    "Im Systemtresor speichern",
			textKeygenStrengthHelp:  "Verwenden Sie eine lange, eindeutige Passphrase.",
			textKeygenNoPassphrase:  "Keine Passphrase: Der Schlüssel wird ohne lokalen Schutz gespeichert.",
			textKeygenShort:         "Kurze Passphrase; verwenden Sie mindestens 12 Zeichen.",
			textKeygenReasonable:    "Ausreichende Stärke; eine längere Passphrase wird empfohlen.",
			textKeygenLong:          "Lange Passphrase.",
			textKeygenGenerate:      "Erzeugen",
			textKeygenErrMismatch:   "Passphrasen stimmen nicht überein",
			textKeygenErrExpiration: "ungültiger Ablauf",
			textKeygenGenerating:    "Schlüssel wird erzeugt...",
			textKeygenCreated:       "Neuer Schlüssel erstellt",
		},
		"es": {
			textKeygenTitle:         "Generar nueva clave",
			textKeygenName:          "Nombre",
			textKeygenNameHelp:      "Nombre completo",
			textKeygenEmail:         "Correo electrónico",
			textKeygenComment:       "Comentario",
			textKeygenOptional:      "Opcional",
			textKeygenAlgorithm:     "Algoritmo",
			textKeygenKeySize:       "Tamaño de clave",
			textKeygenExpiration:    "Vencimiento (días, 0 = nunca)",
			textKeygenPassphrase:    "Contraseña",
			textKeygenRecommended:   "Recomendado",
			textKeygenConfirm:       "Confirmar",
			textKeygenRepeat:        "Repetir la contraseña",
			textKeygenStoreVault:    "Guardar en el almacén del sistema",
			textKeygenStrengthHelp:  "Usa una contraseña larga y única.",
			textKeygenNoPassphrase:  "Sin contraseña: la clave se almacenará sin protección local.",
			textKeygenShort:         "Contraseña corta; usa al menos 12 caracteres.",
			textKeygenReasonable:    "Seguridad razonable; se recomienda una contraseña más larga.",
			textKeygenLong:          "Contraseña larga.",
			textKeygenGenerate:      "Generar",
			textKeygenErrMismatch:   "las contraseñas no coinciden",
			textKeygenErrExpiration: "vencimiento inválido",
			textKeygenGenerating:    "Generando clave...",
			textKeygenCreated:       "Nueva clave creada",
		},
		"fr": {
			textKeygenTitle:         "Générer une nouvelle clé",
			textKeygenName:          "Nom",
			textKeygenNameHelp:      "Nom complet",
			textKeygenEmail:         "E-mail",
			textKeygenComment:       "Commentaire",
			textKeygenOptional:      "Facultatif",
			textKeygenAlgorithm:     "Algorithme",
			textKeygenKeySize:       "Taille de clé",
			textKeygenExpiration:    "Expiration (jours, 0 = jamais)",
			textKeygenPassphrase:    "Phrase secrète",
			textKeygenRecommended:   "Recommandé",
			textKeygenConfirm:       "Confirmer",
			textKeygenRepeat:        "Répéter la phrase secrète",
			textKeygenStoreVault:    "Enregistrer dans le coffre système",
			textKeygenStrengthHelp:  "Utilisez une phrase secrète longue et unique.",
			textKeygenNoPassphrase:  "Aucune phrase secrète: la clé sera stockée sans protection locale.",
			textKeygenShort:         "Phrase secrète courte; utilisez au moins 12 caractères.",
			textKeygenReasonable:    "Sécurité raisonnable; une phrase secrète plus longue est recommandée.",
			textKeygenLong:          "Phrase secrète longue.",
			textKeygenGenerate:      "Générer",
			textKeygenErrMismatch:   "les phrases secrètes ne correspondent pas",
			textKeygenErrExpiration: "expiration invalide",
			textKeygenGenerating:    "Génération de la clé...",
			textKeygenCreated:       "Nouvelle clé créée",
		},
		"zh-Hans": {
			textKeygenTitle:         "生成新密钥",
			textKeygenName:          "姓名",
			textKeygenNameHelp:      "全名",
			textKeygenEmail:         "电子邮件",
			textKeygenComment:       "备注",
			textKeygenOptional:      "可选",
			textKeygenAlgorithm:     "算法",
			textKeygenKeySize:       "密钥大小",
			textKeygenExpiration:    "过期时间（天，0 = 永不过期）",
			textKeygenPassphrase:    "密码短语",
			textKeygenRecommended:   "推荐",
			textKeygenConfirm:       "确认",
			textKeygenRepeat:        "再次输入密码短语",
			textKeygenStoreVault:    "存储在系统保险库中",
			textKeygenStrengthHelp:  "使用长且唯一的密码短语。",
			textKeygenNoPassphrase:  "无密码短语：密钥将不受本地保护地存储。",
			textKeygenShort:         "密码短语过短；请至少使用 12 个字符。",
			textKeygenReasonable:    "强度尚可；建议使用更长的密码短语。",
			textKeygenLong:          "密码短语较长。",
			textKeygenGenerate:      "生成",
			textKeygenErrMismatch:   "密码短语不匹配",
			textKeygenErrExpiration: "过期时间无效",
			textKeygenGenerating:    "正在生成密钥...",
			textKeygenCreated:       "已创建新密钥",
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

func TestNonEnglishKeyserverSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textKeyserverTitle:          "Schlüsselserver",
			textKeyserverServer:         "Server",
			textKeyserverQuery:          "E-Mail, Fingerabdruck oder Schlüssel-ID",
			textKeyserverIdentity:       "Identität",
			textKeyserverNoIdentity:     "Keine veröffentlichte Identität",
			textKeyserverSearch:         "Suchen",
			textKeyserverQuerying:       "Server wird abgefragt...",
			textKeyserverResultsFormat:  "%d Ergebnis(se)",
			textKeyserverImportSelected: "Auswahl importieren",
			textKeyserverSelectResult:   "Ergebnis auswählen",
			textKeyserverDownloading:    "Schlüssel wird heruntergeladen...",
			textKeyserverImported:       "Schlüssel vom Server importiert",
		},
		"es": {
			textKeyserverTitle:          "Servidor de claves",
			textKeyserverServer:         "Servidor",
			textKeyserverQuery:          "Correo electrónico, huella digital o ID de clave",
			textKeyserverIdentity:       "Identidad",
			textKeyserverNoIdentity:     "Sin identidad publicada",
			textKeyserverSearch:         "Buscar",
			textKeyserverQuerying:       "Consultando servidor...",
			textKeyserverResultsFormat:  "%d resultado(s)",
			textKeyserverImportSelected: "Importar selección",
			textKeyserverSelectResult:   "selecciona un resultado",
			textKeyserverDownloading:    "Descargando clave...",
			textKeyserverImported:       "Clave importada del servidor",
		},
		"fr": {
			textKeyserverTitle:          "Serveur de clés",
			textKeyserverServer:         "Serveur",
			textKeyserverQuery:          "E-mail, empreinte ou ID de clé",
			textKeyserverIdentity:       "Identité",
			textKeyserverNoIdentity:     "Aucune identité publiée",
			textKeyserverSearch:         "Rechercher",
			textKeyserverQuerying:       "Interrogation du serveur...",
			textKeyserverResultsFormat:  "%d résultat(s)",
			textKeyserverImportSelected: "Importer la sélection",
			textKeyserverSelectResult:   "sélectionnez un résultat",
			textKeyserverDownloading:    "Téléchargement de la clé...",
			textKeyserverImported:       "Clé importée depuis le serveur",
		},
		"zh-Hans": {
			textKeyserverTitle:          "密钥服务器",
			textKeyserverServer:         "服务器",
			textKeyserverQuery:          "电子邮件、指纹或密钥 ID",
			textKeyserverIdentity:       "身份",
			textKeyserverNoIdentity:     "没有已发布的身份",
			textKeyserverSearch:         "搜索",
			textKeyserverQuerying:       "正在查询服务器...",
			textKeyserverResultsFormat:  "%d 个结果",
			textKeyserverImportSelected: "导入所选项",
			textKeyserverSelectResult:   "请选择一个结果",
			textKeyserverDownloading:    "正在下载密钥...",
			textKeyserverImported:       "已从服务器导入密钥",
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
