//go:build ci

package ui

import (
	"os"
	"regexp"
	"sort"
	"testing"
)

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

func TestNonEnglishOverrideCatalogsAvoidEnglishFallbacks(t *testing.T) {
	source, err := os.ReadFile("i18n.go")
	if err != nil {
		t.Fatalf("read i18n.go: %v", err)
	}

	keyMatches := regexp.MustCompile(`(?m)^\s*(text\w+)\s+=\s+"[^"]+"`).FindAllStringSubmatch(string(source), -1)
	keys := make([]string, 0, len(keyMatches))
	for _, match := range keyMatches {
		keys = append(keys, match[1])
	}

	entryPattern := regexp.MustCompile(`(?m)^\s*(text\w+)\s*:`)
	for _, catalogName := range []string{"germanText", "spanishText", "frenchText", "simplifiedChineseText"} {
		bodyPattern := regexp.MustCompile(`(?s)var ` + catalogName + ` = mergedText\(map\[string\]string\{(.*?)\n\}\)`)
		bodyMatch := bodyPattern.FindStringSubmatch(string(source))
		if bodyMatch == nil {
			t.Fatalf("missing %s override catalog", catalogName)
		}
		entries := map[string]bool{}
		for _, match := range entryPattern.FindAllStringSubmatch(bodyMatch[1], -1) {
			entries[match[1]] = true
		}
		var missing []string
		for _, key := range keys {
			if !entries[key] {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			t.Fatalf("%s falls back to English for %d key(s): %v", catalogName, len(missing), missing)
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

func TestNonEnglishBackupSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textBackupTitle:           "Backup",
			textBackupEncrypt:         "Backup mit Passwort verschlüsseln",
			textBackupPlainWarning:    "Unverschlüsselte Backups enthalten private Schlüssel im Klartext.",
			textBackupPassword:        "Backup-Passwort",
			textBackupConfirm:         "Bestätigen",
			textBackupContinue:        "Weiter",
			textBackupMismatch:        "Passwörter stimmen nicht überein",
			textBackupCreating:        "Backup wird erstellt...",
			textBackupCreated:         "Backup erstellt",
			textPaperBackupTitle:      "Papier-Schlüsselbackup",
			textPaperBackupPrivateKey: "Privater Schlüssel als ASCII-Armor",
			textPaperBackupWarning:    "Dieses Papierbackup enthält privates Schlüsselmaterial. Bewahren Sie gedruckte und gespeicherte Kopien sicher auf.",
			textPaperBackupGenerated:  "Erstellt: %s",
			textPaperBackupNoQR:       "QR-Code wird nur für private Schlüssel unter 2 KB angezeigt.",
			textPaperBackupPrint:      "Drucken",
			textPaperBackupPrinting:   "Papierbackup wird gedruckt...",
			textPaperBackupPrinted:    "Papierbackup an Drucker gesendet",
			textPaperBackupPrintNoSys: "Drucken ist auf diesem System nicht verfügbar",
			textPaperBackupSave:       "Text speichern...",
			textPaperBackupSaved:      "Papierbackup gespeichert",
		},
		"es": {
			textBackupTitle:           "Copia de seguridad",
			textBackupEncrypt:         "Cifrar copia de seguridad con contraseña",
			textBackupPlainWarning:    "Las copias de seguridad sin cifrar contienen claves privadas en texto claro.",
			textBackupPassword:        "Contraseña de copia de seguridad",
			textBackupConfirm:         "Confirmar",
			textBackupContinue:        "Continuar",
			textBackupMismatch:        "las contraseñas no coinciden",
			textBackupCreating:        "Creando copia de seguridad...",
			textBackupCreated:         "Copia de seguridad creada",
			textPaperBackupTitle:      "Copia de seguridad en papel",
			textPaperBackupPrivateKey: "Clave privada en ASCII armor",
			textPaperBackupWarning:    "Esta copia de seguridad en papel contiene material de clave privada. Guarda las copias impresas y guardadas de forma segura.",
			textPaperBackupGenerated:  "Generado: %s",
			textPaperBackupNoQR:       "El código QR solo se muestra para claves privadas de menos de 2 KB.",
			textPaperBackupPrint:      "Imprimir",
			textPaperBackupPrinting:   "Imprimiendo copia de seguridad en papel...",
			textPaperBackupPrinted:    "Copia de seguridad en papel enviada a la impresora",
			textPaperBackupPrintNoSys: "La impresión no está disponible en este sistema",
			textPaperBackupSave:       "Guardar texto...",
			textPaperBackupSaved:      "Copia de seguridad en papel guardada",
		},
		"fr": {
			textBackupTitle:           "Sauvegarde",
			textBackupEncrypt:         "Chiffrer la sauvegarde avec un mot de passe",
			textBackupPlainWarning:    "Les sauvegardes non chiffrées contiennent des clés privées en clair.",
			textBackupPassword:        "Mot de passe de sauvegarde",
			textBackupConfirm:         "Confirmer",
			textBackupContinue:        "Continuer",
			textBackupMismatch:        "les mots de passe ne correspondent pas",
			textBackupCreating:        "Création de la sauvegarde...",
			textBackupCreated:         "Sauvegarde créée",
			textPaperBackupTitle:      "Sauvegarde papier de clé",
			textPaperBackupPrivateKey: "Clé privée en armure ASCII",
			textPaperBackupWarning:    "Cette sauvegarde papier contient du matériel de clé privée. Conservez les copies imprimées et enregistrées en lieu sûr.",
			textPaperBackupGenerated:  "Généré: %s",
			textPaperBackupNoQR:       "Le code QR n'est affiché que pour les clés privées de moins de 2 KB.",
			textPaperBackupPrint:      "Imprimer",
			textPaperBackupPrinting:   "Impression de la sauvegarde papier...",
			textPaperBackupPrinted:    "Sauvegarde papier envoyée à l'imprimante",
			textPaperBackupPrintNoSys: "L'impression n'est pas disponible sur ce système",
			textPaperBackupSave:       "Enregistrer le texte...",
			textPaperBackupSaved:      "Sauvegarde papier enregistrée",
		},
		"zh-Hans": {
			textBackupTitle:           "备份",
			textBackupEncrypt:         "使用密码加密备份",
			textBackupPlainWarning:    "未加密的备份以明文包含私钥。",
			textBackupPassword:        "备份密码",
			textBackupConfirm:         "确认",
			textBackupContinue:        "继续",
			textBackupMismatch:        "密码不匹配",
			textBackupCreating:        "正在创建备份...",
			textBackupCreated:         "已创建备份",
			textPaperBackupTitle:      "纸质密钥备份",
			textPaperBackupPrivateKey: "私钥 ASCII 装甲",
			textPaperBackupWarning:    "这份纸质备份包含私钥材料。请安全保存打印和已保存的副本。",
			textPaperBackupGenerated:  "生成时间：%s",
			textPaperBackupNoQR:       "只有小于 2 KB 的私钥会显示二维码。",
			textPaperBackupPrint:      "打印",
			textPaperBackupPrinting:   "正在打印纸质备份...",
			textPaperBackupPrinted:    "纸质备份已发送到打印机",
			textPaperBackupPrintNoSys: "此系统不支持打印",
			textPaperBackupSave:       "保存文本...",
			textPaperBackupSaved:      "已保存纸质备份",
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

func TestNonEnglishKeyringSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textKeyringLoadError:     "Schlüssel konnten nicht geladen werden: %s",
			textKeyringSearch:        "Schlüssel suchen...",
			textKeyringFilterAll:     "Alle",
			textKeyringFilterSecret:  "Geheim",
			textKeyringFilterPublic:  "Öffentlich",
			textKeyringFilterInvalid: "Ungültig",
			textKeyringSortName:      "Name",
			textKeyringSortCreated:   "Erstellt",
			textKeyringSortKeyID:     "Schlüssel-ID",
			textKeyringSelectKey:     "Wählen Sie einen Schlüssel aus",
			textKeyringNew:           "Neu",
			textKeyringImport:        "Importieren",
			textKeyringServer:        "Server",
			textKeyringRefresh:       "Aktualisieren",
			textKeyringCountFormat:   "%d Schlüssel im lokalen Schlüsselbund",
			textKeyringNoKeys:        "Keine Schlüssel",
			textKeyringNoKeysHelp:    "Erzeugen Sie einen RSA-Schlüssel oder importieren Sie ein OpenPGP-Zertifikat.",
			textKeyringGenerateKey:   "Schlüssel erzeugen",
		},
		"es": {
			textKeyringLoadError:     "No se pudieron cargar las claves: %s",
			textKeyringSearch:        "Buscar claves...",
			textKeyringFilterAll:     "Todas",
			textKeyringFilterSecret:  "Secretas",
			textKeyringFilterPublic:  "Públicas",
			textKeyringFilterInvalid: "Inválidas",
			textKeyringSortName:      "Nombre",
			textKeyringSortCreated:   "Creadas",
			textKeyringSortKeyID:     "ID de clave",
			textKeyringSelectKey:     "Selecciona una clave",
			textKeyringNew:           "Nueva",
			textKeyringImport:        "Importar",
			textKeyringServer:        "Servidor",
			textKeyringRefresh:       "Actualizar",
			textKeyringCountFormat:   "%d clave(s) en tu llavero local",
			textKeyringNoKeys:        "Sin claves",
			textKeyringNoKeysHelp:    "Genera una clave RSA o importa un certificado OpenPGP.",
			textKeyringGenerateKey:   "Generar clave",
		},
		"fr": {
			textKeyringLoadError:     "Échec du chargement des clés: %s",
			textKeyringSearch:        "Rechercher des clés...",
			textKeyringFilterAll:     "Toutes",
			textKeyringFilterSecret:  "Secrètes",
			textKeyringFilterPublic:  "Publiques",
			textKeyringFilterInvalid: "Invalides",
			textKeyringSortName:      "Nom",
			textKeyringSortCreated:   "Créées",
			textKeyringSortKeyID:     "ID de clé",
			textKeyringSelectKey:     "Sélectionnez une clé",
			textKeyringNew:           "Nouvelle",
			textKeyringImport:        "Importer",
			textKeyringServer:        "Serveur",
			textKeyringRefresh:       "Actualiser",
			textKeyringCountFormat:   "%d clé(s) dans votre trousseau local",
			textKeyringNoKeys:        "Aucune clé",
			textKeyringNoKeysHelp:    "Générez une clé RSA ou importez un certificat OpenPGP.",
			textKeyringGenerateKey:   "Générer une clé",
		},
		"zh-Hans": {
			textKeyringLoadError:     "加载密钥失败：%s",
			textKeyringSearch:        "搜索密钥...",
			textKeyringFilterAll:     "全部",
			textKeyringFilterSecret:  "私钥",
			textKeyringFilterPublic:  "公钥",
			textKeyringFilterInvalid: "无效",
			textKeyringSortName:      "名称",
			textKeyringSortCreated:   "创建时间",
			textKeyringSortKeyID:     "密钥 ID",
			textKeyringSelectKey:     "选择一个密钥",
			textKeyringNew:           "新建",
			textKeyringImport:        "导入",
			textKeyringServer:        "服务器",
			textKeyringRefresh:       "刷新",
			textKeyringCountFormat:   "本地密钥环中有 %d 个密钥",
			textKeyringNoKeys:        "没有密钥",
			textKeyringNoKeysHelp:    "生成 RSA 密钥或导入 OpenPGP 证书。",
			textKeyringGenerateKey:   "生成密钥",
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

func TestNonEnglishKeyDetailsSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textKeydetailsPublic:       "Öffentlich",
			textKeydetailsPrivate:      "Privat",
			textKeydetailsSecret:       "Geheimer Schlüssel",
			textKeydetailsProtected:    "Geschützter geheimer Schlüssel",
			textKeydetailsDelete:       "Löschen",
			textKeydetailsKeyID:        "Schlüssel-ID",
			textKeydetailsCreated:      "Erstellt",
			textKeydetailsAlgorithm:    "Algorithmus",
			textKeydetailsExpires:      "Läuft ab",
			textKeydetailsNever:        "Nie",
			textKeydetailsCopy:         "Kopieren",
			textKeydetailsCopied:       "Fingerabdruck kopiert",
			textKeydetailsCompare:      "Vergleichen",
			textKeydetailsFingerprint:  "Fingerabdruck",
			textKeydetailsPaperBackup:  "Papierbackup...",
			textKeydetailsNoIDs:        "Keine Identitäten verfügbar",
			textTrustUnknown:           "Unbekannt",
			textTrustNever:             "Niemals vertrauen",
			textTrustMarginal:          "Eingeschränktes Vertrauen",
			textTrustFull:              "Volles Vertrauen",
			textTrustUltimate:          "Ultimatives Vertrauen",
			textKeydetailsTrustSaved:   "Vertrauensstufe aktualisiert",
			textKeydetailsVerified:     "Fingerabdruck außerhalb des Kanals verifiziert",
			textKeydetailsVerifySaved:  "Verifizierungsstatus aktualisiert",
			textKeydetailsManual:       "manueller Vergleich",
			textKeydetailsLocalTrust:   "Lokales Vertrauen",
			textKeydetailsRevoked:      "Dieser Schlüssel wurde widerrufen",
			textKeydetailsExpired:      "Dieser Schlüssel ist abgelaufen",
			textKeydetailsUsable:       "Verwendbares Zertifikat",
			textKeydetailsEncryption:   "Verschlüsselung",
			textKeydetailsVerification: "Verifizierung",
			textKeydetailsStatus:       "Status",
			textKeydetailsAvailable:    "Verfügbar",
			textKeydetailsUnavailable:  "Nicht verfügbar",
			textKeydetailsSent:         "Öffentlicher Schlüssel an Server gesendet",
			textKeydetailsPublish:      "Auf Server veröffentlichen",
			textKeydetailsPublishing:   "Öffentlicher Schlüssel wird veröffentlicht...",
			textKeydetailsRefreshed:    "Schlüssel vom Server aktualisiert",
			textKeydetailsRefresh:      "Vom Server aktualisieren",
			textKeydetailsRefreshing:   "Schlüssel wird aktualisiert...",
			textKeydetailsEditExp:      "Ablauf bearbeiten...",
			textKeydetailsManageRev:    "Widerruf verwalten...",
			textKeydetailsRevoke:       "Schlüssel widerrufen...",
			textKeydetailsActions:      "Erweiterte Aktionen",
			textKeydetailsIdentities:   "Identitäten",
		},
		"es": {
			textKeydetailsPublic:       "Pública",
			textKeydetailsPrivate:      "Privada",
			textKeydetailsSecret:       "Clave secreta",
			textKeydetailsProtected:    "Clave secreta protegida",
			textKeydetailsDelete:       "Eliminar",
			textKeydetailsKeyID:        "ID de clave",
			textKeydetailsCreated:      "Creada",
			textKeydetailsAlgorithm:    "Algoritmo",
			textKeydetailsExpires:      "Vence",
			textKeydetailsNever:        "Nunca",
			textKeydetailsCopy:         "Copiar",
			textKeydetailsCopied:       "Huella digital copiada",
			textKeydetailsCompare:      "Comparar",
			textKeydetailsFingerprint:  "Huella digital",
			textKeydetailsPaperBackup:  "Copia en papel...",
			textKeydetailsNoIDs:        "No hay identidades disponibles",
			textTrustUnknown:           "Desconocida",
			textTrustNever:             "Nunca confiar",
			textTrustMarginal:          "Confianza marginal",
			textTrustFull:              "Confianza completa",
			textTrustUltimate:          "Confianza definitiva",
			textKeydetailsTrustSaved:   "Nivel de confianza actualizado",
			textKeydetailsVerified:     "Huella digital verificada fuera de banda",
			textKeydetailsVerifySaved:  "Estado de verificación actualizado",
			textKeydetailsManual:       "comparación manual",
			textKeydetailsLocalTrust:   "Confianza local",
			textKeydetailsRevoked:      "Esta clave fue revocada",
			textKeydetailsExpired:      "Esta clave ha vencido",
			textKeydetailsUsable:       "Certificado utilizable",
			textKeydetailsEncryption:   "Cifrado",
			textKeydetailsVerification: "Verificación",
			textKeydetailsStatus:       "Estado",
			textKeydetailsAvailable:    "Disponible",
			textKeydetailsUnavailable:  "No disponible",
			textKeydetailsSent:         "Clave pública enviada al servidor",
			textKeydetailsPublish:      "Publicar en servidor",
			textKeydetailsPublishing:   "Publicando clave pública...",
			textKeydetailsRefreshed:    "Clave actualizada desde el servidor",
			textKeydetailsRefresh:      "Actualizar desde servidor",
			textKeydetailsRefreshing:   "Actualizando clave...",
			textKeydetailsEditExp:      "Editar vencimiento...",
			textKeydetailsManageRev:    "Gestionar revocación...",
			textKeydetailsRevoke:       "Revocar clave...",
			textKeydetailsActions:      "Acciones avanzadas",
			textKeydetailsIdentities:   "Identidades",
		},
		"fr": {
			textKeydetailsPublic:       "Publique",
			textKeydetailsPrivate:      "Privée",
			textKeydetailsSecret:       "Clé secrète",
			textKeydetailsProtected:    "Clé secrète protégée",
			textKeydetailsDelete:       "Supprimer",
			textKeydetailsKeyID:        "ID de clé",
			textKeydetailsCreated:      "Créée",
			textKeydetailsAlgorithm:    "Algorithme",
			textKeydetailsExpires:      "Expire",
			textKeydetailsNever:        "Jamais",
			textKeydetailsCopy:         "Copier",
			textKeydetailsCopied:       "Empreinte copiée",
			textKeydetailsCompare:      "Comparer",
			textKeydetailsFingerprint:  "Empreinte",
			textKeydetailsPaperBackup:  "Sauvegarde papier...",
			textKeydetailsNoIDs:        "Aucune identité disponible",
			textTrustUnknown:           "Inconnu",
			textTrustNever:             "Ne jamais faire confiance",
			textTrustMarginal:          "Confiance marginale",
			textTrustFull:              "Confiance complète",
			textTrustUltimate:          "Confiance ultime",
			textKeydetailsTrustSaved:   "Niveau de confiance mis à jour",
			textKeydetailsVerified:     "Empreinte vérifiée hors bande",
			textKeydetailsVerifySaved:  "État de vérification mis à jour",
			textKeydetailsManual:       "comparaison manuelle",
			textKeydetailsLocalTrust:   "Confiance locale",
			textKeydetailsRevoked:      "Cette clé a été révoquée",
			textKeydetailsExpired:      "Cette clé a expiré",
			textKeydetailsUsable:       "Certificat utilisable",
			textKeydetailsEncryption:   "Chiffrement",
			textKeydetailsVerification: "Vérification",
			textKeydetailsStatus:       "État",
			textKeydetailsAvailable:    "Disponible",
			textKeydetailsUnavailable:  "Indisponible",
			textKeydetailsSent:         "Clé publique envoyée au serveur",
			textKeydetailsPublish:      "Publier sur le serveur",
			textKeydetailsPublishing:   "Publication de la clé publique...",
			textKeydetailsRefreshed:    "Clé actualisée depuis le serveur",
			textKeydetailsRefresh:      "Actualiser depuis le serveur",
			textKeydetailsRefreshing:   "Actualisation de la clé...",
			textKeydetailsEditExp:      "Modifier l'expiration...",
			textKeydetailsManageRev:    "Gérer la révocation...",
			textKeydetailsRevoke:       "Révoquer la clé...",
			textKeydetailsActions:      "Actions avancées",
			textKeydetailsIdentities:   "Identités",
		},
		"zh-Hans": {
			textKeydetailsPublic:       "公钥",
			textKeydetailsPrivate:      "私钥",
			textKeydetailsSecret:       "私钥",
			textKeydetailsProtected:    "受保护的私钥",
			textKeydetailsDelete:       "删除",
			textKeydetailsKeyID:        "密钥 ID",
			textKeydetailsCreated:      "创建时间",
			textKeydetailsAlgorithm:    "算法",
			textKeydetailsExpires:      "过期",
			textKeydetailsNever:        "永不",
			textKeydetailsCopy:         "复制",
			textKeydetailsCopied:       "指纹已复制",
			textKeydetailsCompare:      "比较",
			textKeydetailsFingerprint:  "指纹",
			textKeydetailsPaperBackup:  "纸质备份...",
			textKeydetailsNoIDs:        "没有可用身份",
			textTrustUnknown:           "未知",
			textTrustNever:             "永不信任",
			textTrustMarginal:          "边际信任",
			textTrustFull:              "完全信任",
			textTrustUltimate:          "绝对信任",
			textKeydetailsTrustSaved:   "信任级别已更新",
			textKeydetailsVerified:     "指纹已通过带外方式验证",
			textKeydetailsVerifySaved:  "验证状态已更新",
			textKeydetailsManual:       "手动比较",
			textKeydetailsLocalTrust:   "本地信任",
			textKeydetailsRevoked:      "此密钥已被吊销",
			textKeydetailsExpired:      "此密钥已过期",
			textKeydetailsUsable:       "可用证书",
			textKeydetailsEncryption:   "加密",
			textKeydetailsVerification: "验证",
			textKeydetailsStatus:       "状态",
			textKeydetailsAvailable:    "可用",
			textKeydetailsUnavailable:  "不可用",
			textKeydetailsSent:         "公钥已发送到服务器",
			textKeydetailsPublish:      "发布到服务器",
			textKeydetailsPublishing:   "正在发布公钥...",
			textKeydetailsRefreshed:    "已从服务器刷新密钥",
			textKeydetailsRefresh:      "从服务器刷新",
			textKeydetailsRefreshing:   "正在刷新密钥...",
			textKeydetailsEditExp:      "编辑过期时间...",
			textKeydetailsManageRev:    "管理吊销...",
			textKeydetailsRevoke:       "吊销密钥...",
			textKeydetailsActions:      "高级操作",
			textKeydetailsIdentities:   "身份",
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

func TestNonEnglishKeyManagementDialogsUseLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textKeyExportPublicTitle:    "Öffentlichen Schlüssel exportieren",
			textKeyExportSecretTitle:    "Geheimen Schlüssel exportieren",
			textKeyExportAction:         "Exportieren",
			textKeyExportPrivateWarning: "Die Datei enthält privates kryptografisches Material. Bewahren Sie sie an einem sicheren Ort auf.",
			textKeyExportFormatArmor:    "ASCII-Armor (.asc)",
			textKeyExportFormatBinary:   "Binäres OpenPGP (.gpg)",
			textKeyDeleteTitle:          "Schlüssel löschen",
			textKeyDeleteConfirm:        "%s aus dem lokalen Schlüsselbund löschen? Diese Aktion kann nicht rückgängig gemacht werden.",
			textKeyDeleteStatus:         "Schlüssel gelöscht",
			textExpirationTitle:         "Ablauf bearbeiten",
			textExpirationDate:          "Ablaufdatum",
			textExpirationNever:         "Nie ablaufen",
			textFingerprintTitle:        "Fingerabdruck vergleichen",
			textFingerprintPlaceholder:  "Den über einen vertrauenswürdigen Kanal erhaltenen Fingerabdruck einfügen",
			textFingerprintHelp:         "Vergleich ignoriert Leerzeichen und Groß-/Kleinschreibung.",
			textFingerprintEnter:        "Geben Sie einen Fingerabdruck ein.",
			textFingerprintExact:        "Exakte Übereinstimmung.",
			textFingerprintMismatch:     "Stimmt nicht überein. Vertrauen Sie diesem Schlüssel nicht.",
			textFingerprintLocal:        "Lokaler Fingerabdruck:",
			textFingerprintExternal:     "Externer Fingerabdruck:",
			textFingerprintShowQR:       "QR anzeigen",
			textFingerprintQRTitle:      "Fingerabdruck-QR-Code",
			textFingerprintQRHelp:       "Mit einem anderen Gerät scannen, um diesen Fingerabdruck zu prüfen.",
			textFingerprintReadAloud:    "Vorlesen",
			textFingerprintReadStarted:  "Fingerabdruck wird vorgelesen",
			textFingerprintReadInvalid:  "Fingerabdruck kann nicht vorgelesen werden",
			textFingerprintReadNoSystem: "Text-to-Speech ist auf diesem System nicht verfügbar",
		},
		"es": {
			textKeyExportPublicTitle:    "Exportar clave pública",
			textKeyExportSecretTitle:    "Exportar clave secreta",
			textKeyExportAction:         "Exportar",
			textKeyExportPrivateWarning: "El archivo contendrá material criptográfico privado. Guárdalo en una ubicación segura.",
			textKeyExportFormatArmor:    "ASCII armor (.asc)",
			textKeyExportFormatBinary:   "OpenPGP binario (.gpg)",
			textKeyDeleteTitle:          "Eliminar clave",
			textKeyDeleteConfirm:        "¿Eliminar %s del llavero local? Esta acción no se puede deshacer.",
			textKeyDeleteStatus:         "Clave eliminada",
			textExpirationTitle:         "Editar vencimiento",
			textExpirationDate:          "Fecha de vencimiento",
			textExpirationNever:         "Nunca vencer",
			textFingerprintTitle:        "Comparar huella digital",
			textFingerprintPlaceholder:  "Pega la huella digital recibida por un canal confiable",
			textFingerprintHelp:         "La comparación ignora espacios y mayúsculas/minúsculas.",
			textFingerprintEnter:        "Ingresa una huella digital.",
			textFingerprintExact:        "Coincidencia exacta.",
			textFingerprintMismatch:     "No coincide. No confíes en esta clave.",
			textFingerprintLocal:        "Huella local:",
			textFingerprintExternal:     "Huella externa:",
			textFingerprintShowQR:       "Mostrar QR",
			textFingerprintQRTitle:      "Código QR de huella digital",
			textFingerprintQRHelp:       "Escanea con otro dispositivo para verificar esta huella digital.",
			textFingerprintReadAloud:    "Leer en voz alta",
			textFingerprintReadStarted:  "Leyendo huella digital en voz alta",
			textFingerprintReadInvalid:  "La huella digital no se puede leer en voz alta",
			textFingerprintReadNoSystem: "La conversión de texto a voz no está disponible en este sistema",
		},
		"fr": {
			textKeyExportPublicTitle:    "Exporter la clé publique",
			textKeyExportSecretTitle:    "Exporter la clé secrète",
			textKeyExportAction:         "Exporter",
			textKeyExportPrivateWarning: "Le fichier contiendra du matériel cryptographique privé. Stockez-le dans un emplacement sûr.",
			textKeyExportFormatArmor:    "Armure ASCII (.asc)",
			textKeyExportFormatBinary:   "OpenPGP binaire (.gpg)",
			textKeyDeleteTitle:          "Supprimer la clé",
			textKeyDeleteConfirm:        "Supprimer %s du trousseau local ? Cette action est irréversible.",
			textKeyDeleteStatus:         "Clé supprimée",
			textExpirationTitle:         "Modifier l'expiration",
			textExpirationDate:          "Date d'expiration",
			textExpirationNever:         "Ne jamais expirer",
			textFingerprintTitle:        "Comparer l'empreinte",
			textFingerprintPlaceholder:  "Collez l'empreinte reçue par un canal de confiance",
			textFingerprintHelp:         "La comparaison ignore les espaces et la casse.",
			textFingerprintEnter:        "Saisissez une empreinte.",
			textFingerprintExact:        "Correspondance exacte.",
			textFingerprintMismatch:     "Ne correspond pas. Ne faites pas confiance à cette clé.",
			textFingerprintLocal:        "Empreinte locale:",
			textFingerprintExternal:     "Empreinte externe:",
			textFingerprintShowQR:       "Afficher le QR",
			textFingerprintQRTitle:      "Code QR de l'empreinte",
			textFingerprintQRHelp:       "Scannez avec un autre appareil pour vérifier cette empreinte.",
			textFingerprintReadAloud:    "Lire à voix haute",
			textFingerprintReadStarted:  "Lecture de l'empreinte à voix haute",
			textFingerprintReadInvalid:  "L'empreinte ne peut pas être lue à voix haute",
			textFingerprintReadNoSystem: "La synthèse vocale n'est pas disponible sur ce système",
		},
		"zh-Hans": {
			textKeyExportPublicTitle:    "导出公钥",
			textKeyExportSecretTitle:    "导出私钥",
			textKeyExportAction:         "导出",
			textKeyExportPrivateWarning: "该文件将包含私有加密材料。请将其存放在安全位置。",
			textKeyExportFormatArmor:    "ASCII 装甲 (.asc)",
			textKeyExportFormatBinary:   "二进制 OpenPGP (.gpg)",
			textKeyDeleteTitle:          "删除密钥",
			textKeyDeleteConfirm:        "从本地密钥环中删除 %s？此操作无法撤销。",
			textKeyDeleteStatus:         "密钥已删除",
			textExpirationTitle:         "编辑过期时间",
			textExpirationDate:          "过期日期",
			textExpirationNever:         "永不过期",
			textFingerprintTitle:        "比较指纹",
			textFingerprintPlaceholder:  "粘贴通过可信渠道收到的指纹",
			textFingerprintHelp:         "比较会忽略空格和大小写。",
			textFingerprintEnter:        "请输入指纹。",
			textFingerprintExact:        "完全匹配。",
			textFingerprintMismatch:     "不匹配。不要信任此密钥。",
			textFingerprintLocal:        "本地指纹：",
			textFingerprintExternal:     "外部指纹：",
			textFingerprintShowQR:       "显示二维码",
			textFingerprintQRTitle:      "指纹二维码",
			textFingerprintQRHelp:       "用另一台设备扫描以验证此指纹。",
			textFingerprintReadAloud:    "朗读",
			textFingerprintReadStarted:  "正在朗读指纹",
			textFingerprintReadInvalid:  "无法朗读指纹",
			textFingerprintReadNoSystem: "此系统不支持文本转语音",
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

func TestNonEnglishRevocationSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textRevocationReasonNone:    "Kein Grund",
			textRevocationReasonSuper:   "Ersetzt",
			textRevocationReasonComp:    "Kompromittiert",
			textRevocationReasonRetired: "Außer Dienst",
			textRevocationReason:        "Grund",
			textRevocationDescription:   "Beschreibung",
			textRevocationPassphrase:    "Passphrase",
			textRevocationOptional:      "Optionaler Grund",
			textRevocationWarning:       "Der Widerruf wird in den lokalen Schlüssel eingebettet und mit dem Zertifikat exportiert.",
			textRevocationTitle:         "Schlüssel widerrufen",
			textRevocationAction:        "Widerrufen",
			textRevocationRunning:       "Schlüssel wird widerrufen...",
			textRevocationStatus:        "Schlüssel wurde widerrufen",
			textRevocationManageTitle:   "Widerruf verwalten",
			textRevocationGenerateCert:  "Zertifikat erzeugen",
			textRevocationApplyCert:     "Zertifikat anwenden",
		},
		"es": {
			textRevocationReasonNone:    "Sin motivo",
			textRevocationReasonSuper:   "Reemplazada",
			textRevocationReasonComp:    "Comprometida",
			textRevocationReasonRetired: "Retirada",
			textRevocationReason:        "Motivo",
			textRevocationDescription:   "Descripción",
			textRevocationPassphrase:    "Contraseña",
			textRevocationOptional:      "Motivo opcional",
			textRevocationWarning:       "La revocación se incrustará en la clave local y se exportará con el certificado.",
			textRevocationTitle:         "Revocar clave",
			textRevocationAction:        "Revocar",
			textRevocationRunning:       "Revocando clave...",
			textRevocationStatus:        "Clave revocada",
			textRevocationManageTitle:   "Gestionar revocación",
			textRevocationGenerateCert:  "Generar certificado",
			textRevocationApplyCert:     "Aplicar certificado",
		},
		"fr": {
			textRevocationReasonNone:    "Aucun motif",
			textRevocationReasonSuper:   "Remplacée",
			textRevocationReasonComp:    "Compromise",
			textRevocationReasonRetired: "Retirée",
			textRevocationReason:        "Motif",
			textRevocationDescription:   "Description",
			textRevocationPassphrase:    "Phrase secrète",
			textRevocationOptional:      "Motif facultatif",
			textRevocationWarning:       "La révocation sera intégrée dans la clé locale et exportée avec le certificat.",
			textRevocationTitle:         "Révoquer la clé",
			textRevocationAction:        "Révoquer",
			textRevocationRunning:       "Révocation de la clé...",
			textRevocationStatus:        "Clé révoquée",
			textRevocationManageTitle:   "Gérer la révocation",
			textRevocationGenerateCert:  "Générer un certificat",
			textRevocationApplyCert:     "Appliquer un certificat",
		},
		"zh-Hans": {
			textRevocationReasonNone:    "无原因",
			textRevocationReasonSuper:   "已替换",
			textRevocationReasonComp:    "已泄露",
			textRevocationReasonRetired: "已停用",
			textRevocationReason:        "原因",
			textRevocationDescription:   "描述",
			textRevocationPassphrase:    "密码短语",
			textRevocationOptional:      "可选原因",
			textRevocationWarning:       "吊销将嵌入本地密钥，并随证书一起导出。",
			textRevocationTitle:         "吊销密钥",
			textRevocationAction:        "吊销",
			textRevocationRunning:       "正在吊销密钥...",
			textRevocationStatus:        "密钥已吊销",
			textRevocationManageTitle:   "管理吊销",
			textRevocationGenerateCert:  "生成证书",
			textRevocationApplyCert:     "应用证书",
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

func TestNonEnglishSharedChromeUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textAppTitle:                "PGP Client",
			textStatusFailed:            "Fehlgeschlagen: %s",
			textStatusCanceled:          "Abgebrochen",
			textStatusLockedManual:      "Sensible Sitzung gesperrt",
			textStatusLockedBackground:  "Sensible Sitzung gesperrt, nachdem die App in den Hintergrund gewechselt ist",
			textStatusLockedSystem:      "Sensible Sitzung nach Systemruhezustand oder Sitzungswechsel gesperrt",
			textStatusInvalidFile:       "Ungültige Datei: %s",
			textStatusImportingKey:      "Schlüssel wird importiert...",
			textStatusKeyImportedFrom:   "Schlüssel importiert von %s",
			textStatusSignatureReceived: "Signatur empfangen: %s",
			textStatusFileReceived:      "Datei empfangen: %s",
			textFilePickerChoose:        "Auswählen...",
			textPassphraseRemember:      "Im Systemtresor speichern",
			textPassphraseUnlockLabel:   "%s entsperren",
			textAboutTitle:              "Über",
			textAboutClose:              "Schließen",
			textAboutBody: `# PGP Client

Plattformübergreifender OpenPGP-Client in Go/Fyne.

- RSA-2048/3072/4096-Schlüssel
- Verschlüsselung, Entschlüsselung, Signatur und Prüfung
- System-Anmeldedatentresor und Sitzungscache
- Backup mit Argon2id + AES-256-GCM
- HKP/HKPS-Server

Unabhängige Implementierung, inspiriert von der visuellen Organisation von MacPGP.`,
			textSettingsSaved: "Einstellungen gespeichert",
		},
		"es": {
			textAppTitle:                "PGP Client",
			textStatusFailed:            "Falló: %s",
			textStatusCanceled:          "Cancelado",
			textStatusLockedManual:      "Sesión sensible bloqueada",
			textStatusLockedBackground:  "Sesión sensible bloqueada después de pasar la aplicación a segundo plano",
			textStatusLockedSystem:      "Sesión sensible bloqueada después de suspensión del sistema o cambio de sesión",
			textStatusInvalidFile:       "Archivo inválido: %s",
			textStatusImportingKey:      "Importando clave...",
			textStatusKeyImportedFrom:   "Clave importada de %s",
			textStatusSignatureReceived: "Firma recibida: %s",
			textStatusFileReceived:      "Archivo recibido: %s",
			textFilePickerChoose:        "Elegir...",
			textPassphraseRemember:      "Guardar en el almacén del sistema",
			textPassphraseUnlockLabel:   "Desbloquear %s",
			textAboutTitle:              "Acerca de",
			textAboutClose:              "Cerrar",
			textAboutBody: `# PGP Client

Cliente OpenPGP multiplataforma en Go/Fyne.

- Claves RSA 2048/3072/4096
- Cifrado, descifrado, firma y verificación
- Almacén de credenciales del sistema y caché de sesión
- Copia de seguridad Argon2id + AES-256-GCM
- Servidores HKP/HKPS

Implementación independiente inspirada en la organización visual de MacPGP.`,
			textSettingsSaved: "Preferencias guardadas",
		},
		"fr": {
			textAppTitle:                "PGP Client",
			textStatusFailed:            "Échec: %s",
			textStatusCanceled:          "Annulé",
			textStatusLockedManual:      "Session sensible verrouillée",
			textStatusLockedBackground:  "Session sensible verrouillée après passage de l'application en arrière-plan",
			textStatusLockedSystem:      "Session sensible verrouillée après veille du système ou changement de session",
			textStatusInvalidFile:       "Fichier invalide: %s",
			textStatusImportingKey:      "Importation de la clé...",
			textStatusKeyImportedFrom:   "Clé importée depuis %s",
			textStatusSignatureReceived: "Signature reçue: %s",
			textStatusFileReceived:      "Fichier reçu: %s",
			textFilePickerChoose:        "Choisir...",
			textPassphraseRemember:      "Enregistrer dans le coffre système",
			textPassphraseUnlockLabel:   "Déverrouiller %s",
			textAboutTitle:              "À propos",
			textAboutClose:              "Fermer",
			textAboutBody: `# PGP Client

Client OpenPGP multiplateforme en Go/Fyne.

- Clés RSA 2048/3072/4096
- Chiffrement, déchiffrement, signature et vérification
- Coffre d'identifiants système et cache de session
- Sauvegarde Argon2id + AES-256-GCM
- Serveurs HKP/HKPS

Implémentation indépendante inspirée de l'organisation visuelle de MacPGP.`,
			textSettingsSaved: "Préférences enregistrées",
		},
		"zh-Hans": {
			textAppTitle:                "PGP Client",
			textStatusFailed:            "失败：%s",
			textStatusCanceled:          "已取消",
			textStatusLockedManual:      "敏感会话已锁定",
			textStatusLockedBackground:  "应用进入后台后已锁定敏感会话",
			textStatusLockedSystem:      "系统睡眠或会话切换后已锁定敏感会话",
			textStatusInvalidFile:       "无效文件：%s",
			textStatusImportingKey:      "正在导入密钥...",
			textStatusKeyImportedFrom:   "密钥已从 %s 导入",
			textStatusSignatureReceived: "收到签名：%s",
			textStatusFileReceived:      "收到文件：%s",
			textFilePickerChoose:        "选择...",
			textPassphraseRemember:      "存储在系统保险库",
			textPassphraseUnlockLabel:   "解锁 %s",
			textAboutTitle:              "关于",
			textAboutClose:              "关闭",
			textAboutBody: `# PGP Client

使用 Go/Fyne 构建的跨平台 OpenPGP 客户端。

- RSA 2048/3072/4096 密钥
- 加密、解密、签名和验证
- 系统凭据保险库和会话缓存
- Argon2id + AES-256-GCM 备份
- HKP/HKPS 服务器

受 MacPGP 视觉组织启发的独立实现。`,
			textSettingsSaved: "偏好设置已保存",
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

func TestNonEnglishEncryptSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textEncryptSubtitle:         "Schützen Sie eine Nachricht oder Datei für einen oder mehrere Empfänger",
			textRecipientsNoKeys:        "Keine für Verschlüsselung geeigneten Schlüssel",
			textRecipientsImportFirst:   "Importieren Sie den öffentlichen Schlüssel des Empfängers oder verwenden Sie Passwortverschlüsselung.",
			textOperationNoSignature:    "Keine Signatur",
			textOperationFile:           "Datei",
			textOperationDestination:    "Ziel",
			textEncryptPasswordMode:     "Mit Passwort statt Schlüsseln verschlüsseln",
			textEncryptMessagePassword:  "Nachrichtenpasswort",
			textEncryptTextArmor:        "ASCII-Armor (für Text erforderlich)",
			textEncryptCompress:         "Vor dem Verschlüsseln komprimieren",
			textEncryptPlaintext:        "Klartextnachricht",
			textEncryptOutput:           "Die verschlüsselte Nachricht erscheint hier",
			textEncryptButton:           "Verschlüsseln",
			textEncryptRunning:          "Wird verschlüsselt...",
			textEncryptDone:             "Nachricht verschlüsselt",
			textEncryptSignWith:         "Signieren mit",
			textEncryptFileArmor:        "ASCII-Armor",
			textEncryptFileCompress:     "Komprimieren",
			textEncryptFilePasswordMode: "Passwort statt Empfänger verwenden",
			textEncryptFileButton:       "Datei verschlüsseln",
			textEncryptFileRunning:      "Datei wird verschlüsselt...",
			textEncryptFileDone:         "Datei verschlüsselt: ",
		},
		"es": {
			textEncryptSubtitle:         "Protege un mensaje o archivo para uno o más destinatarios",
			textRecipientsNoKeys:        "No hay claves adecuadas para cifrar",
			textRecipientsImportFirst:   "Importa la clave pública del destinatario o usa cifrado con contraseña.",
			textOperationNoSignature:    "Sin firma",
			textOperationFile:           "Archivo",
			textOperationDestination:    "Destino",
			textEncryptPasswordMode:     "Cifrar con contraseña en lugar de claves",
			textEncryptMessagePassword:  "Contraseña del mensaje",
			textEncryptTextArmor:        "ASCII armor (obligatorio para texto)",
			textEncryptCompress:         "Comprimir antes de cifrar",
			textEncryptPlaintext:        "Mensaje en claro",
			textEncryptOutput:           "El mensaje cifrado aparecerá aquí",
			textEncryptButton:           "Cifrar",
			textEncryptRunning:          "Cifrando...",
			textEncryptDone:             "Mensaje cifrado",
			textEncryptSignWith:         "Firmar con",
			textEncryptFileArmor:        "ASCII armor",
			textEncryptFileCompress:     "Comprimir",
			textEncryptFilePasswordMode: "Usar contraseña en lugar de destinatarios",
			textEncryptFileButton:       "Cifrar archivo",
			textEncryptFileRunning:      "Cifrando archivo...",
			textEncryptFileDone:         "Archivo cifrado: ",
		},
		"fr": {
			textEncryptSubtitle:         "Protéger un message ou un fichier pour un ou plusieurs destinataires",
			textRecipientsNoKeys:        "Aucune clé adaptée au chiffrement",
			textRecipientsImportFirst:   "Importez la clé publique du destinataire ou utilisez le chiffrement par mot de passe.",
			textOperationNoSignature:    "Aucune signature",
			textOperationFile:           "Fichier",
			textOperationDestination:    "Destination",
			textEncryptPasswordMode:     "Chiffrer avec un mot de passe au lieu de clés",
			textEncryptMessagePassword:  "Mot de passe du message",
			textEncryptTextArmor:        "Armure ASCII (requise pour le texte)",
			textEncryptCompress:         "Compresser avant le chiffrement",
			textEncryptPlaintext:        "Message en clair",
			textEncryptOutput:           "Le message chiffré apparaîtra ici",
			textEncryptButton:           "Chiffrer",
			textEncryptRunning:          "Chiffrement...",
			textEncryptDone:             "Message chiffré",
			textEncryptSignWith:         "Signer avec",
			textEncryptFileArmor:        "Armure ASCII",
			textEncryptFileCompress:     "Compresser",
			textEncryptFilePasswordMode: "Utiliser un mot de passe au lieu de destinataires",
			textEncryptFileButton:       "Chiffrer le fichier",
			textEncryptFileRunning:      "Chiffrement du fichier...",
			textEncryptFileDone:         "Fichier chiffré: ",
		},
		"zh-Hans": {
			textEncryptSubtitle:         "为一个或多个收件人保护消息或文件",
			textRecipientsNoKeys:        "没有适合加密的密钥",
			textRecipientsImportFirst:   "导入收件人的公钥或使用密码加密。",
			textOperationNoSignature:    "无签名",
			textOperationFile:           "文件",
			textOperationDestination:    "目标",
			textEncryptPasswordMode:     "使用密码而不是密钥加密",
			textEncryptMessagePassword:  "消息密码",
			textEncryptTextArmor:        "ASCII 装甲（文本必需）",
			textEncryptCompress:         "加密前压缩",
			textEncryptPlaintext:        "明文消息",
			textEncryptOutput:           "加密后的消息将显示在这里",
			textEncryptButton:           "加密",
			textEncryptRunning:          "正在加密...",
			textEncryptDone:             "消息已加密",
			textEncryptSignWith:         "签名者",
			textEncryptFileArmor:        "ASCII 装甲",
			textEncryptFileCompress:     "压缩",
			textEncryptFilePasswordMode: "使用密码而不是收件人",
			textEncryptFileButton:       "加密文件",
			textEncryptFileRunning:      "正在加密文件...",
			textEncryptFileDone:         "文件已加密：",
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

func TestNonEnglishDecryptSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textDecryptSubtitle:         "Stellen Sie Klartext aus einer verschlüsselten Nachricht oder Datei wieder her",
			textDecryptPGPMessage:       "Verschlüsselte Nachricht",
			textDecryptInputHelp:        "ASCII-armored PGP-Nachricht einfügen",
			textDecryptPassword:         "Symmetrisches Passwort (optional)",
			textDecryptPasswordHelp:     "Symmetrisches Passwort, falls zutreffend",
			textDecryptOutput:           "Der entschlüsselte Text erscheint hier",
			textDecryptButton:           "Entschlüsseln",
			textDecryptRunning:          "Wird entschlüsselt...",
			textDecryptDone:             "Nachricht entschlüsselt",
			textDecryptNoSignature:      "Nachricht hat keine eingebettete Signatur",
			textDecryptFilePGP:          "PGP-Datei",
			textDecryptFilePassword:     "Symmetrisches Passwort",
			textDecryptFilePasswordHelp: "Nur für passwortverschlüsselte Nachrichten",
			textDecryptFileVerifyHint:   "Die Signatur wird geprüft, wenn vorhanden.",
			textDecryptFileButton:       "Datei entschlüsseln",
			textDecryptFileRunning:      "Datei wird entschlüsselt...",
			textDecryptFileDone:         "Datei entschlüsselt: ",
			textOperationNoVerification: "Keine Prüfung durchgeführt",
		},
		"es": {
			textDecryptSubtitle:         "Recupera texto claro de un mensaje o archivo cifrado",
			textDecryptPGPMessage:       "Mensaje cifrado",
			textDecryptInputHelp:        "Pega un mensaje PGP con ASCII armor",
			textDecryptPassword:         "Contraseña simétrica (opcional)",
			textDecryptPasswordHelp:     "Contraseña simétrica, si corresponde",
			textDecryptOutput:           "El texto descifrado aparecerá aquí",
			textDecryptButton:           "Descifrar",
			textDecryptRunning:          "Descifrando...",
			textDecryptDone:             "Mensaje descifrado",
			textDecryptNoSignature:      "El mensaje no tiene firma incrustada",
			textDecryptFilePGP:          "Archivo PGP",
			textDecryptFilePassword:     "Contraseña simétrica",
			textDecryptFilePasswordHelp: "Solo para mensajes cifrados con contraseña",
			textDecryptFileVerifyHint:   "La firma se verificará cuando esté presente.",
			textDecryptFileButton:       "Descifrar archivo",
			textDecryptFileRunning:      "Descifrando archivo...",
			textDecryptFileDone:         "Archivo descifrado: ",
			textOperationNoVerification: "No se realizó verificación",
		},
		"fr": {
			textDecryptSubtitle:         "Récupérer le texte en clair d'un message ou fichier chiffré",
			textDecryptPGPMessage:       "Message chiffré",
			textDecryptInputHelp:        "Collez un message PGP en armure ASCII",
			textDecryptPassword:         "Mot de passe symétrique (facultatif)",
			textDecryptPasswordHelp:     "Mot de passe symétrique, le cas échéant",
			textDecryptOutput:           "Le texte déchiffré apparaîtra ici",
			textDecryptButton:           "Déchiffrer",
			textDecryptRunning:          "Déchiffrement...",
			textDecryptDone:             "Message déchiffré",
			textDecryptNoSignature:      "Le message n'a pas de signature intégrée",
			textDecryptFilePGP:          "Fichier PGP",
			textDecryptFilePassword:     "Mot de passe symétrique",
			textDecryptFilePasswordHelp: "Uniquement pour les messages chiffrés par mot de passe",
			textDecryptFileVerifyHint:   "La signature sera vérifiée si elle est présente.",
			textDecryptFileButton:       "Déchiffrer le fichier",
			textDecryptFileRunning:      "Déchiffrement du fichier...",
			textDecryptFileDone:         "Fichier déchiffré: ",
			textOperationNoVerification: "Aucune vérification effectuée",
		},
		"zh-Hans": {
			textDecryptSubtitle:         "从加密消息或文件恢复明文",
			textDecryptPGPMessage:       "加密消息",
			textDecryptInputHelp:        "粘贴 ASCII 装甲的 PGP 消息",
			textDecryptPassword:         "对称密码（可选）",
			textDecryptPasswordHelp:     "对称密码（如适用）",
			textDecryptOutput:           "解密后的文本将显示在这里",
			textDecryptButton:           "解密",
			textDecryptRunning:          "正在解密...",
			textDecryptDone:             "消息已解密",
			textDecryptNoSignature:      "消息没有嵌入签名",
			textDecryptFilePGP:          "PGP 文件",
			textDecryptFilePassword:     "对称密码",
			textDecryptFilePasswordHelp: "仅用于密码加密的消息",
			textDecryptFileVerifyHint:   "如果存在签名，将进行验证。",
			textDecryptFileButton:       "解密文件",
			textDecryptFileRunning:      "正在解密文件...",
			textDecryptFileDone:         "文件已解密：",
			textOperationNoVerification: "未执行验证",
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

func TestNonEnglishSignSurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textSignSubtitle:       "Fügen Sie eine kryptografische Signatur hinzu, um die Urheberschaft zu belegen",
			textSignatureDetached:  "Abgetrennte Signatur",
			textSignatureInline:    "Signierte Nachricht",
			textSignatureCleartext: "Klartextsignatur",
			textSignSecretKey:      "Signierschlüssel",
			textSignContent:        "Inhalt",
			textSignSignature:      "Signatur",
			textSignInputHelp:      "Text oder Nachricht zum Signieren",
			textSignOutputHelp:     "Die Signatur erscheint hier",
			textSignButton:         "Signieren",
			textSignRunning:        "Wird signiert...",
			textSignDone:           "Signatur erstellt",
			textSignFileArmor:      "ASCII-Armor",
			textSignFileButton:     "Datei signieren",
			textSignFileRunning:    "Datei wird signiert...",
			textSignFileDone:       "Datei signiert: ",
		},
		"es": {
			textSignSubtitle:       "Adjunta una firma criptográfica para probar autoría",
			textSignatureDetached:  "Firma separada",
			textSignatureInline:    "Mensaje firmado",
			textSignatureCleartext: "Firma en texto claro",
			textSignSecretKey:      "Clave de firma",
			textSignContent:        "Contenido",
			textSignSignature:      "Firma",
			textSignInputHelp:      "Texto o mensaje para firmar",
			textSignOutputHelp:     "La firma aparecerá aquí",
			textSignButton:         "Firmar",
			textSignRunning:        "Firmando...",
			textSignDone:           "Firma creada",
			textSignFileArmor:      "ASCII armor",
			textSignFileButton:     "Firmar archivo",
			textSignFileRunning:    "Firmando archivo...",
			textSignFileDone:       "Archivo firmado: ",
		},
		"fr": {
			textSignSubtitle:       "Ajouter une signature cryptographique pour prouver l'origine",
			textSignatureDetached:  "Signature détachée",
			textSignatureInline:    "Message signé",
			textSignatureCleartext: "Signature en clair",
			textSignSecretKey:      "Clé de signature",
			textSignContent:        "Contenu",
			textSignSignature:      "Signature",
			textSignInputHelp:      "Texte ou message à signer",
			textSignOutputHelp:     "La signature apparaîtra ici",
			textSignButton:         "Signer",
			textSignRunning:        "Signature...",
			textSignDone:           "Signature créée",
			textSignFileArmor:      "Armure ASCII",
			textSignFileButton:     "Signer le fichier",
			textSignFileRunning:    "Signature du fichier...",
			textSignFileDone:       "Fichier signé: ",
		},
		"zh-Hans": {
			textSignSubtitle:       "附加加密签名以证明作者身份",
			textSignatureDetached:  "分离签名",
			textSignatureInline:    "已签名消息",
			textSignatureCleartext: "明文签名",
			textSignSecretKey:      "签名密钥",
			textSignContent:        "内容",
			textSignSignature:      "签名",
			textSignInputHelp:      "要签名的文本或消息",
			textSignOutputHelp:     "签名将显示在这里",
			textSignButton:         "签名",
			textSignRunning:        "正在签名...",
			textSignDone:           "签名已创建",
			textSignFileArmor:      "ASCII 装甲",
			textSignFileButton:     "签名文件",
			textSignFileRunning:    "正在签名文件...",
			textSignFileDone:       "文件已签名：",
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

func TestNonEnglishVerifySurfaceUsesLocalizedCatalogs(t *testing.T) {
	expectations := map[string]map[string]string{
		"de": {
			textVerifySubtitle:          "Bestätigen Sie Authentizität und Integrität einer Signatur",
			textVerifyOriginalMessage:   "Originalnachricht",
			textVerifyDataHelp:          "Originaldaten (für abgetrennte Signaturen erforderlich)",
			textVerifySignatureSection:  "Signatur oder signierte Nachricht",
			textVerifySignatureHelp:     "Abgetrennte Signatur oder signierte Nachricht einfügen",
			textVerifyRecoveredOutput:   "Aus einer Inline-/Klartextsignatur wiederhergestellter Inhalt",
			textVerifyButton:            "Prüfen",
			textVerifyRunning:           "Signatur wird geprüft...",
			textVerifyInvalid:           "Ungültige oder nicht prüfbare Signatur",
			textVerifyInvalidMissingKey: "ungültige Signatur oder fehlender öffentlicher Schlüssel",
			textVerifyFileOriginalData:  "Originaldaten",
			textVerifyFileSignature:     "Signatur/Nachricht",
			textVerifyFileOutput:        "Geprüfte Ausgabe (inline)",
			textVerifyFileButton:        "Datei prüfen",
			textVerifyFileRunning:       "Dateisignatur wird geprüft...",
			textVerifyFileValidOutput:   "Gültige Signatur: ",
			textVerifyFileInvalid:       "Signatur nicht geprüft",
		},
		"es": {
			textVerifySubtitle:          "Confirma la autenticidad e integridad de una firma",
			textVerifyOriginalMessage:   "Mensaje original",
			textVerifyDataHelp:          "Datos originales (obligatorios para firmas separadas)",
			textVerifySignatureSection:  "Firma o mensaje firmado",
			textVerifySignatureHelp:     "Pega la firma separada o el mensaje firmado",
			textVerifyRecoveredOutput:   "Contenido recuperado de una firma inline/en texto claro",
			textVerifyButton:            "Verificar",
			textVerifyRunning:           "Verificando firma...",
			textVerifyInvalid:           "Firma inválida o no verificable",
			textVerifyInvalidMissingKey: "firma inválida o clave pública faltante",
			textVerifyFileOriginalData:  "Datos originales",
			textVerifyFileSignature:     "Firma/mensaje",
			textVerifyFileOutput:        "Salida verificada (inline)",
			textVerifyFileButton:        "Verificar archivo",
			textVerifyFileRunning:       "Verificando archivo...",
			textVerifyFileValidOutput:   "Firma válida: ",
			textVerifyFileInvalid:       "Firma no validada",
		},
		"fr": {
			textVerifySubtitle:          "Confirmer l'authenticité et l'intégrité d'une signature",
			textVerifyOriginalMessage:   "Message original",
			textVerifyDataHelp:          "Données originales (requises pour les signatures détachées)",
			textVerifySignatureSection:  "Signature ou message signé",
			textVerifySignatureHelp:     "Collez la signature détachée ou le message signé",
			textVerifyRecoveredOutput:   "Contenu récupéré d'une signature inline/en clair",
			textVerifyButton:            "Vérifier",
			textVerifyRunning:           "Vérification de la signature...",
			textVerifyInvalid:           "Signature invalide ou invérifiable",
			textVerifyInvalidMissingKey: "signature invalide ou clé publique manquante",
			textVerifyFileOriginalData:  "Données originales",
			textVerifyFileSignature:     "Signature/message",
			textVerifyFileOutput:        "Sortie vérifiée (inline)",
			textVerifyFileButton:        "Vérifier le fichier",
			textVerifyFileRunning:       "Vérification du fichier...",
			textVerifyFileValidOutput:   "Signature valide: ",
			textVerifyFileInvalid:       "Signature non validée",
		},
		"zh-Hans": {
			textVerifySubtitle:          "确认签名的真实性和完整性",
			textVerifyOriginalMessage:   "原始消息",
			textVerifyDataHelp:          "原始数据（分离签名必需）",
			textVerifySignatureSection:  "签名或已签名消息",
			textVerifySignatureHelp:     "粘贴分离签名或已签名消息",
			textVerifyRecoveredOutput:   "从内联/明文签名恢复的内容",
			textVerifyButton:            "验证",
			textVerifyRunning:           "正在验证签名...",
			textVerifyInvalid:           "签名无效或无法验证",
			textVerifyInvalidMissingKey: "签名无效或缺少公钥",
			textVerifyFileOriginalData:  "原始数据",
			textVerifyFileSignature:     "签名/消息",
			textVerifyFileOutput:        "已验证输出（内联）",
			textVerifyFileButton:        "验证文件",
			textVerifyFileRunning:       "正在验证文件...",
			textVerifyFileValidOutput:   "有效签名：",
			textVerifyFileInvalid:       "签名未验证",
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
