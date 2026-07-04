package ui

import "strings"

const (
	textAppTitle             = "app.title"
	textAppSubtitle          = "app.subtitle"
	textSidebarKeys          = "sidebar.keys"
	textSidebarActions       = "sidebar.actions"
	textNavKeyring           = "nav.keyring"
	textNavEncrypt           = "nav.encrypt"
	textNavDecrypt           = "nav.decrypt"
	textNavSign              = "nav.sign"
	textNavVerify            = "nav.verify"
	textPreferences          = "nav.preferences"
	textLockNow              = "nav.lock_now"
	textMenuFile             = "menu.file"
	textMenuKeys             = "menu.keys"
	textMenuHelp             = "menu.help"
	textMenuNewKey           = "menu.new_key"
	textMenuImportKey        = "menu.import_key"
	textMenuBackup           = "menu.backup"
	textMenuRestore          = "menu.restore"
	textMenuQuit             = "menu.quit"
	textMenuSearch           = "menu.search_server"
	textMenuLock             = "menu.lock_session"
	textMenuAbout            = "menu.about"
	textStatusLockedSystem   = "status.locked_system"
	textSettingsTitle        = "settings.title"
	textSettingsSave         = "settings.save"
	textSettingsCancel       = "settings.cancel"
	textSettingsSaved        = "settings.saved"
	textSettingsGeneral      = "settings.general"
	textSettingsLanguage     = "settings.language"
	textKeyringLoadError     = "keyring.load_error"
	textKeyringSearch        = "keyring.search"
	textKeyringFilterAll     = "keyring.filter.all"
	textKeyringFilterSecret  = "keyring.filter.secret"
	textKeyringFilterPublic  = "keyring.filter.public"
	textKeyringFilterInvalid = "keyring.filter.invalid"
	textKeyringSortName      = "keyring.sort.name"
	textKeyringSortCreated   = "keyring.sort.created"
	textKeyringSortKeyID     = "keyring.sort.key_id"
	textKeyringSelectKey     = "keyring.select_key"
	textKeyringNew           = "keyring.new"
	textKeyringImport        = "keyring.import"
	textKeyringServer        = "keyring.server"
	textKeyringRefresh       = "keyring.refresh"
	textKeyringCountFormat   = "keyring.count_format"
	textKeyringNoKeys        = "keyring.no_keys"
	textKeyringNoKeysHelp    = "keyring.no_keys_help"
	textKeyringGenerateKey   = "keyring.generate_key"
	textTabMessage           = "tabs.message"
	textTabFile              = "tabs.file"
	textEncryptSubtitle      = "encrypt.subtitle"
	textDecryptSubtitle      = "decrypt.subtitle"
	textSignSubtitle         = "sign.subtitle"
	textVerifySubtitle       = "verify.subtitle"
)

var englishText = map[string]string{
	textAppTitle:             "PGP Client",
	textAppSubtitle:          "OpenPGP toolkit",
	textSidebarKeys:          "KEYS",
	textSidebarActions:       "OPERATIONS",
	textNavKeyring:           "Keyring",
	textNavEncrypt:           "Encrypt",
	textNavDecrypt:           "Decrypt",
	textNavSign:              "Sign",
	textNavVerify:            "Verify",
	textPreferences:          "Preferences",
	textLockNow:              "Lock now",
	textMenuFile:             "File",
	textMenuKeys:             "Keys",
	textMenuHelp:             "Help",
	textMenuNewKey:           "Generate new key...",
	textMenuImportKey:        "Import key...",
	textMenuBackup:           "Create encrypted backup...",
	textMenuRestore:          "Restore backup...",
	textMenuQuit:             "Quit",
	textMenuSearch:           "Search server...",
	textMenuLock:             "Lock session",
	textMenuAbout:            "About PGP Client",
	textStatusLockedSystem:   "Sensitive session locked after system sleep or session switch",
	textSettingsTitle:        "Preferences",
	textSettingsSave:         "Save",
	textSettingsCancel:       "Cancel",
	textSettingsSaved:        "Preferences saved",
	textSettingsGeneral:      "General",
	textSettingsLanguage:     "Language",
	textKeyringLoadError:     "Failed to load keys: %s",
	textKeyringSearch:        "Search keys...",
	textKeyringFilterAll:     "All",
	textKeyringFilterSecret:  "Secret",
	textKeyringFilterPublic:  "Public",
	textKeyringFilterInvalid: "Invalid",
	textKeyringSortName:      "Name",
	textKeyringSortCreated:   "Created",
	textKeyringSortKeyID:     "Key ID",
	textKeyringSelectKey:     "Select a key",
	textKeyringNew:           "New",
	textKeyringImport:        "Import",
	textKeyringServer:        "Server",
	textKeyringRefresh:       "Refresh",
	textKeyringCountFormat:   "%d key(s) in your local keyring",
	textKeyringNoKeys:        "No keys",
	textKeyringNoKeysHelp:    "Generate an RSA key or import an OpenPGP certificate.",
	textKeyringGenerateKey:   "Generate key",
	textTabMessage:           "Message",
	textTabFile:              "File",
	textEncryptSubtitle:      "Protect a message or file for one or more recipients",
	textDecryptSubtitle:      "Recover plaintext from an encrypted message or file",
	textSignSubtitle:         "Attach a cryptographic signature to prove authorship",
	textVerifySubtitle:       "Confirm a signature's authenticity and integrity",
}

