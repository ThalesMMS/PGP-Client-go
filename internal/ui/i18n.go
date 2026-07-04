package ui

import "strings"

const (
	textAppTitle         = "app.title"
	textAppSubtitle      = "app.subtitle"
	textSidebarKeys      = "sidebar.keys"
	textSidebarActions   = "sidebar.actions"
	textNavKeyring       = "nav.keyring"
	textNavEncrypt       = "nav.encrypt"
	textNavDecrypt       = "nav.decrypt"
	textNavSign          = "nav.sign"
	textNavVerify        = "nav.verify"
	textPreferences      = "nav.preferences"
	textLockNow          = "nav.lock_now"
	textMenuFile         = "menu.file"
	textMenuKeys         = "menu.keys"
	textMenuHelp         = "menu.help"
	textMenuNewKey       = "menu.new_key"
	textMenuImportKey    = "menu.import_key"
	textMenuBackup       = "menu.backup"
	textMenuRestore      = "menu.restore"
	textMenuQuit         = "menu.quit"
	textMenuSearch       = "menu.search_server"
	textMenuLock         = "menu.lock_session"
	textMenuAbout        = "menu.about"
	textSettingsTitle    = "settings.title"
	textSettingsSave     = "settings.save"
	textSettingsCancel   = "settings.cancel"
	textSettingsSaved    = "settings.saved"
	textSettingsGeneral  = "settings.general"
	textSettingsLanguage = "settings.language"
)

var englishText = map[string]string{
	textAppTitle:         "PGP Client",
	textAppSubtitle:      "OpenPGP toolkit",
	textSidebarKeys:      "KEYS",
	textSidebarActions:   "OPERATIONS",
	textNavKeyring:       "Keyring",
	textNavEncrypt:       "Encrypt",
	textNavDecrypt:       "Decrypt",
	textNavSign:          "Sign",
	textNavVerify:        "Verify",
	textPreferences:      "Preferences",
	textLockNow:          "Lock now",
	textMenuFile:         "File",
	textMenuKeys:         "Keys",
	textMenuHelp:         "Help",
	textMenuNewKey:       "Generate new key...",
	textMenuImportKey:    "Import key...",
	textMenuBackup:       "Create encrypted backup...",
	textMenuRestore:      "Restore backup...",
	textMenuQuit:         "Quit",
	textMenuSearch:       "Search server...",
	textMenuLock:         "Lock session",
	textMenuAbout:        "About PGP Client",
	textSettingsTitle:    "Preferences",
	textSettingsSave:     "Save",
	textSettingsCancel:   "Cancel",
	textSettingsSaved:    "Preferences saved",
	textSettingsGeneral:  "General",
	textSettingsLanguage: "Language",
}

var portugueseText = map[string]string{
	textAppTitle:         "PGP Client",
	textAppSubtitle:      "Ferramentas OpenPGP",
	textSidebarKeys:      "CHAVES",
	textSidebarActions:   "OPERAÇÕES",
	textNavKeyring:       "Chaves",
	textNavEncrypt:       "Criptografar",
	textNavDecrypt:       "Descriptografar",
	textNavSign:          "Assinar",
	textNavVerify:        "Verificar",
	textPreferences:      "Preferências",
	textLockNow:          "Bloquear agora",
	textMenuFile:         "Arquivo",
	textMenuKeys:         "Chaves",
	textMenuHelp:         "Ajuda",
	textMenuNewKey:       "Gerar nova chave...",
	textMenuImportKey:    "Importar chave...",
	textMenuBackup:       "Criar backup criptografado...",
	textMenuRestore:      "Restaurar backup...",
	textMenuQuit:         "Sair",
	textMenuSearch:       "Buscar no servidor...",
	textMenuLock:         "Bloquear sessão",
	textMenuAbout:        "Sobre o PGP Client",
	textSettingsTitle:    "Preferências",
	textSettingsSave:     "Salvar",
	textSettingsCancel:   "Cancelar",
	textSettingsSaved:    "Preferências salvas",
	textSettingsGeneral:  "Geral",
	textSettingsLanguage: "Idioma",
}

func localize(language, key string) string {
	catalog := englishText
	if strings.HasPrefix(strings.ToLower(language), "pt") {
		catalog = portugueseText
	}
	if value, ok := catalog[key]; ok {
		return value
	}
	if value, ok := englishText[key]; ok {
		return value
	}
	return key
}

func localizationCatalogs() map[string]map[string]string {
	return map[string]map[string]string{
		"en":    englishText,
		"pt-BR": portugueseText,
	}
}

func languageOptions() []string {
	return []string{"Português (Brasil)", "English"}
}

func languageLabel(code string) string {
	if strings.HasPrefix(strings.ToLower(code), "pt") {
		return "Português (Brasil)"
	}
	return "English"
}

func languageCode(label string) string {
	if strings.HasPrefix(strings.ToLower(label), "portugu") {
		return "pt-BR"
	}
	return "en"
}