var portugueseText = map[string]string{
	textAppTitle:             "PGP Client",
	textAppSubtitle:          "Ferramentas OpenPGP",
	textSidebarKeys:          "CHAVES",
	textSidebarActions:       "OPERAÇÕES",
	textNavKeyring:           "Chaves",
	textNavEncrypt:           "Criptografar",
	textNavDecrypt:           "Descriptografar",
	textNavSign:              "Assinar",
	textNavVerify:            "Verificar",
	textPreferences:          "Preferências",
	textLockNow:              "Bloquear agora",
	textMenuFile:             "Arquivo",
	textMenuKeys:             "Chaves",
	textMenuHelp:             "Ajuda",
	textMenuNewKey:           "Gerar nova chave...",
	textMenuImportKey:        "Importar chave...",
	textMenuBackup:           "Criar backup criptografado...",
	textMenuRestore:          "Restaurar backup...",
	textMenuQuit:             "Sair",
	textMenuSearch:           "Buscar no servidor...",
	textMenuLock:             "Bloquear sessão",
	textMenuAbout:            "Sobre o PGP Client",
	textStatusLockedSystem:   "Sessão sensível bloqueada após repouso do sistema ou troca de sessão",
	textSettingsTitle:        "Preferências",
	textSettingsSave:         "Salvar",
	textSettingsCancel:       "Cancelar",
	textSettingsSaved:        "Preferências salvas",
	textSettingsGeneral:      "Geral",
	textSettingsLanguage:     "Idioma",
	textKeyringLoadError:     "Falha ao carregar chaves: %s",
	textKeyringSearch:        "Buscar chaves...",
	textKeyringFilterAll:     "Todas",
	textKeyringFilterSecret:  "Secretas",
	textKeyringFilterPublic:  "Públicas",
	textKeyringFilterInvalid: "Inválidas",
	textKeyringSortName:      "Nome",
	textKeyringSortCreated:   "Criação",
	textKeyringSortKeyID:     "ID da chave",
	textKeyringSelectKey:     "Selecione uma chave",
	textKeyringNew:           "Nova",
	textKeyringImport:        "Importar",
	textKeyringServer:        "Servidor",
	textKeyringRefresh:       "Atualizar",
	textKeyringCountFormat:   "%d chave(s) no chaveiro local",
	textKeyringNoKeys:        "Nenhuma chave",
	textKeyringNoKeysHelp:    "Gere uma chave RSA ou importe um certificado OpenPGP.",
	textKeyringGenerateKey:   "Gerar chave",
	textTabMessage:           "Mensagem",
	textTabFile:              "Arquivo",
	textEncryptSubtitle:      "Proteja uma mensagem ou arquivo para um ou mais destinatários",
	textDecryptSubtitle:      "Recupere o texto claro de uma mensagem ou arquivo criptografado",
	textSignSubtitle:         "Anexe uma assinatura criptográfica para comprovar autoria",
	textVerifySubtitle:       "Confirme a autenticidade e integridade de uma assinatura",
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
