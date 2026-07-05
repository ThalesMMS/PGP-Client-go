package ui

import "strings"

const (
	textAppTitle                = "app.title"
	textAppSubtitle             = "app.subtitle"
	textSidebarKeys             = "sidebar.keys"
	textSidebarActions          = "sidebar.actions"
	textNavKeyring              = "nav.keyring"
	textNavEncrypt              = "nav.encrypt"
	textNavDecrypt              = "nav.decrypt"
	textNavSign                 = "nav.sign"
	textNavVerify               = "nav.verify"
	textPreferences             = "nav.preferences"
	textLockNow                 = "nav.lock_now"
	textMenuFile                = "menu.file"
	textMenuKeys                = "menu.keys"
	textMenuHelp                = "menu.help"
	textMenuNewKey              = "menu.new_key"
	textMenuImportKey           = "menu.import_key"
	textMenuBackup              = "menu.backup"
	textMenuRestore             = "menu.restore"
	textMenuEncryptClipboard    = "menu.encrypt_clipboard"
	textMenuDecryptClipboard    = "menu.decrypt_clipboard"
	textMenuQuit                = "menu.quit"
	textMenuSearch              = "menu.search_server"
	textMenuLock                = "menu.lock_session"
	textMenuAbout               = "menu.about"
	textStatusReady             = "status.ready"
	textStatusReveal            = "status.reveal"
	textStatusFailed            = "status.failed"
	textStatusCanceled          = "status.canceled"
	textStatusLockedManual      = "status.locked_manual"
	textStatusLockedBackground  = "status.locked_background"
	textStatusLockedSystem      = "status.locked_system"
	textStatusInvalidFile       = "status.invalid_file"
	textStatusImportingKey      = "status.importing_key"
	textStatusKeyImportedFrom   = "status.key_imported_from"
	textStatusSignatureReceived = "status.signature_received"
	textStatusFileReceived      = "status.file_received"
	textStatusFinderSync        = "status.finder_sync"
	textClipboardEmpty          = "clipboard.empty"
	textClipboardEncrypted      = "clipboard.encrypted"
	textClipboardDecrypted      = "clipboard.decrypted"
	textActionCancel            = "action.cancel"
	textFilePickerChoose        = "file_picker.choose"
	textPassphrasePlaceholder   = "passphrase.placeholder"
	textPassphraseRemember      = "passphrase.remember"
	textPassphraseUnlockLabel   = "passphrase.unlock_label"
	textPassphraseRequired      = "passphrase.required"
	textPassphraseUnlock        = "passphrase.unlock"
	textAboutTitle              = "about.title"
	textAboutClose              = "about.close"
	textAboutBody               = "about.body"
	textSettingsTitle           = "settings.title"
	textSettingsSave            = "settings.save"
	textSettingsCancel          = "settings.cancel"
	textSettingsSaved           = "settings.saved"
	textSettingsGeneral         = "settings.general"
	textSettingsLanguage        = "settings.language"
	textSettingsEncryption      = "settings.encryption"
	textSettingsDefaultAlg      = "settings.default_algorithm"
	textSettingsDefaultSize     = "settings.default_key_size"
	textSettingsDefaultExp      = "settings.default_expiration_days"
	textSettingsDefaultArmor    = "settings.default_armor"
	textSettingsSecurity        = "settings.security"
	textSettingsRemember        = "settings.remember_passphrases"
	textSettingsCache           = "settings.passphrase_cache_minutes"
	textSettingsVault           = "settings.passphrase_vault"
	textSettingsClearVaultMsg   = "settings.clear_vault_message"
	textSettingsClearVault      = "settings.clear_vault"
	textSettingsClearVaultTitle = "settings.clear_vault_title"
	textSettingsClearVaultConf  = "settings.clear_vault_confirmation"
	textSettingsVaultCleared    = "settings.vault_cleared"
	textSettingsConfirmDel      = "settings.confirm_delete"
	textSettingsWarnTrust       = "settings.warn_untrusted"
	textSettingsInterface       = "settings.interface"
	textSettingsShowFullID      = "settings.show_full_key_id"
	textSettingsNetwork         = "settings.network_backup"
	textSettingsKeyserver       = "settings.keyserver"
	textSettingsEnabledServers  = "settings.enabled_keyservers"
	textSettingsDefaultServer   = "settings.default_keyserver"
	textSettingsServer          = "settings.server"
	textSettingsServerTimeout   = "settings.keyserver_timeout_seconds"
	textSettingsInsecureFor     = "settings.insecure_for"
	textSettingsInsecureHTTP    = "settings.insecure_http"
	textSettingsBackup          = "settings.backup"
	textSettingsBackupEnable    = "settings.backup_enable"
	textSettingsBackupNotify    = "settings.backup_notification_permission_note"
	textSettingsBackupDays      = "settings.backup_days"
	textSettingsErrExpiry       = "settings.error.expiry"
	textSettingsErrCache        = "settings.error.cache"
	textSettingsErrBackup       = "settings.error.backup"
	textSettingsErrTimeout      = "settings.error.keyserver_timeout"
	textKeygenTitle             = "keygen.title"
	textKeygenName              = "keygen.name"
	textKeygenNameHelp          = "keygen.name_placeholder"
	textKeygenEmail             = "keygen.email"
	textKeygenComment           = "keygen.comment"
	textKeygenOptional          = "keygen.optional"
	textKeygenAlgorithm         = "keygen.algorithm"
	textKeygenKeySize           = "keygen.key_size"
	textKeygenExpiration        = "keygen.expiration_days"
	textKeygenPassphrase        = "keygen.passphrase"
	textKeygenRecommended       = "keygen.recommended"
	textKeygenConfirm           = "keygen.confirm"
	textKeygenRepeat            = "keygen.repeat_passphrase"
	textKeygenStoreVault        = "keygen.store_in_vault"
	textKeygenStrengthHelp      = "keygen.strength_help"
	textKeygenNoPassphrase      = "keygen.no_passphrase"
	textKeygenShort             = "keygen.short_passphrase"
	textKeygenReasonable        = "keygen.reasonable_passphrase"
	textKeygenLong              = "keygen.long_passphrase"
	textKeygenGenerate          = "keygen.generate"
	textKeygenErrMismatch       = "keygen.error.passphrase_mismatch"
	textKeygenErrExpiration     = "keygen.error.expiration"
	textKeygenGenerating        = "keygen.generating"
	textKeygenCreated           = "keygen.created"
	textKeydetailsPublic        = "keydetails.public"
	textKeydetailsPrivate       = "keydetails.private"
	textKeydetailsSecret        = "keydetails.secret"
	textKeydetailsProtected     = "keydetails.protected_secret"
	textKeydetailsDelete        = "keydetails.delete"
	textKeydetailsKeyID         = "keydetails.key_id"
	textKeydetailsCreated       = "keydetails.created"
	textKeydetailsAlgorithm     = "keydetails.algorithm"
	textKeydetailsExpires       = "keydetails.expires"
	textKeydetailsNever         = "keydetails.never"
	textKeydetailsCopy          = "keydetails.copy"
	textKeydetailsCopied        = "keydetails.fingerprint_copied"
	textKeydetailsCompare       = "keydetails.compare"
	textKeydetailsFingerprint   = "keydetails.fingerprint"
	textKeydetailsPaperBackup   = "keydetails.paper_backup"
	textKeydetailsNoIDs         = "keydetails.no_identities"
	textTrustUnknown            = "trust.unknown"
	textTrustNever              = "trust.never"
	textTrustMarginal           = "trust.marginal"
	textTrustFull               = "trust.full"
	textTrustUltimate           = "trust.ultimate"
	textKeydetailsTrustSaved    = "keydetails.trust_saved"
	textKeydetailsVerified      = "keydetails.verified_out_of_band"
	textKeydetailsVerifySaved   = "keydetails.verification_saved"
	textKeydetailsManual        = "keydetails.manual_comparison"
	textKeydetailsLocalTrust    = "keydetails.local_trust"
	textKeydetailsRevoked       = "keydetails.revoked"
	textKeydetailsExpired       = "keydetails.expired"
	textKeydetailsUsable        = "keydetails.usable"
	textKeydetailsEncryption    = "keydetails.encryption"
	textKeydetailsVerification  = "keydetails.verification"
	textKeydetailsStatus        = "keydetails.status"
	textKeydetailsAvailable     = "keydetails.available"
	textKeydetailsUnavailable   = "keydetails.unavailable"
	textKeydetailsSent          = "keydetails.sent_to_server"
	textKeydetailsPublish       = "keydetails.publish_to_server"
	textKeydetailsPublishing    = "keydetails.publishing"
	textKeydetailsRefreshed     = "keydetails.refreshed_from_server"
	textKeydetailsRefresh       = "keydetails.refresh_from_server"
	textKeydetailsRefreshing    = "keydetails.refreshing"
	textKeydetailsEditExp       = "keydetails.edit_expiration"
	textKeydetailsManageRev     = "keydetails.manage_revocation"
	textKeydetailsRevoke        = "keydetails.revoke_key"
	textKeydetailsActions       = "keydetails.advanced_actions"
	textKeydetailsIdentities    = "keydetails.identities"
	textKeyExportPublicTitle    = "keyexport.public_title"
	textKeyExportSecretTitle    = "keyexport.secret_title"
	textKeyExportAction         = "keyexport.action"
	textKeyExportPrivateWarning = "keyexport.private_warning"
	textKeyExportFormatArmor    = "keyexport.format_armor"
	textKeyExportFormatBinary   = "keyexport.format_binary"
	textKeyDeleteTitle          = "keydelete.title"
	textKeyDeleteConfirm        = "keydelete.confirm"
	textKeyDeleteStatus         = "keydelete.status"
	textRevocationReasonNone    = "revocation.reason.none"
	textRevocationReasonSuper   = "revocation.reason.superseded"
	textRevocationReasonComp    = "revocation.reason.compromised"
	textRevocationReasonRetired = "revocation.reason.retired"
	textRevocationReason        = "revocation.reason"
	textRevocationDescription   = "revocation.description"
	textRevocationPassphrase    = "revocation.passphrase"
	textRevocationOptional      = "revocation.optional_reason"
	textRevocationWarning       = "revocation.warning"
	textRevocationTitle         = "revocation.title"
	textRevocationAction        = "revocation.action"
	textRevocationRunning       = "revocation.running"
	textRevocationStatus        = "revocation.status"
	textRevocationManageTitle   = "revocation.manage_title"
	textRevocationGenerateCert  = "revocation.generate_certificate"
	textRevocationApplyCert     = "revocation.apply_certificate"
	textBackupTitle             = "backup.title"
	textBackupEncrypt           = "backup.encrypt"
	textBackupPlainWarning      = "backup.plain_warning"
	textBackupPassword          = "backup.password"
	textBackupConfirm           = "backup.confirm"
	textBackupContinue          = "backup.continue"
	textBackupMismatch          = "backup.error.mismatch"
	textBackupCreating          = "backup.creating"
	textBackupCreated           = "backup.created"
	textPaperBackupTitle        = "paper_backup.title"
	textPaperBackupPrivateKey   = "paper_backup.private_key"
	textPaperBackupWarning      = "paper_backup.warning"
	textPaperBackupGenerated    = "paper_backup.generated"
	textPaperBackupNoQR         = "paper_backup.no_qr"
	textPaperBackupPrint        = "paper_backup.print"
	textPaperBackupPrinting     = "paper_backup.printing"
	textPaperBackupPrinted      = "paper_backup.printed"
	textPaperBackupPrintNoSys   = "paper_backup.print_no_system"
	textPaperBackupSave         = "paper_backup.save"
	textPaperBackupSaved        = "paper_backup.saved"
	textKeyserverTitle          = "keyserver.title"
	textKeyserverServer         = "keyserver.server"
	textKeyserverQuery          = "keyserver.query_placeholder"
	textKeyserverIdentity       = "keyserver.identity"
	textKeyserverNoIdentity     = "keyserver.no_identity"
	textKeyserverSearch         = "keyserver.search"
	textKeyserverQuerying       = "keyserver.querying"
	textKeyserverResultsFormat  = "keyserver.results_format"
	textKeyserverImportSelected = "keyserver.import_selected"
	textKeyserverSelectResult   = "keyserver.select_result"
	textKeyserverDownloading    = "keyserver.downloading"
	textKeyserverImported       = "keyserver.imported"
	textExpirationTitle         = "expiration.title"
	textExpirationDate          = "expiration.date"
	textExpirationNever         = "expiration.never"
	textFingerprintTitle        = "fingerprint.title"
	textFingerprintPlaceholder  = "fingerprint.placeholder"
	textFingerprintHelp         = "fingerprint.help"
	textFingerprintEnter        = "fingerprint.enter"
	textFingerprintExact        = "fingerprint.exact"
	textFingerprintMismatch     = "fingerprint.mismatch"
	textFingerprintLocal        = "fingerprint.local"
	textFingerprintExternal     = "fingerprint.external"
	textFingerprintShowQR       = "fingerprint.show_qr"
	textFingerprintQRTitle      = "fingerprint.qr_title"
	textFingerprintQRHelp       = "fingerprint.qr_help"
	textFingerprintReadAloud    = "fingerprint.read_aloud"
	textFingerprintReadStarted  = "fingerprint.read_started"
	textFingerprintReadInvalid  = "fingerprint.read_invalid"
	textFingerprintReadNoSystem = "fingerprint.read_no_system"
	textKeyringLoadError        = "keyring.load_error"
	textKeyringSearch           = "keyring.search"
	textKeyringFilterAll        = "keyring.filter.all"
	textKeyringFilterSecret     = "keyring.filter.secret"
	textKeyringFilterPublic     = "keyring.filter.public"
	textKeyringFilterInvalid    = "keyring.filter.invalid"
	textKeyringSortName         = "keyring.sort.name"
	textKeyringSortCreated      = "keyring.sort.created"
	textKeyringSortKeyID        = "keyring.sort.key_id"
	textKeyringSelectKey        = "keyring.select_key"
	textKeyringNew              = "keyring.new"
	textKeyringImport           = "keyring.import"
	textKeyringServer           = "keyring.server"
	textKeyringRefresh          = "keyring.refresh"
	textKeyringCountFormat      = "keyring.count_format"
	textKeyringNoKeys           = "keyring.no_keys"
	textKeyringNoKeysHelp       = "keyring.no_keys_help"
	textKeyringGenerateKey      = "keyring.generate_key"
	textTabMessage              = "tabs.message"
	textTabFile                 = "tabs.file"
	textEncryptSubtitle         = "encrypt.subtitle"
	textDecryptSubtitle         = "decrypt.subtitle"
	textSignSubtitle            = "sign.subtitle"
	textVerifySubtitle          = "verify.subtitle"
	textRecipientsTitle         = "recipients.title"
	textRecipientsNoKeys        = "recipients.no_keys"
	textRecipientsImportFirst   = "recipients.import_first"
	textOperationCopy           = "operation.copy"
	textOperationSave           = "operation.save"
	textOperationNoSignature    = "operation.no_signature"
	textOperationFile           = "operation.file"
	textOperationDestination    = "operation.destination"
	textOperationInput          = "operation.input"
	textOperationOutput         = "operation.output"
	textOperationResult         = "operation.result"
	textOperationFormat         = "operation.format"
	textOperationNoVerification = "operation.no_verification"
	textEncryptPasswordMode     = "encrypt.password_mode"
	textEncryptMessagePassword  = "encrypt.message_password"
	textEncryptTextArmor        = "encrypt.text_armor"
	textEncryptCompress         = "encrypt.compress"
	textEncryptPlaintext        = "encrypt.plaintext"
	textEncryptOutput           = "encrypt.output_placeholder"
	textEncryptButton           = "encrypt.button"
	textEncryptRunning          = "encrypt.running"
	textEncryptDone             = "encrypt.done"
	textEncryptSignWith         = "encrypt.sign_with"
	textEncryptFileArmor        = "encrypt.file_armor"
	textEncryptFileCompress     = "encrypt.file_compress"
	textEncryptFilePasswordMode = "encrypt.file_password_mode"
	textEncryptFileButton       = "encrypt.file_button"
	textEncryptFileRunning      = "encrypt.file_running"
	textEncryptFileDone         = "encrypt.file_done"
	textEncryptBatchFiles       = "encrypt.batch_files"
	textEncryptBatchDestination = "encrypt.batch_destination"
	textEncryptBatchButton      = "encrypt.batch_button"
	textEncryptBatchDone        = "encrypt.batch_done"
	textDecryptPGPMessage       = "decrypt.pgp_message"
	textDecryptInputHelp        = "decrypt.input_placeholder"
	textDecryptPassword         = "decrypt.password_optional"
	textDecryptPasswordHelp     = "decrypt.password_placeholder"
	textDecryptOutput           = "decrypt.output_placeholder"
	textDecryptButton           = "decrypt.button"
	textDecryptRunning          = "decrypt.running"
	textDecryptDone             = "decrypt.done"
	textDecryptNoSignature      = "decrypt.no_embedded_signature"
	textDecryptFilePGP          = "decrypt.file_pgp"
	textDecryptFilePassword     = "decrypt.file_password"
	textDecryptFilePasswordHelp = "decrypt.file_password_placeholder"
	textDecryptFileVerifyHint   = "decrypt.file_verify_hint"
	textDecryptFileButton       = "decrypt.file_button"
	textDecryptFileRunning      = "decrypt.file_running"
	textDecryptFileDone         = "decrypt.file_done"
	textDecryptBatchFiles       = "decrypt.batch_files"
	textDecryptBatchDestination = "decrypt.batch_destination"
	textDecryptBatchButton      = "decrypt.batch_button"
	textDecryptBatchDone        = "decrypt.batch_done"
	textSignatureValid          = "signature.valid"
	textSignatureNotValidated   = "signature.not_validated"
	textSignatureDetached       = "signature.mode.detached"
	textSignatureInline         = "signature.mode.inline"
	textSignatureCleartext      = "signature.mode.cleartext"
	textSignSecretKey           = "sign.secret_key"
	textSignContent             = "sign.content"
	textSignSignature           = "sign.signature"
	textSignInputHelp           = "sign.input_placeholder"
	textSignOutputHelp          = "sign.output_placeholder"
	textSignButton              = "sign.button"
	textSignRunning             = "sign.running"
	textSignDone                = "sign.done"
	textSignFileArmor           = "sign.file_armor"
	textSignFileButton          = "sign.file_button"
	textSignFileRunning         = "sign.file_running"
	textSignFileDone            = "sign.file_done"
	textVerifyOriginalMessage   = "verify.original_message"
	textVerifyDataHelp          = "verify.data_placeholder"
	textVerifySignatureSection  = "verify.signature_or_signed_message"
	textVerifySignatureHelp     = "verify.signature_placeholder"
	textVerifyRecoveredOutput   = "verify.recovered_output_placeholder"
	textVerifyButton            = "verify.button"
	textVerifyRunning           = "verify.running"
	textVerifyInvalid           = "verify.invalid"
	textVerifyInvalidMissingKey = "verify.invalid_or_missing_key"
	textVerifyFileOriginalData  = "verify.file_original_data"
	textVerifyFileSignature     = "verify.file_signature_message"
	textVerifyFileOutput        = "verify.file_output"
	textVerifyFileButton        = "verify.file_button"
	textVerifyFileRunning       = "verify.file_running"
	textVerifyFileValidOutput   = "verify.file_valid_output"
	textVerifyFileInvalid       = "verify.file_invalid"
)

var englishText = map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "OpenPGP toolkit",
	textSidebarKeys:             "KEYS",
	textSidebarActions:          "OPERATIONS",
	textNavKeyring:              "Keyring",
	textNavEncrypt:              "Encrypt",
	textNavDecrypt:              "Decrypt",
	textNavSign:                 "Sign",
	textNavVerify:               "Verify",
	textPreferences:             "Preferences",
	textLockNow:                 "Lock now",
	textMenuFile:                "File",
	textMenuKeys:                "Keys",
	textMenuHelp:                "Help",
	textMenuNewKey:              "Generate new key...",
	textMenuImportKey:           "Import key...",
	textMenuBackup:              "Create backup...",
	textMenuRestore:             "Restore backup...",
	textMenuEncryptClipboard:    "Encrypt clipboard",
	textMenuDecryptClipboard:    "Decrypt clipboard",
	textMenuQuit:                "Quit",
	textMenuSearch:              "Search server...",
	textMenuLock:                "Lock session",
	textMenuAbout:               "About PGP Client",
	textStatusReady:             "Ready",
	textStatusReveal:            "Reveal",
	textStatusFailed:            "Failed: %s",
	textStatusCanceled:          "Canceled",
	textStatusLockedManual:      "Sensitive session locked",
	textStatusLockedBackground:  "Sensitive session locked after app moved to background",
	textStatusLockedSystem:      "Sensitive session locked after system sleep or session switch",
	textStatusInvalidFile:       "Invalid file: %s",
	textStatusImportingKey:      "Importing key...",
	textStatusKeyImportedFrom:   "Key imported from %s",
	textStatusSignatureReceived: "Signature received: %s",
	textStatusFileReceived:      "File received: %s",
	textStatusFinderSync:        "Finder Sync: %s",
	textClipboardEmpty:          "Clipboard is empty",
	textClipboardEncrypted:      "Clipboard encrypted",
	textClipboardDecrypted:      "Clipboard decrypted",
	textActionCancel:            "Cancel",
	textFilePickerChoose:        "Choose...",
	textPassphrasePlaceholder:   "Passphrase",
	textPassphraseRemember:      "Store in system vault",
	textPassphraseUnlockLabel:   "Unlock %s",
	textPassphraseRequired:      "Passphrase required",
	textPassphraseUnlock:        "Unlock",
	textAboutTitle:              "About",
	textAboutClose:              "Close",
	textAboutBody: `# PGP Client

Cross-platform OpenPGP client in Go/Fyne.

- RSA 2048/3072/4096 keys
- Encryption, decryption, signing and verification
- System credential vault and session cache
- Backup Argon2id + AES-256-GCM
- HKP/HKPS servers

Independent implementation inspired by MacPGP's visual organization.`,
	textSettingsTitle:           "Preferences",
	textSettingsSave:            "Save",
	textSettingsCancel:          "Cancel",
	textSettingsSaved:           "Preferences saved",
	textSettingsGeneral:         "General",
	textSettingsLanguage:        "Language",
	textSettingsEncryption:      "Encryption",
	textSettingsDefaultAlg:      "Default algorithm",
	textSettingsDefaultSize:     "Default key size",
	textSettingsDefaultExp:      "Default expiration (days)",
	textSettingsDefaultArmor:    "Use ASCII armor by default",
	textSettingsSecurity:        "Security",
	textSettingsRemember:        "Suggest storing passphrases in the system vault",
	textSettingsCache:           "Passphrase cache (min)",
	textSettingsVault:           "Passphrase vault",
	textSettingsClearVaultMsg:   "Clear all stored passphrases from the system vault",
	textSettingsClearVault:      "Clear vault",
	textSettingsClearVaultTitle: "Clear vault",
	textSettingsClearVaultConf:  "This will remove all stored passphrases from the system vault. You will need to enter them again when using your keys.",
	textSettingsVaultCleared:    "Stored passphrases cleared",
	textSettingsConfirmDel:      "Confirm before deleting keys",
	textSettingsWarnTrust:       "Warn about recipients without local trust",
	textSettingsInterface:       "Interface",
	textSettingsShowFullID:      "Show full Key ID",
	textSettingsNetwork:         "Network and backup",
	textSettingsKeyserver:       "Keyserver",
	textSettingsEnabledServers:  "Enabled servers",
	textSettingsDefaultServer:   "Default server",
	textSettingsServer:          "Server",
	textSettingsServerTimeout:   "Timeout (s)",
	textSettingsInsecureFor:     "Allow HKP/HTTP for %s",
	textSettingsInsecureHTTP:    "Allow HKP/HTTP search and refresh",
	textSettingsBackup:          "Backup",
	textSettingsBackupEnable:    "Enable backup reminders",
	textSettingsBackupNotify:    "PGP Client asks for notification permission only when backup reminders are enabled.",
	textSettingsBackupDays:      "Reminder (days)",
	textSettingsErrExpiry:       "invalid default expiration",
	textSettingsErrCache:        "cache must be at least 1 minute",
	textSettingsErrBackup:       "invalid backup interval",
	textSettingsErrTimeout:      "invalid keyserver timeout",
	textKeygenTitle:             "Generate new key",
	textKeygenName:              "Name",
	textKeygenNameHelp:          "Full name",
	textKeygenEmail:             "Email",
	textKeygenComment:           "Comment",
	textKeygenOptional:          "Optional",
	textKeygenAlgorithm:         "Algorithm",
	textKeygenKeySize:           "Key size",
	textKeygenExpiration:        "Expiration (days, 0 = never)",
	textKeygenPassphrase:        "Passphrase",
	textKeygenRecommended:       "Recommended",
	textKeygenConfirm:           "Confirm",
	textKeygenRepeat:            "Repeat the passphrase",
	textKeygenStoreVault:        "Store in system vault",
	textKeygenStrengthHelp:      "Use a long, unique passphrase.",
	textKeygenNoPassphrase:      "No passphrase: the key will be stored without local protection.",
	textKeygenShort:             "Short passphrase; use at least 12 characters.",
	textKeygenReasonable:        "Reasonable strength; a longer passphrase is preferred.",
	textKeygenLong:              "Long passphrase.",
	textKeygenGenerate:          "Generate",
	textKeygenErrMismatch:       "passphrases do not match",
	textKeygenErrExpiration:     "invalid expiration",
	textKeygenGenerating:        "Generating key...",
	textKeygenCreated:           "New key created",
	textKeydetailsPublic:        "Public",
	textKeydetailsPrivate:       "Private",
	textKeydetailsSecret:        "Secret key",
	textKeydetailsProtected:     "Protected secret key",
	textKeydetailsDelete:        "Delete",
	textKeydetailsKeyID:         "Key ID",
	textKeydetailsCreated:       "Created",
	textKeydetailsAlgorithm:     "Algorithm",
	textKeydetailsExpires:       "Expires",
	textKeydetailsNever:         "Never",
	textKeydetailsCopy:          "Copy",
	textKeydetailsCopied:        "Fingerprint copied",
	textKeydetailsCompare:       "Compare",
	textKeydetailsFingerprint:   "Fingerprint",
	textKeydetailsPaperBackup:   "Paper backup...",
	textKeydetailsNoIDs:         "No identities available",
	textTrustUnknown:            "Unknown",
	textTrustNever:              "Never trust",
	textTrustMarginal:           "Marginal trust",
	textTrustFull:               "Full trust",
	textTrustUltimate:           "Ultimate trust",
	textKeydetailsTrustSaved:    "Trust level updated",
	textKeydetailsVerified:      "Fingerprint verified out-of-band",
	textKeydetailsVerifySaved:   "Verification state updated",
	textKeydetailsManual:        "manual comparison",
	textKeydetailsLocalTrust:    "Local trust",
	textKeydetailsRevoked:       "This key has been revoked",
	textKeydetailsExpired:       "This key has expired",
	textKeydetailsUsable:        "Usable certificate",
	textKeydetailsEncryption:    "Encryption",
	textKeydetailsVerification:  "Verification",
	textKeydetailsStatus:        "Status",
	textKeydetailsAvailable:     "Available",
	textKeydetailsUnavailable:   "Unavailable",
	textKeydetailsSent:          "Public key sent to server",
	textKeydetailsPublish:       "Publish to server",
	textKeydetailsPublishing:    "Publishing public key...",
	textKeydetailsRefreshed:     "Key refreshed from server",
	textKeydetailsRefresh:       "Refresh from server",
	textKeydetailsRefreshing:    "Refreshing key...",
	textKeydetailsEditExp:       "Edit expiration...",
	textKeydetailsManageRev:     "Manage revocation...",
	textKeydetailsRevoke:        "Revoke key...",
	textKeydetailsActions:       "Advanced actions",
	textKeydetailsIdentities:    "Identities",
	textKeyExportPublicTitle:    "Export public key",
	textKeyExportSecretTitle:    "Export secret key",
	textKeyExportAction:         "Export",
	textKeyExportPrivateWarning: "The file will contain private cryptographic material. Store it in a secure location.",
	textKeyExportFormatArmor:    "ASCII armor (.asc)",
	textKeyExportFormatBinary:   "Binary OpenPGP (.gpg)",
	textKeyDeleteTitle:          "Delete key",
	textKeyDeleteConfirm:        "Delete %s from the local keyring? This action cannot be undone.",
	textKeyDeleteStatus:         "Key deleted",
	textRevocationReasonNone:    "No reason",
	textRevocationReasonSuper:   "Superseded",
	textRevocationReasonComp:    "Compromised",
	textRevocationReasonRetired: "Retired",
	textRevocationReason:        "Reason",
	textRevocationDescription:   "Description",
	textRevocationPassphrase:    "Passphrase",
	textRevocationOptional:      "Optional reason",
	textRevocationWarning:       "The revocation will be embedded in the local key and exported with the certificate.",
	textRevocationTitle:         "Revoke key",
	textRevocationAction:        "Revoke",
	textRevocationRunning:       "Revoking key...",
	textRevocationStatus:        "Key revoked",
	textRevocationManageTitle:   "Manage revocation",
	textRevocationGenerateCert:  "Generate certificate",
	textRevocationApplyCert:     "Apply certificate",
	textBackupTitle:             "Backup",
	textBackupEncrypt:           "Encrypt backup with password",
	textBackupPlainWarning:      "Unencrypted backups contain private keys in cleartext.",
	textBackupPassword:          "Backup password",
	textBackupConfirm:           "Confirm",
	textBackupContinue:          "Continue",
	textBackupMismatch:          "passwords do not match",
	textBackupCreating:          "Creating backup...",
	textBackupCreated:           "Backup created",
	textPaperBackupTitle:        "Paper key backup",
	textPaperBackupPrivateKey:   "Private key ASCII armor",
	textPaperBackupWarning:      "This paper backup contains private key material. Store printed and saved copies securely.",
	textPaperBackupGenerated:    "Generated: %s",
	textPaperBackupNoQR:         "QR code is shown only for private keys under 2 KB.",
	textPaperBackupPrint:        "Print",
	textPaperBackupPrinting:     "Printing paper backup...",
	textPaperBackupPrinted:      "Paper backup sent to printer",
	textPaperBackupPrintNoSys:   "Printing is not available on this system",
	textPaperBackupSave:         "Save text...",
	textPaperBackupSaved:        "Paper backup saved",
	textKeyserverTitle:          "Keyserver",
	textKeyserverServer:         "Server",
	textKeyserverQuery:          "Email, fingerprint or Key ID",
	textKeyserverIdentity:       "Identity",
	textKeyserverNoIdentity:     "No published identity",
	textKeyserverSearch:         "Search",
	textKeyserverQuerying:       "Querying server...",
	textKeyserverResultsFormat:  "%d result(s)",
	textKeyserverImportSelected: "Import selected",
	textKeyserverSelectResult:   "select a result",
	textKeyserverDownloading:    "Downloading key...",
	textKeyserverImported:       "Key imported from server",
	textExpirationTitle:         "Edit expiration",
	textExpirationDate:          "Expiration date",
	textExpirationNever:         "Never expire",
	textFingerprintTitle:        "Compare fingerprint",
	textFingerprintPlaceholder:  "Paste the fingerprint received through a trusted channel",
	textFingerprintHelp:         "Comparison ignores spaces and case.",
	textFingerprintEnter:        "Enter a fingerprint.",
	textFingerprintExact:        "Exact match.",
	textFingerprintMismatch:     "Does not match. Do not trust this key.",
	textFingerprintLocal:        "Local fingerprint:",
	textFingerprintExternal:     "External fingerprint:",
	textFingerprintShowQR:       "Show QR",
	textFingerprintQRTitle:      "Fingerprint QR code",
	textFingerprintQRHelp:       "Scan with another device to verify this fingerprint.",
	textFingerprintReadAloud:    "Read aloud",
	textFingerprintReadStarted:  "Reading fingerprint aloud",
	textFingerprintReadInvalid:  "Fingerprint cannot be read aloud",
	textFingerprintReadNoSystem: "Text-to-speech is not available on this system",
	textKeyringLoadError:        "Failed to load keys: %s",
	textKeyringSearch:           "Search keys...",
	textKeyringFilterAll:        "All",
	textKeyringFilterSecret:     "Secret",
	textKeyringFilterPublic:     "Public",
	textKeyringFilterInvalid:    "Invalid",
	textKeyringSortName:         "Name",
	textKeyringSortCreated:      "Created",
	textKeyringSortKeyID:        "Key ID",
	textKeyringSelectKey:        "Select a key",
	textKeyringNew:              "New",
	textKeyringImport:           "Import",
	textKeyringServer:           "Server",
	textKeyringRefresh:          "Refresh",
	textKeyringCountFormat:      "%d key(s) in your local keyring",
	textKeyringNoKeys:           "No keys",
	textKeyringNoKeysHelp:       "Generate an RSA key or import an OpenPGP certificate.",
	textKeyringGenerateKey:      "Generate key",
	textTabMessage:              "Message",
	textTabFile:                 "File",
	textEncryptSubtitle:         "Protect a message or file for one or more recipients",
	textDecryptSubtitle:         "Recover plaintext from an encrypted message or file",
	textSignSubtitle:            "Attach a cryptographic signature to prove authorship",
	textVerifySubtitle:          "Confirm a signature's authenticity and integrity",
	textRecipientsTitle:         "Recipients",
	textRecipientsNoKeys:        "No keys suitable for encryption",
	textRecipientsImportFirst:   "Import the recipient public key or use password encryption.",
	textOperationCopy:           "Copy",
	textOperationSave:           "Save...",
	textOperationNoSignature:    "No signature",
	textOperationFile:           "File",
	textOperationDestination:    "Destination",
	textOperationInput:          "Input",
	textOperationOutput:         "Output",
	textOperationResult:         "Result",
	textOperationFormat:         "Format",
	textOperationNoVerification: "No verification performed",
	textEncryptPasswordMode:     "Encrypt with password instead of keys",
	textEncryptMessagePassword:  "Message password",
	textEncryptTextArmor:        "ASCII armor (required for text)",
	textEncryptCompress:         "Compress before encrypting",
	textEncryptPlaintext:        "Plaintext message",
	textEncryptOutput:           "The encrypted message will appear here",
	textEncryptButton:           "Encrypt",
	textEncryptRunning:          "Encrypting...",
	textEncryptDone:             "Message encrypted",
	textEncryptSignWith:         "Sign with",
	textEncryptFileArmor:        "ASCII armor",
	textEncryptFileCompress:     "Compress",
	textEncryptFilePasswordMode: "Use password instead of recipients",
	textEncryptFileButton:       "Encrypt file",
	textEncryptFileRunning:      "Encrypting file...",
	textEncryptFileDone:         "File encrypted: ",
	textEncryptBatchFiles:       "Shared files",
	textEncryptBatchDestination: "Encrypted files will be written next to each original file.",
	textEncryptBatchButton:      "Encrypt files",
	textEncryptBatchDone:        "Files encrypted: %d",
	textDecryptPGPMessage:       "Encrypted message",
	textDecryptInputHelp:        "Paste an ASCII-armored PGP message",
	textDecryptPassword:         "Symmetric password (optional)",
	textDecryptPasswordHelp:     "Symmetric password, if applicable",
	textDecryptOutput:           "The decrypted text will appear here",
	textDecryptButton:           "Decrypt",
	textDecryptRunning:          "Decrypting...",
	textDecryptDone:             "Message decrypted",
	textDecryptNoSignature:      "Message has no embedded signature",
	textDecryptFilePGP:          "PGP file",
	textDecryptFilePassword:     "Symmetric password",
	textDecryptFilePasswordHelp: "Only for password-encrypted messages",
	textDecryptFileVerifyHint:   "The signature will be verified when present.",
	textDecryptFileButton:       "Decrypt file",
	textDecryptFileRunning:      "Decrypting file...",
	textDecryptFileDone:         "File decrypted: ",
	textDecryptBatchFiles:       "Files to decrypt",
	textDecryptBatchDestination: "Decrypted files will be written next to each encrypted file.",
	textDecryptBatchButton:      "Decrypt files",
	textDecryptBatchDone:        "Files decrypted: %d",
	textSignatureValid:          "Valid signature",
	textSignatureNotValidated:   "Signature not validated: ",
	textSignatureDetached:       "Detached signature",
	textSignatureInline:         "Signed message",
	textSignatureCleartext:      "Cleartext signed",
	textSignSecretKey:           "Signing key",
	textSignContent:             "Content",
	textSignSignature:           "Signature",
	textSignInputHelp:           "Text or message to sign",
	textSignOutputHelp:          "The signature will appear here",
	textSignButton:              "Sign",
	textSignRunning:             "Signing...",
	textSignDone:                "Signature created",
	textSignFileArmor:           "ASCII armor",
	textSignFileButton:          "Sign file",
	textSignFileRunning:         "Signing file...",
	textSignFileDone:            "File signed: ",
	textVerifyOriginalMessage:   "Original message",
	textVerifyDataHelp:          "Original data (required for detached signatures)",
	textVerifySignatureSection:  "Signature or signed message",
	textVerifySignatureHelp:     "Paste the detached signature or signed message",
	textVerifyRecoveredOutput:   "Content recovered from an inline/cleartext signature",
	textVerifyButton:            "Verify",
	textVerifyRunning:           "Verifying signature...",
	textVerifyInvalid:           "Invalid or unverifiable signature",
	textVerifyInvalidMissingKey: "invalid signature or missing public key",
	textVerifyFileOriginalData:  "Original data",
	textVerifyFileSignature:     "Signature/message",
	textVerifyFileOutput:        "Verified output (inline)",
	textVerifyFileButton:        "Verify file",
	textVerifyFileRunning:       "Verifying file...",
	textVerifyFileValidOutput:   "Valid signature: ",
	textVerifyFileInvalid:       "Signature not validated",
}

var portugueseText = map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "Ferramentas OpenPGP",
	textSidebarKeys:             "CHAVES",
	textSidebarActions:          "OPERAÇÕES",
	textNavKeyring:              "Chaves",
	textNavEncrypt:              "Criptografar",
	textNavDecrypt:              "Descriptografar",
	textNavSign:                 "Assinar",
	textNavVerify:               "Verificar",
	textPreferences:             "Preferências",
	textLockNow:                 "Bloquear agora",
	textMenuFile:                "Arquivo",
	textMenuKeys:                "Chaves",
	textMenuHelp:                "Ajuda",
	textMenuNewKey:              "Gerar nova chave...",
	textMenuImportKey:           "Importar chave...",
	textMenuBackup:              "Criar backup...",
	textMenuRestore:             "Restaurar backup...",
	textMenuEncryptClipboard:    "Criptografar área de transferência",
	textMenuDecryptClipboard:    "Descriptografar área de transferência",
	textMenuQuit:                "Sair",
	textMenuSearch:              "Buscar no servidor...",
	textMenuLock:                "Bloquear sessão",
	textMenuAbout:               "Sobre o PGP Client",
	textStatusReady:             "Pronto",
	textStatusReveal:            "Revelar",
	textStatusFailed:            "Falha: %s",
	textStatusCanceled:          "Cancelado",
	textStatusLockedManual:      "Sessão sensível bloqueada",
	textStatusLockedBackground:  "Sessão sensível bloqueada após o aplicativo ir para segundo plano",
	textStatusLockedSystem:      "Sessão sensível bloqueada após repouso do sistema ou troca de sessão",
	textStatusInvalidFile:       "Arquivo inválido: %s",
	textStatusImportingKey:      "Importando chave...",
	textStatusKeyImportedFrom:   "Chave importada de %s",
	textStatusSignatureReceived: "Assinatura recebida: %s",
	textStatusFileReceived:      "Arquivo recebido: %s",
	textStatusFinderSync:        "Finder Sync: %s",
	textClipboardEmpty:          "Área de transferência vazia",
	textClipboardEncrypted:      "Área de transferência criptografada",
	textClipboardDecrypted:      "Área de transferência descriptografada",
	textActionCancel:            "Cancelar",
	textFilePickerChoose:        "Escolher...",
	textPassphrasePlaceholder:   "Senha",
	textPassphraseRemember:      "Armazenar no cofre do sistema",
	textPassphraseUnlockLabel:   "Desbloquear %s",
	textPassphraseRequired:      "Senha necessária",
	textPassphraseUnlock:        "Desbloquear",
	textAboutTitle:              "Sobre",
	textAboutClose:              "Fechar",
	textAboutBody: `# PGP Client

Cliente OpenPGP multiplataforma em Go/Fyne.

- Chaves RSA 2048/3072/4096
- Criptografia, descriptografia, assinatura e verificação
- Cofre de credenciais do sistema e cache de sessão
- Backup Argon2id + AES-256-GCM
- Servidores HKP/HKPS

Implementação independente inspirada na organização visual do MacPGP.`,
	textSettingsTitle:           "Preferências",
	textSettingsSave:            "Salvar",
	textSettingsCancel:          "Cancelar",
	textSettingsSaved:           "Preferências salvas",
	textSettingsGeneral:         "Geral",
	textSettingsLanguage:        "Idioma",
	textSettingsEncryption:      "Criptografia",
	textSettingsDefaultAlg:      "Algoritmo padrão",
	textSettingsDefaultSize:     "Tamanho padrão da chave",
	textSettingsDefaultExp:      "Expiração padrão (dias)",
	textSettingsDefaultArmor:    "Usar ASCII armor por padrão",
	textSettingsSecurity:        "Segurança",
	textSettingsRemember:        "Sugerir armazenamento de senhas no cofre do sistema",
	textSettingsCache:           "Cache de senha (min)",
	textSettingsVault:           "Cofre de senhas",
	textSettingsClearVaultMsg:   "Limpar todas as senhas armazenadas do cofre do sistema",
	textSettingsClearVault:      "Limpar cofre",
	textSettingsClearVaultTitle: "Limpar cofre",
	textSettingsClearVaultConf:  "Isso removerá todas as senhas armazenadas do cofre do sistema. Você precisará digitá-las novamente ao usar suas chaves.",
	textSettingsVaultCleared:    "Senhas armazenadas removidas",
	textSettingsConfirmDel:      "Confirmar antes de excluir chaves",
	textSettingsWarnTrust:       "Avisar sobre destinatários sem confiança local",
	textSettingsInterface:       "Interface",
	textSettingsShowFullID:      "Mostrar ID completo da chave",
	textSettingsNetwork:         "Rede e backup",
	textSettingsKeyserver:       "Servidor de chaves",
	textSettingsEnabledServers:  "Servidores ativos",
	textSettingsDefaultServer:   "Servidor padrão",
	textSettingsServer:          "Servidor",
	textSettingsServerTimeout:   "Tempo limite (s)",
	textSettingsInsecureFor:     "Permitir HKP/HTTP para %s",
	textSettingsInsecureHTTP:    "Permitir busca e atualização HKP/HTTP",
	textSettingsBackup:          "Backup",
	textSettingsBackupEnable:    "Ativar lembretes de backup",
	textSettingsBackupNotify:    "O PGP Client solicita permissão de notificação somente quando os lembretes de backup são ativados.",
	textSettingsBackupDays:      "Lembrete (dias)",
	textSettingsErrExpiry:       "expiração padrão inválida",
	textSettingsErrCache:        "o cache deve ser de pelo menos 1 minuto",
	textSettingsErrBackup:       "intervalo de backup inválido",
	textSettingsErrTimeout:      "tempo limite do servidor de chaves inválido",
	textKeygenTitle:             "Gerar nova chave",
	textKeygenName:              "Nome",
	textKeygenNameHelp:          "Nome completo",
	textKeygenEmail:             "E-mail",
	textKeygenComment:           "Comentário",
	textKeygenOptional:          "Opcional",
	textKeygenAlgorithm:         "Algoritmo",
	textKeygenKeySize:           "Tamanho da chave",
	textKeygenExpiration:        "Expiração (dias, 0 = nunca)",
	textKeygenPassphrase:        "Senha",
	textKeygenRecommended:       "Recomendada",
	textKeygenConfirm:           "Confirmar",
	textKeygenRepeat:            "Repita a senha",
	textKeygenStoreVault:        "Armazenar no cofre do sistema",
	textKeygenStrengthHelp:      "Use uma senha longa e única.",
	textKeygenNoPassphrase:      "Sem senha: a chave será armazenada sem proteção local.",
	textKeygenShort:             "Senha curta; use pelo menos 12 caracteres.",
	textKeygenReasonable:        "Força razoável; uma senha mais longa é preferível.",
	textKeygenLong:              "Senha longa.",
	textKeygenGenerate:          "Gerar",
	textKeygenErrMismatch:       "as senhas não correspondem",
	textKeygenErrExpiration:     "expiração inválida",
	textKeygenGenerating:        "Gerando chave...",
	textKeygenCreated:           "Nova chave criada",
	textKeydetailsPublic:        "Pública",
	textKeydetailsPrivate:       "Privada",
	textKeydetailsSecret:        "Chave secreta",
	textKeydetailsProtected:     "Chave secreta protegida",
	textKeydetailsDelete:        "Excluir",
	textKeydetailsKeyID:         "ID da chave",
	textKeydetailsCreated:       "Criada",
	textKeydetailsAlgorithm:     "Algoritmo",
	textKeydetailsExpires:       "Expira",
	textKeydetailsNever:         "Nunca",
	textKeydetailsCopy:          "Copiar",
	textKeydetailsCopied:        "Impressão digital copiada",
	textKeydetailsCompare:       "Comparar",
	textKeydetailsFingerprint:   "Impressão digital",
	textKeydetailsPaperBackup:   "Backup em papel...",
	textKeydetailsNoIDs:         "Nenhuma identidade disponível",
	textTrustUnknown:            "Desconhecida",
	textTrustNever:              "Nunca confiar",
	textTrustMarginal:           "Confiança marginal",
	textTrustFull:               "Confiança plena",
	textTrustUltimate:           "Confiança máxima",
	textKeydetailsTrustSaved:    "Nível de confiança atualizado",
	textKeydetailsVerified:      "Impressão digital verificada fora do aplicativo",
	textKeydetailsVerifySaved:   "Estado de verificação atualizado",
	textKeydetailsManual:        "comparação manual",
	textKeydetailsLocalTrust:    "Confiança local",
	textKeydetailsRevoked:       "Esta chave foi revogada",
	textKeydetailsExpired:       "Esta chave expirou",
	textKeydetailsUsable:        "Certificado utilizável",
	textKeydetailsEncryption:    "Criptografia",
	textKeydetailsVerification:  "Verificação",
	textKeydetailsStatus:        "Status",
	textKeydetailsAvailable:     "Disponível",
	textKeydetailsUnavailable:   "Indisponível",
	textKeydetailsSent:          "Chave pública enviada ao servidor",
	textKeydetailsPublish:       "Publicar no servidor",
	textKeydetailsPublishing:    "Publicando chave pública...",
	textKeydetailsRefreshed:     "Chave atualizada do servidor",
	textKeydetailsRefresh:       "Atualizar do servidor",
	textKeydetailsRefreshing:    "Atualizando chave...",
	textKeydetailsEditExp:       "Editar expiração...",
	textKeydetailsManageRev:     "Gerenciar revogação...",
	textKeydetailsRevoke:        "Revogar chave...",
	textKeydetailsActions:       "Ações avançadas",
	textKeydetailsIdentities:    "Identidades",
	textKeyExportPublicTitle:    "Exportar chave pública",
	textKeyExportSecretTitle:    "Exportar chave secreta",
	textKeyExportAction:         "Exportar",
	textKeyExportPrivateWarning: "O arquivo conterá material criptográfico privado. Armazene-o em um local seguro.",
	textKeyExportFormatArmor:    "ASCII armor (.asc)",
	textKeyExportFormatBinary:   "OpenPGP binário (.gpg)",
	textKeyDeleteTitle:          "Excluir chave",
	textKeyDeleteConfirm:        "Excluir %s do chaveiro local? Esta ação não pode ser desfeita.",
	textKeyDeleteStatus:         "Chave excluída",
	textRevocationReasonNone:    "Sem motivo",
	textRevocationReasonSuper:   "Substituída",
	textRevocationReasonComp:    "Comprometida",
	textRevocationReasonRetired: "Aposentada",
	textRevocationReason:        "Motivo",
	textRevocationDescription:   "Descrição",
	textRevocationPassphrase:    "Senha",
	textRevocationOptional:      "Motivo opcional",
	textRevocationWarning:       "A revogação será embutida na chave local e exportada com o certificado.",
	textRevocationTitle:         "Revogar chave",
	textRevocationAction:        "Revogar",
	textRevocationRunning:       "Revogando chave...",
	textRevocationStatus:        "Chave revogada",
	textRevocationManageTitle:   "Gerenciar revogação",
	textRevocationGenerateCert:  "Gerar certificado",
	textRevocationApplyCert:     "Aplicar certificado",
	textBackupTitle:             "Backup",
	textBackupEncrypt:           "Criptografar backup com senha",
	textBackupPlainWarning:      "Backups sem criptografia contêm chaves privadas em texto claro.",
	textBackupPassword:          "Senha do backup",
	textBackupConfirm:           "Confirmar",
	textBackupContinue:          "Continuar",
	textBackupMismatch:          "as senhas não correspondem",
	textBackupCreating:          "Criando backup...",
	textBackupCreated:           "Backup criado",
	textPaperBackupTitle:        "Backup da chave em papel",
	textPaperBackupPrivateKey:   "Chave privada em armadura ASCII",
	textPaperBackupWarning:      "Este backup em papel contém material de chave privada. Guarde cópias impressas e salvas com segurança.",
	textPaperBackupGenerated:    "Gerado em: %s",
	textPaperBackupNoQR:         "O código QR é exibido apenas para chaves privadas abaixo de 2 KB.",
	textPaperBackupPrint:        "Imprimir",
	textPaperBackupPrinting:     "Imprimindo backup em papel...",
	textPaperBackupPrinted:      "Backup em papel enviado para a impressora",
	textPaperBackupPrintNoSys:   "Impressão não está disponível neste sistema",
	textPaperBackupSave:         "Salvar texto...",
	textPaperBackupSaved:        "Backup em papel salvo",
	textKeyserverTitle:          "Servidor de chaves",
	textKeyserverServer:         "Servidor",
	textKeyserverQuery:          "E-mail, impressão digital ou ID da chave",
	textKeyserverIdentity:       "Identidade",
	textKeyserverNoIdentity:     "Nenhuma identidade publicada",
	textKeyserverSearch:         "Buscar",
	textKeyserverQuerying:       "Consultando servidor...",
	textKeyserverResultsFormat:  "%d resultado(s)",
	textKeyserverImportSelected: "Importar selecionada",
	textKeyserverSelectResult:   "selecione um resultado",
	textKeyserverDownloading:    "Baixando chave...",
	textKeyserverImported:       "Chave importada do servidor",
	textExpirationTitle:         "Editar expiração",
	textExpirationDate:          "Data de expiração",
	textExpirationNever:         "Nunca expirar",
	textFingerprintTitle:        "Comparar impressão digital",
	textFingerprintPlaceholder:  "Cole a impressão digital recebida por um canal confiável",
	textFingerprintHelp:         "A comparação ignora espaços e maiúsculas/minúsculas.",
	textFingerprintEnter:        "Informe uma impressão digital.",
	textFingerprintExact:        "Correspondência exata.",
	textFingerprintMismatch:     "Não corresponde. Não confie nesta chave.",
	textFingerprintLocal:        "Impressão digital local:",
	textFingerprintExternal:     "Impressão digital externa:",
	textFingerprintShowQR:       "Mostrar QR",
	textFingerprintQRTitle:      "Código QR da impressão digital",
	textFingerprintQRHelp:       "Escaneie com outro dispositivo para verificar esta impressão digital.",
	textFingerprintReadAloud:    "Ler em voz alta",
	textFingerprintReadStarted:  "Lendo a impressão digital em voz alta",
	textFingerprintReadInvalid:  "A impressão digital não pode ser lida em voz alta",
	textFingerprintReadNoSystem: "Texto para fala não está disponível neste sistema",
	textKeyringLoadError:        "Falha ao carregar chaves: %s",
	textKeyringSearch:           "Buscar chaves...",
	textKeyringFilterAll:        "Todas",
	textKeyringFilterSecret:     "Secretas",
	textKeyringFilterPublic:     "Públicas",
	textKeyringFilterInvalid:    "Inválidas",
	textKeyringSortName:         "Nome",
	textKeyringSortCreated:      "Criação",
	textKeyringSortKeyID:        "ID da chave",
	textKeyringSelectKey:        "Selecione uma chave",
	textKeyringNew:              "Nova",
	textKeyringImport:           "Importar",
	textKeyringServer:           "Servidor",
	textKeyringRefresh:          "Atualizar",
	textKeyringCountFormat:      "%d chave(s) no chaveiro local",
	textKeyringNoKeys:           "Nenhuma chave",
	textKeyringNoKeysHelp:       "Gere uma chave RSA ou importe um certificado OpenPGP.",
	textKeyringGenerateKey:      "Gerar chave",
	textTabMessage:              "Mensagem",
	textTabFile:                 "Arquivo",
	textEncryptSubtitle:         "Proteja uma mensagem ou arquivo para um ou mais destinatários",
	textDecryptSubtitle:         "Recupere o texto claro de uma mensagem ou arquivo criptografado",
	textSignSubtitle:            "Anexe uma assinatura criptográfica para comprovar autoria",
	textVerifySubtitle:          "Confirme a autenticidade e integridade de uma assinatura",
	textRecipientsTitle:         "Destinatários",
	textRecipientsNoKeys:        "Nenhuma chave adequada para criptografia",
	textRecipientsImportFirst:   "Importe a chave pública do destinatário ou use criptografia por senha.",
	textOperationCopy:           "Copiar",
	textOperationSave:           "Salvar...",
	textOperationNoSignature:    "Não assinar",
	textOperationFile:           "Arquivo",
	textOperationDestination:    "Destino",
	textOperationInput:          "Entrada",
	textOperationOutput:         "Saída",
	textOperationResult:         "Resultado",
	textOperationFormat:         "Formato",
	textOperationNoVerification: "Nenhuma verificação realizada",
	textEncryptPasswordMode:     "Criptografar com senha em vez de chaves",
	textEncryptMessagePassword:  "Senha da mensagem",
	textEncryptTextArmor:        "ASCII armor (obrigatório para texto)",
	textEncryptCompress:         "Comprimir antes de criptografar",
	textEncryptPlaintext:        "Mensagem em texto claro",
	textEncryptOutput:           "A mensagem criptografada aparecerá aqui",
	textEncryptButton:           "Criptografar",
	textEncryptRunning:          "Criptografando...",
	textEncryptDone:             "Mensagem criptografada",
	textEncryptSignWith:         "Assinar com",
	textEncryptFileArmor:        "ASCII armor",
	textEncryptFileCompress:     "Comprimir",
	textEncryptFilePasswordMode: "Usar senha em vez de destinatários",
	textEncryptFileButton:       "Criptografar arquivo",
	textEncryptFileRunning:      "Criptografando arquivo...",
	textEncryptFileDone:         "Arquivo criptografado: ",
	textEncryptBatchFiles:       "Arquivos compartilhados",
	textEncryptBatchDestination: "Os arquivos criptografados serão gravados ao lado de cada arquivo original.",
	textEncryptBatchButton:      "Criptografar arquivos",
	textEncryptBatchDone:        "Arquivos criptografados: %d",
	textDecryptPGPMessage:       "Mensagem criptografada",
	textDecryptInputHelp:        "Cole uma mensagem PGP com ASCII armor",
	textDecryptPassword:         "Senha simétrica (opcional)",
	textDecryptPasswordHelp:     "Senha simétrica, se aplicável",
	textDecryptOutput:           "O texto descriptografado aparecerá aqui",
	textDecryptButton:           "Descriptografar",
	textDecryptRunning:          "Descriptografando...",
	textDecryptDone:             "Mensagem descriptografada",
	textDecryptNoSignature:      "A mensagem não tem assinatura embutida",
	textDecryptFilePGP:          "Arquivo PGP",
	textDecryptFilePassword:     "Senha simétrica",
	textDecryptFilePasswordHelp: "Somente para mensagens criptografadas por senha",
	textDecryptFileVerifyHint:   "A assinatura será verificada quando presente.",
	textDecryptFileButton:       "Descriptografar arquivo",
	textDecryptFileRunning:      "Descriptografando arquivo...",
	textDecryptFileDone:         "Arquivo descriptografado: ",
	textDecryptBatchFiles:       "Arquivos para descriptografar",
	textDecryptBatchDestination: "Os arquivos descriptografados serão gravados ao lado de cada arquivo criptografado.",
	textDecryptBatchButton:      "Descriptografar arquivos",
	textDecryptBatchDone:        "Arquivos descriptografados: %d",
	textSignatureValid:          "Assinatura válida",
	textSignatureNotValidated:   "Assinatura não validada: ",
	textSignatureDetached:       "Assinatura destacada",
	textSignatureInline:         "Mensagem assinada",
	textSignatureCleartext:      "Texto claro assinado",
	textSignSecretKey:           "Chave de assinatura",
	textSignContent:             "Conteúdo",
	textSignSignature:           "Assinatura",
	textSignInputHelp:           "Texto ou mensagem para assinar",
	textSignOutputHelp:          "A assinatura aparecerá aqui",
	textSignButton:              "Assinar",
	textSignRunning:             "Assinando...",
	textSignDone:                "Assinatura criada",
	textSignFileArmor:           "ASCII armor",
	textSignFileButton:          "Assinar arquivo",
	textSignFileRunning:         "Assinando arquivo...",
	textSignFileDone:            "Arquivo assinado: ",
	textVerifyOriginalMessage:   "Mensagem original",
	textVerifyDataHelp:          "Dados originais (obrigatórios para assinaturas destacadas)",
	textVerifySignatureSection:  "Assinatura ou mensagem assinada",
	textVerifySignatureHelp:     "Cole a assinatura destacada ou a mensagem assinada",
	textVerifyRecoveredOutput:   "Conteúdo recuperado de uma assinatura inline/texto claro",
	textVerifyButton:            "Verificar",
	textVerifyRunning:           "Verificando assinatura...",
	textVerifyInvalid:           "Assinatura inválida ou não verificável",
	textVerifyInvalidMissingKey: "assinatura inválida ou chave pública ausente",
	textVerifyFileOriginalData:  "Dados originais",
	textVerifyFileSignature:     "Assinatura/mensagem",
	textVerifyFileOutput:        "Saída verificada (inline)",
	textVerifyFileButton:        "Verificar arquivo",
	textVerifyFileRunning:       "Verificando arquivo...",
	textVerifyFileValidOutput:   "Assinatura válida: ",
	textVerifyFileInvalid:       "Assinatura não validada",
}

var germanText = mergedText(map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "OpenPGP-Werkzeugkasten",
	textSidebarKeys:             "SCHLÜSSEL",
	textSidebarActions:          "AKTIONEN",
	textNavKeyring:              "Schlüsselbund",
	textNavEncrypt:              "Verschlüsseln",
	textNavDecrypt:              "Entschlüsseln",
	textNavSign:                 "Signieren",
	textNavVerify:               "Prüfen",
	textPreferences:             "Einstellungen",
	textLockNow:                 "Jetzt sperren",
	textMenuFile:                "Datei",
	textMenuKeys:                "Schlüssel",
	textMenuHelp:                "Hilfe",
	textMenuNewKey:              "Neuen Schlüssel erzeugen...",
	textMenuImportKey:           "Schlüssel importieren...",
	textMenuBackup:              "Backup erstellen...",
	textMenuRestore:             "Backup wiederherstellen...",
	textMenuEncryptClipboard:    "Zwischenablage verschlüsseln",
	textMenuDecryptClipboard:    "Zwischenablage entschlüsseln",
	textMenuQuit:                "Beenden",
	textMenuSearch:              "Server suchen...",
	textMenuLock:                "Sitzung sperren",
	textMenuAbout:               "Über PGP Client",
	textStatusReady:             "Bereit",
	textStatusReveal:            "Anzeigen",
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
	textStatusFinderSync:        "Finder Sync: %s",
	textActionCancel:            "Abbrechen",
	textFilePickerChoose:        "Auswählen...",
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
	textSettingsTitle:           "Einstellungen",
	textSettingsSave:            "Speichern",
	textSettingsCancel:          "Abbrechen",
	textSettingsSaved:           "Einstellungen gespeichert",
	textSettingsGeneral:         "Allgemein",
	textSettingsLanguage:        "Sprache",
	textSettingsEncryption:      "Verschlüsselung",
	textSettingsDefaultAlg:      "Standardalgorithmus",
	textSettingsDefaultSize:     "Standardschlüsselgröße",
	textSettingsDefaultExp:      "Standardablauf (Tage)",
	textSettingsDefaultArmor:    "ASCII-Armor standardmäßig verwenden",
	textSettingsSecurity:        "Sicherheit",
	textSettingsRemember:        "Speichern von Passphrasen im Systemtresor vorschlagen",
	textSettingsCache:           "Passphrasen-Cache (Min.)",
	textSettingsVault:           "Passphrasen-Tresor",
	textSettingsClearVaultMsg:   "Alle gespeicherten Passphrasen aus dem Systemtresor entfernen",
	textSettingsClearVault:      "Tresor leeren",
	textSettingsClearVaultTitle: "Tresor leeren",
	textSettingsClearVaultConf:  "Dadurch werden alle gespeicherten Passphrasen aus dem Systemtresor entfernt. Sie müssen sie beim Verwenden Ihrer Schlüssel erneut eingeben.",
	textSettingsVaultCleared:    "Gespeicherte Passphrasen entfernt",
	textSettingsConfirmDel:      "Vor dem Löschen von Schlüsseln bestätigen",
	textSettingsWarnTrust:       "Vor Empfängern ohne lokales Vertrauen warnen",
	textSettingsInterface:       "Oberfläche",
	textSettingsShowFullID:      "Vollständige Schlüssel-ID anzeigen",
	textSettingsNetwork:         "Netzwerk und Backup",
	textSettingsKeyserver:       "Schlüsselserver",
	textSettingsEnabledServers:  "Aktive Schlüsselserver",
	textSettingsDefaultServer:   "Standardserver",
	textSettingsServer:          "Server",
	textSettingsServerTimeout:   "Zeitlimit (s)",
	textSettingsInsecureFor:     "HKP/HTTP für %s erlauben",
	textSettingsInsecureHTTP:    "HKP/HTTP-Suche und Aktualisierung erlauben",
	textSettingsBackup:          "Backup",
	textSettingsBackupEnable:    "Backup-Erinnerungen aktivieren",
	textSettingsBackupNotify:    "PGP Client fragt nur dann nach einer Benachrichtigungsberechtigung, wenn Backup-Erinnerungen aktiviert sind.",
	textSettingsBackupDays:      "Erinnerung (Tage)",
	textSettingsErrExpiry:       "ungültiger Standardablauf",
	textSettingsErrCache:        "Cache muss mindestens 1 Minute betragen",
	textSettingsErrBackup:       "ungültiges Backup-Intervall",
	textSettingsErrTimeout:      "ungültiges Schlüsselserver-Zeitlimit",
	textKeygenTitle:             "Neuen Schlüssel erzeugen",
	textKeygenName:              "Name",
	textKeygenNameHelp:          "Vollständiger Name",
	textKeygenEmail:             "E-Mail",
	textKeygenComment:           "Kommentar",
	textKeygenOptional:          "Optional",
	textKeygenAlgorithm:         "Algorithmus",
	textKeygenKeySize:           "Schlüsselgröße",
	textKeygenExpiration:        "Ablauf (Tage, 0 = nie)",
	textKeygenPassphrase:        "Passphrase",
	textKeygenRecommended:       "Empfohlen",
	textKeygenConfirm:           "Bestätigen",
	textKeygenRepeat:            "Passphrase wiederholen",
	textKeygenStoreVault:        "Im Systemtresor speichern",
	textKeygenStrengthHelp:      "Verwenden Sie eine lange, eindeutige Passphrase.",
	textKeygenNoPassphrase:      "Keine Passphrase: Der Schlüssel wird ohne lokalen Schutz gespeichert.",
	textKeygenShort:             "Kurze Passphrase; verwenden Sie mindestens 12 Zeichen.",
	textKeygenReasonable:        "Ausreichende Stärke; eine längere Passphrase wird empfohlen.",
	textKeygenLong:              "Lange Passphrase.",
	textKeygenGenerate:          "Erzeugen",
	textKeygenErrMismatch:       "Passphrasen stimmen nicht überein",
	textKeygenErrExpiration:     "ungültiger Ablauf",
	textKeygenGenerating:        "Schlüssel wird erzeugt...",
	textKeygenCreated:           "Neuer Schlüssel erstellt",
	textBackupTitle:             "Backup",
	textBackupEncrypt:           "Backup mit Passwort verschlüsseln",
	textBackupPlainWarning:      "Unverschlüsselte Backups enthalten private Schlüssel im Klartext.",
	textBackupPassword:          "Backup-Passwort",
	textBackupConfirm:           "Bestätigen",
	textBackupContinue:          "Weiter",
	textBackupMismatch:          "Passwörter stimmen nicht überein",
	textBackupCreating:          "Backup wird erstellt...",
	textBackupCreated:           "Backup erstellt",
	textPaperBackupTitle:        "Papier-Schlüsselbackup",
	textPaperBackupPrivateKey:   "Privater Schlüssel als ASCII-Armor",
	textPaperBackupWarning:      "Dieses Papierbackup enthält privates Schlüsselmaterial. Bewahren Sie gedruckte und gespeicherte Kopien sicher auf.",
	textPaperBackupGenerated:    "Erstellt: %s",
	textPaperBackupNoQR:         "QR-Code wird nur für private Schlüssel unter 2 KB angezeigt.",
	textPaperBackupPrint:        "Drucken",
	textPaperBackupPrinting:     "Papierbackup wird gedruckt...",
	textPaperBackupPrinted:      "Papierbackup an Drucker gesendet",
	textPaperBackupPrintNoSys:   "Drucken ist auf diesem System nicht verfügbar",
	textPaperBackupSave:         "Text speichern...",
	textPaperBackupSaved:        "Papierbackup gespeichert",
	textKeyringLoadError:        "Schlüssel konnten nicht geladen werden: %s",
	textKeyringSearch:           "Schlüssel suchen...",
	textKeyringFilterAll:        "Alle",
	textKeyringFilterSecret:     "Geheim",
	textKeyringFilterPublic:     "Öffentlich",
	textKeyringFilterInvalid:    "Ungültig",
	textKeyringSortName:         "Name",
	textKeyringSortCreated:      "Erstellt",
	textKeyringSortKeyID:        "Schlüssel-ID",
	textKeyringSelectKey:        "Wählen Sie einen Schlüssel aus",
	textKeyringNew:              "Neu",
	textKeyringImport:           "Importieren",
	textKeyringServer:           "Server",
	textKeyringRefresh:          "Aktualisieren",
	textKeyringCountFormat:      "%d Schlüssel im lokalen Schlüsselbund",
	textKeyringNoKeys:           "Keine Schlüssel",
	textKeyringNoKeysHelp:       "Erzeugen Sie einen RSA-Schlüssel oder importieren Sie ein OpenPGP-Zertifikat.",
	textKeyringGenerateKey:      "Schlüssel erzeugen",
	textTabMessage:              "Nachricht",
	textTabFile:                 "Datei",
	textEncryptSubtitle:         "Schützen Sie eine Nachricht oder Datei für einen oder mehrere Empfänger",
	textRecipientsTitle:         "Empfänger",
	textRecipientsNoKeys:        "Keine für Verschlüsselung geeigneten Schlüssel",
	textRecipientsImportFirst:   "Importieren Sie den öffentlichen Schlüssel des Empfängers oder verwenden Sie Passwortverschlüsselung.",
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
	textEncryptBatchFiles:       "Geteilte Dateien",
	textEncryptBatchDestination: "Verschlüsselte Dateien werden neben jeder Originaldatei gespeichert.",
	textEncryptBatchButton:      "Dateien verschlüsseln",
	textEncryptBatchDone:        "Dateien verschlüsselt: %d",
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
	textDecryptBatchFiles:       "Zu entschlüsselnde Dateien",
	textDecryptBatchDestination: "Entschlüsselte Dateien werden neben jeder verschlüsselten Datei gespeichert.",
	textDecryptBatchButton:      "Dateien entschlüsseln",
	textDecryptBatchDone:        "Dateien entschlüsselt: %d",
	textSignSubtitle:            "Fügen Sie eine kryptografische Signatur hinzu, um die Urheberschaft zu belegen",
	textSignatureDetached:       "Abgetrennte Signatur",
	textSignatureInline:         "Signierte Nachricht",
	textSignatureCleartext:      "Klartextsignatur",
	textSignSecretKey:           "Signierschlüssel",
	textSignContent:             "Inhalt",
	textSignSignature:           "Signatur",
	textSignInputHelp:           "Text oder Nachricht zum Signieren",
	textSignOutputHelp:          "Die Signatur erscheint hier",
	textSignButton:              "Signieren",
	textSignRunning:             "Wird signiert...",
	textSignDone:                "Signatur erstellt",
	textSignFileArmor:           "ASCII-Armor",
	textSignFileButton:          "Datei signieren",
	textSignFileRunning:         "Datei wird signiert...",
	textSignFileDone:            "Datei signiert: ",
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
	textClipboardEmpty:          "Zwischenablage ist leer",
	textClipboardEncrypted:      "Zwischenablage verschlüsselt",
	textClipboardDecrypted:      "Zwischenablage entschlüsselt",
	textPassphrasePlaceholder:   "Passphrase",
	textPassphraseRemember:      "Im Systemtresor speichern",
	textPassphraseUnlockLabel:   "%s entsperren",
	textPassphraseRequired:      "Passphrase erforderlich",
	textPassphraseUnlock:        "Entsperren",
	textSignatureValid:          "Gültige Signatur",
	textSignatureNotValidated:   "Signatur nicht geprüft: ",
	textOperationCopy:           "Kopieren",
	textOperationSave:           "Speichern...",
	textOperationNoSignature:    "Keine Signatur",
	textOperationFile:           "Datei",
	textOperationDestination:    "Ziel",
	textOperationNoVerification: "Keine Prüfung durchgeführt",
	textOperationFormat:         "Format",
	textOperationInput:          "Eingabe",
	textOperationOutput:         "Ausgabe",
	textOperationResult:         "Ergebnis",
	textKeydetailsPublic:        "Öffentlich",
	textKeydetailsPrivate:       "Privat",
	textKeydetailsSecret:        "Geheimer Schlüssel",
	textKeydetailsProtected:     "Geschützter geheimer Schlüssel",
	textKeydetailsDelete:        "Löschen",
	textKeydetailsKeyID:         "Schlüssel-ID",
	textKeydetailsCreated:       "Erstellt",
	textKeydetailsAlgorithm:     "Algorithmus",
	textKeydetailsExpires:       "Läuft ab",
	textKeydetailsNever:         "Nie",
	textKeydetailsCopy:          "Kopieren",
	textKeydetailsCopied:        "Fingerabdruck kopiert",
	textKeydetailsCompare:       "Vergleichen",
	textKeydetailsFingerprint:   "Fingerabdruck",
	textKeydetailsPaperBackup:   "Papierbackup...",
	textKeydetailsNoIDs:         "Keine Identitäten verfügbar",
	textTrustUnknown:            "Unbekannt",
	textTrustNever:              "Niemals vertrauen",
	textTrustMarginal:           "Eingeschränktes Vertrauen",
	textTrustFull:               "Volles Vertrauen",
	textTrustUltimate:           "Ultimatives Vertrauen",
	textKeydetailsTrustSaved:    "Vertrauensstufe aktualisiert",
	textKeydetailsVerified:      "Fingerabdruck außerhalb des Kanals verifiziert",
	textKeydetailsVerifySaved:   "Verifizierungsstatus aktualisiert",
	textKeydetailsManual:        "manueller Vergleich",
	textKeydetailsLocalTrust:    "Lokales Vertrauen",
	textKeydetailsRevoked:       "Dieser Schlüssel wurde widerrufen",
	textKeydetailsExpired:       "Dieser Schlüssel ist abgelaufen",
	textKeydetailsUsable:        "Verwendbares Zertifikat",
	textKeydetailsEncryption:    "Verschlüsselung",
	textKeydetailsVerification:  "Verifizierung",
	textKeydetailsStatus:        "Status",
	textKeydetailsAvailable:     "Verfügbar",
	textKeydetailsUnavailable:   "Nicht verfügbar",
	textKeydetailsSent:          "Öffentlicher Schlüssel an Server gesendet",
	textKeydetailsPublish:       "Auf Server veröffentlichen",
	textKeydetailsPublishing:    "Öffentlicher Schlüssel wird veröffentlicht...",
	textKeydetailsRefreshed:     "Schlüssel vom Server aktualisiert",
	textKeydetailsRefresh:       "Vom Server aktualisieren",
	textKeydetailsRefreshing:    "Schlüssel wird aktualisiert...",
	textKeydetailsEditExp:       "Ablauf bearbeiten...",
	textKeydetailsManageRev:     "Widerruf verwalten...",
	textKeydetailsRevoke:        "Schlüssel widerrufen...",
	textKeydetailsActions:       "Erweiterte Aktionen",
	textKeydetailsIdentities:    "Identitäten",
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
})

var spanishText = mergedText(map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "Herramientas OpenPGP",
	textSidebarKeys:             "CLAVES",
	textSidebarActions:          "OPERACIONES",
	textNavKeyring:              "Claves",
	textNavEncrypt:              "Cifrar",
	textNavDecrypt:              "Descifrar",
	textNavSign:                 "Firmar",
	textNavVerify:               "Verificar",
	textPreferences:             "Preferencias",
	textLockNow:                 "Bloquear ahora",
	textMenuFile:                "Archivo",
	textMenuKeys:                "Claves",
	textMenuHelp:                "Ayuda",
	textMenuNewKey:              "Generar nueva clave...",
	textMenuImportKey:           "Importar clave...",
	textMenuBackup:              "Crear copia de seguridad...",
	textMenuRestore:             "Restaurar copia de seguridad...",
	textMenuEncryptClipboard:    "Cifrar portapapeles",
	textMenuDecryptClipboard:    "Descifrar portapapeles",
	textMenuQuit:                "Salir",
	textMenuSearch:              "Buscar en servidor...",
	textMenuLock:                "Bloquear sesión",
	textMenuAbout:               "Acerca de PGP Client",
	textStatusReady:             "Listo",
	textStatusReveal:            "Mostrar",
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
	textStatusFinderSync:        "Finder Sync: %s",
	textActionCancel:            "Cancelar",
	textFilePickerChoose:        "Elegir...",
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
	textSettingsTitle:           "Preferencias",
	textSettingsSave:            "Guardar",
	textSettingsCancel:          "Cancelar",
	textSettingsSaved:           "Preferencias guardadas",
	textSettingsGeneral:         "General",
	textSettingsLanguage:        "Idioma",
	textSettingsEncryption:      "Cifrado",
	textSettingsDefaultAlg:      "Algoritmo predeterminado",
	textSettingsDefaultSize:     "Tamaño de clave predeterminado",
	textSettingsDefaultExp:      "Vencimiento predeterminado (días)",
	textSettingsDefaultArmor:    "Usar ASCII armor de forma predeterminada",
	textSettingsSecurity:        "Seguridad",
	textSettingsRemember:        "Sugerir guardar contraseñas en el almacén del sistema",
	textSettingsCache:           "Caché de contraseña (min)",
	textSettingsVault:           "Almacén de contraseñas",
	textSettingsClearVaultMsg:   "Eliminar todas las contraseñas guardadas del almacén del sistema",
	textSettingsClearVault:      "Vaciar almacén",
	textSettingsClearVaultTitle: "Vaciar almacén",
	textSettingsClearVaultConf:  "Esto eliminará todas las contraseñas guardadas del almacén del sistema. Tendrás que introducirlas de nuevo al usar tus claves.",
	textSettingsVaultCleared:    "Contraseñas guardadas eliminadas",
	textSettingsConfirmDel:      "Confirmar antes de eliminar claves",
	textSettingsWarnTrust:       "Advertir sobre destinatarios sin confianza local",
	textSettingsInterface:       "Interfaz",
	textSettingsShowFullID:      "Mostrar ID de clave completo",
	textSettingsNetwork:         "Red y copia de seguridad",
	textSettingsKeyserver:       "Servidor de claves",
	textSettingsEnabledServers:  "Servidores de claves activos",
	textSettingsDefaultServer:   "Servidor predeterminado",
	textSettingsServer:          "Servidor",
	textSettingsServerTimeout:   "Tiempo límite (s)",
	textSettingsInsecureFor:     "Permitir HKP/HTTP para %s",
	textSettingsInsecureHTTP:    "Permitir búsqueda y actualización HKP/HTTP",
	textSettingsBackup:          "Copia de seguridad",
	textSettingsBackupEnable:    "Activar recordatorios de copia de seguridad",
	textSettingsBackupNotify:    "PGP Client solo solicita permiso de notificación cuando los recordatorios de copia de seguridad están activados.",
	textSettingsBackupDays:      "Recordatorio (días)",
	textSettingsErrExpiry:       "vencimiento predeterminado inválido",
	textSettingsErrCache:        "la caché debe ser de al menos 1 minuto",
	textSettingsErrBackup:       "intervalo de copia de seguridad inválido",
	textSettingsErrTimeout:      "tiempo límite del servidor de claves inválido",
	textKeygenTitle:             "Generar nueva clave",
	textKeygenName:              "Nombre",
	textKeygenNameHelp:          "Nombre completo",
	textKeygenEmail:             "Correo electrónico",
	textKeygenComment:           "Comentario",
	textKeygenOptional:          "Opcional",
	textKeygenAlgorithm:         "Algoritmo",
	textKeygenKeySize:           "Tamaño de clave",
	textKeygenExpiration:        "Vencimiento (días, 0 = nunca)",
	textKeygenPassphrase:        "Contraseña",
	textKeygenRecommended:       "Recomendado",
	textKeygenConfirm:           "Confirmar",
	textKeygenRepeat:            "Repetir la contraseña",
	textKeygenStoreVault:        "Guardar en el almacén del sistema",
	textKeygenStrengthHelp:      "Usa una contraseña larga y única.",
	textKeygenNoPassphrase:      "Sin contraseña: la clave se almacenará sin protección local.",
	textKeygenShort:             "Contraseña corta; usa al menos 12 caracteres.",
	textKeygenReasonable:        "Seguridad razonable; se recomienda una contraseña más larga.",
	textKeygenLong:              "Contraseña larga.",
	textKeygenGenerate:          "Generar",
	textKeygenErrMismatch:       "las contraseñas no coinciden",
	textKeygenErrExpiration:     "vencimiento inválido",
	textKeygenGenerating:        "Generando clave...",
	textKeygenCreated:           "Nueva clave creada",
	textBackupTitle:             "Copia de seguridad",
	textBackupEncrypt:           "Cifrar copia de seguridad con contraseña",
	textBackupPlainWarning:      "Las copias de seguridad sin cifrar contienen claves privadas en texto claro.",
	textBackupPassword:          "Contraseña de copia de seguridad",
	textBackupConfirm:           "Confirmar",
	textBackupContinue:          "Continuar",
	textBackupMismatch:          "las contraseñas no coinciden",
	textBackupCreating:          "Creando copia de seguridad...",
	textBackupCreated:           "Copia de seguridad creada",
	textPaperBackupTitle:        "Copia de seguridad en papel",
	textPaperBackupPrivateKey:   "Clave privada en ASCII armor",
	textPaperBackupWarning:      "Esta copia de seguridad en papel contiene material de clave privada. Guarda las copias impresas y guardadas de forma segura.",
	textPaperBackupGenerated:    "Generado: %s",
	textPaperBackupNoQR:         "El código QR solo se muestra para claves privadas de menos de 2 KB.",
	textPaperBackupPrint:        "Imprimir",
	textPaperBackupPrinting:     "Imprimiendo copia de seguridad en papel...",
	textPaperBackupPrinted:      "Copia de seguridad en papel enviada a la impresora",
	textPaperBackupPrintNoSys:   "La impresión no está disponible en este sistema",
	textPaperBackupSave:         "Guardar texto...",
	textPaperBackupSaved:        "Copia de seguridad en papel guardada",
	textKeyringLoadError:        "No se pudieron cargar las claves: %s",
	textKeyringSearch:           "Buscar claves...",
	textKeyringFilterAll:        "Todas",
	textKeyringFilterSecret:     "Secretas",
	textKeyringFilterPublic:     "Públicas",
	textKeyringFilterInvalid:    "Inválidas",
	textKeyringSortName:         "Nombre",
	textKeyringSortCreated:      "Creadas",
	textKeyringSortKeyID:        "ID de clave",
	textKeyringSelectKey:        "Selecciona una clave",
	textKeyringNew:              "Nueva",
	textKeyringImport:           "Importar",
	textKeyringServer:           "Servidor",
	textKeyringRefresh:          "Actualizar",
	textKeyringCountFormat:      "%d clave(s) en tu llavero local",
	textKeyringNoKeys:           "Sin claves",
	textKeyringNoKeysHelp:       "Genera una clave RSA o importa un certificado OpenPGP.",
	textKeyringGenerateKey:      "Generar clave",
	textTabMessage:              "Mensaje",
	textTabFile:                 "Archivo",
	textEncryptSubtitle:         "Protege un mensaje o archivo para uno o más destinatarios",
	textRecipientsTitle:         "Destinatarios",
	textRecipientsNoKeys:        "No hay claves adecuadas para cifrar",
	textRecipientsImportFirst:   "Importa la clave pública del destinatario o usa cifrado con contraseña.",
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
	textEncryptBatchFiles:       "Archivos compartidos",
	textEncryptBatchDestination: "Los archivos cifrados se escribirán junto a cada archivo original.",
	textEncryptBatchButton:      "Cifrar archivos",
	textEncryptBatchDone:        "Archivos cifrados: %d",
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
	textDecryptBatchFiles:       "Archivos para descifrar",
	textDecryptBatchDestination: "Los archivos descifrados se guardarán junto a cada archivo cifrado.",
	textDecryptBatchButton:      "Descifrar archivos",
	textDecryptBatchDone:        "Archivos descifrados: %d",
	textSignSubtitle:            "Adjunta una firma criptográfica para probar autoría",
	textSignatureDetached:       "Firma separada",
	textSignatureInline:         "Mensaje firmado",
	textSignatureCleartext:      "Firma en texto claro",
	textSignSecretKey:           "Clave de firma",
	textSignContent:             "Contenido",
	textSignSignature:           "Firma",
	textSignInputHelp:           "Texto o mensaje para firmar",
	textSignOutputHelp:          "La firma aparecerá aquí",
	textSignButton:              "Firmar",
	textSignRunning:             "Firmando...",
	textSignDone:                "Firma creada",
	textSignFileArmor:           "ASCII armor",
	textSignFileButton:          "Firmar archivo",
	textSignFileRunning:         "Firmando archivo...",
	textSignFileDone:            "Archivo firmado: ",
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
	textClipboardEmpty:          "El portapapeles está vacío",
	textClipboardEncrypted:      "Portapapeles cifrado",
	textClipboardDecrypted:      "Portapapeles descifrado",
	textPassphrasePlaceholder:   "Contraseña",
	textPassphraseRemember:      "Guardar en el almacén del sistema",
	textPassphraseUnlockLabel:   "Desbloquear %s",
	textPassphraseRequired:      "Contraseña requerida",
	textPassphraseUnlock:        "Desbloquear",
	textSignatureValid:          "Firma válida",
	textSignatureNotValidated:   "Firma no validada: ",
	textOperationCopy:           "Copiar",
	textOperationSave:           "Guardar...",
	textOperationNoSignature:    "Sin firma",
	textOperationFile:           "Archivo",
	textOperationDestination:    "Destino",
	textOperationNoVerification: "No se realizó verificación",
	textOperationFormat:         "Formato",
	textOperationInput:          "Entrada",
	textOperationOutput:         "Salida",
	textOperationResult:         "Resultado",
	textKeydetailsPublic:        "Pública",
	textKeydetailsPrivate:       "Privada",
	textKeydetailsSecret:        "Clave secreta",
	textKeydetailsProtected:     "Clave secreta protegida",
	textKeydetailsDelete:        "Eliminar",
	textKeydetailsKeyID:         "ID de clave",
	textKeydetailsCreated:       "Creada",
	textKeydetailsAlgorithm:     "Algoritmo",
	textKeydetailsExpires:       "Vence",
	textKeydetailsNever:         "Nunca",
	textKeydetailsCopy:          "Copiar",
	textKeydetailsCopied:        "Huella digital copiada",
	textKeydetailsCompare:       "Comparar",
	textKeydetailsFingerprint:   "Huella digital",
	textKeydetailsPaperBackup:   "Copia en papel...",
	textKeydetailsNoIDs:         "No hay identidades disponibles",
	textTrustUnknown:            "Desconocida",
	textTrustNever:              "Nunca confiar",
	textTrustMarginal:           "Confianza marginal",
	textTrustFull:               "Confianza completa",
	textTrustUltimate:           "Confianza definitiva",
	textKeydetailsTrustSaved:    "Nivel de confianza actualizado",
	textKeydetailsVerified:      "Huella digital verificada fuera de banda",
	textKeydetailsVerifySaved:   "Estado de verificación actualizado",
	textKeydetailsManual:        "comparación manual",
	textKeydetailsLocalTrust:    "Confianza local",
	textKeydetailsRevoked:       "Esta clave fue revocada",
	textKeydetailsExpired:       "Esta clave ha vencido",
	textKeydetailsUsable:        "Certificado utilizable",
	textKeydetailsEncryption:    "Cifrado",
	textKeydetailsVerification:  "Verificación",
	textKeydetailsStatus:        "Estado",
	textKeydetailsAvailable:     "Disponible",
	textKeydetailsUnavailable:   "No disponible",
	textKeydetailsSent:          "Clave pública enviada al servidor",
	textKeydetailsPublish:       "Publicar en servidor",
	textKeydetailsPublishing:    "Publicando clave pública...",
	textKeydetailsRefreshed:     "Clave actualizada desde el servidor",
	textKeydetailsRefresh:       "Actualizar desde servidor",
	textKeydetailsRefreshing:    "Actualizando clave...",
	textKeydetailsEditExp:       "Editar vencimiento...",
	textKeydetailsManageRev:     "Gestionar revocación...",
	textKeydetailsRevoke:        "Revocar clave...",
	textKeydetailsActions:       "Acciones avanzadas",
	textKeydetailsIdentities:    "Identidades",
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
})

var frenchText = mergedText(map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "Boîte à outils OpenPGP",
	textSidebarKeys:             "CLÉS",
	textSidebarActions:          "OPÉRATIONS",
	textNavKeyring:              "Trousseau",
	textNavEncrypt:              "Chiffrer",
	textNavDecrypt:              "Déchiffrer",
	textNavSign:                 "Signer",
	textNavVerify:               "Vérifier",
	textPreferences:             "Préférences",
	textLockNow:                 "Verrouiller maintenant",
	textMenuFile:                "Fichier",
	textMenuKeys:                "Clés",
	textMenuHelp:                "Aide",
	textMenuNewKey:              "Générer une nouvelle clé...",
	textMenuImportKey:           "Importer une clé...",
	textMenuBackup:              "Créer une sauvegarde...",
	textMenuRestore:             "Restaurer une sauvegarde...",
	textMenuEncryptClipboard:    "Chiffrer le presse-papiers",
	textMenuDecryptClipboard:    "Déchiffrer le presse-papiers",
	textMenuQuit:                "Quitter",
	textMenuSearch:              "Rechercher sur un serveur...",
	textMenuLock:                "Verrouiller la session",
	textMenuAbout:               "À propos de PGP Client",
	textStatusReady:             "Prêt",
	textStatusReveal:            "Afficher",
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
	textStatusFinderSync:        "Finder Sync : %s",
	textActionCancel:            "Annuler",
	textFilePickerChoose:        "Choisir...",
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
	textSettingsTitle:           "Préférences",
	textSettingsSave:            "Enregistrer",
	textSettingsCancel:          "Annuler",
	textSettingsSaved:           "Préférences enregistrées",
	textSettingsGeneral:         "Général",
	textSettingsLanguage:        "Langue",
	textSettingsEncryption:      "Chiffrement",
	textSettingsDefaultAlg:      "Algorithme par défaut",
	textSettingsDefaultSize:     "Taille de clé par défaut",
	textSettingsDefaultExp:      "Expiration par défaut (jours)",
	textSettingsDefaultArmor:    "Utiliser l'armure ASCII par défaut",
	textSettingsSecurity:        "Sécurité",
	textSettingsRemember:        "Suggérer l'enregistrement des phrases secrètes dans le coffre système",
	textSettingsCache:           "Cache de phrase secrète (min)",
	textSettingsVault:           "Coffre de phrases secrètes",
	textSettingsClearVaultMsg:   "Supprimer toutes les phrases secrètes enregistrées du coffre système",
	textSettingsClearVault:      "Vider le coffre",
	textSettingsClearVaultTitle: "Vider le coffre",
	textSettingsClearVaultConf:  "Cela supprimera toutes les phrases secrètes enregistrées du coffre système. Vous devrez les saisir à nouveau lors de l'utilisation de vos clés.",
	textSettingsVaultCleared:    "Phrases secrètes enregistrées supprimées",
	textSettingsConfirmDel:      "Confirmer avant de supprimer des clés",
	textSettingsWarnTrust:       "Avertir pour les destinataires sans confiance locale",
	textSettingsInterface:       "Interface",
	textSettingsShowFullID:      "Afficher l'ID de clé complet",
	textSettingsNetwork:         "Réseau et sauvegarde",
	textSettingsKeyserver:       "Serveur de clés",
	textSettingsEnabledServers:  "Serveurs de clés actifs",
	textSettingsDefaultServer:   "Serveur par défaut",
	textSettingsServer:          "Serveur",
	textSettingsServerTimeout:   "Délai d'attente (s)",
	textSettingsInsecureFor:     "Autoriser HKP/HTTP pour %s",
	textSettingsInsecureHTTP:    "Autoriser la recherche et l'actualisation HKP/HTTP",
	textSettingsBackup:          "Sauvegarde",
	textSettingsBackupEnable:    "Activer les rappels de sauvegarde",
	textSettingsBackupNotify:    "PGP Client demande l'autorisation de notification uniquement lorsque les rappels de sauvegarde sont activés.",
	textSettingsBackupDays:      "Rappel (jours)",
	textSettingsErrExpiry:       "expiration par défaut invalide",
	textSettingsErrCache:        "le cache doit être d'au moins 1 minute",
	textSettingsErrBackup:       "intervalle de sauvegarde invalide",
	textSettingsErrTimeout:      "délai d'attente du serveur de clés invalide",
	textKeygenTitle:             "Générer une nouvelle clé",
	textKeygenName:              "Nom",
	textKeygenNameHelp:          "Nom complet",
	textKeygenEmail:             "E-mail",
	textKeygenComment:           "Commentaire",
	textKeygenOptional:          "Facultatif",
	textKeygenAlgorithm:         "Algorithme",
	textKeygenKeySize:           "Taille de clé",
	textKeygenExpiration:        "Expiration (jours, 0 = jamais)",
	textKeygenPassphrase:        "Phrase secrète",
	textKeygenRecommended:       "Recommandé",
	textKeygenConfirm:           "Confirmer",
	textKeygenRepeat:            "Répéter la phrase secrète",
	textKeygenStoreVault:        "Enregistrer dans le coffre système",
	textKeygenStrengthHelp:      "Utilisez une phrase secrète longue et unique.",
	textKeygenNoPassphrase:      "Aucune phrase secrète: la clé sera stockée sans protection locale.",
	textKeygenShort:             "Phrase secrète courte; utilisez au moins 12 caractères.",
	textKeygenReasonable:        "Sécurité raisonnable; une phrase secrète plus longue est recommandée.",
	textKeygenLong:              "Phrase secrète longue.",
	textKeygenGenerate:          "Générer",
	textKeygenErrMismatch:       "les phrases secrètes ne correspondent pas",
	textKeygenErrExpiration:     "expiration invalide",
	textKeygenGenerating:        "Génération de la clé...",
	textKeygenCreated:           "Nouvelle clé créée",
	textBackupTitle:             "Sauvegarde",
	textBackupEncrypt:           "Chiffrer la sauvegarde avec un mot de passe",
	textBackupPlainWarning:      "Les sauvegardes non chiffrées contiennent des clés privées en clair.",
	textBackupPassword:          "Mot de passe de sauvegarde",
	textBackupConfirm:           "Confirmer",
	textBackupContinue:          "Continuer",
	textBackupMismatch:          "les mots de passe ne correspondent pas",
	textBackupCreating:          "Création de la sauvegarde...",
	textBackupCreated:           "Sauvegarde créée",
	textPaperBackupTitle:        "Sauvegarde papier de clé",
	textPaperBackupPrivateKey:   "Clé privée en armure ASCII",
	textPaperBackupWarning:      "Cette sauvegarde papier contient du matériel de clé privée. Conservez les copies imprimées et enregistrées en lieu sûr.",
	textPaperBackupGenerated:    "Généré: %s",
	textPaperBackupNoQR:         "Le code QR n'est affiché que pour les clés privées de moins de 2 KB.",
	textPaperBackupPrint:        "Imprimer",
	textPaperBackupPrinting:     "Impression de la sauvegarde papier...",
	textPaperBackupPrinted:      "Sauvegarde papier envoyée à l'imprimante",
	textPaperBackupPrintNoSys:   "L'impression n'est pas disponible sur ce système",
	textPaperBackupSave:         "Enregistrer le texte...",
	textPaperBackupSaved:        "Sauvegarde papier enregistrée",
	textKeyringLoadError:        "Échec du chargement des clés: %s",
	textKeyringSearch:           "Rechercher des clés...",
	textKeyringFilterAll:        "Toutes",
	textKeyringFilterSecret:     "Secrètes",
	textKeyringFilterPublic:     "Publiques",
	textKeyringFilterInvalid:    "Invalides",
	textKeyringSortName:         "Nom",
	textKeyringSortCreated:      "Créées",
	textKeyringSortKeyID:        "ID de clé",
	textKeyringSelectKey:        "Sélectionnez une clé",
	textKeyringNew:              "Nouvelle",
	textKeyringImport:           "Importer",
	textKeyringServer:           "Serveur",
	textKeyringRefresh:          "Actualiser",
	textKeyringCountFormat:      "%d clé(s) dans votre trousseau local",
	textKeyringNoKeys:           "Aucune clé",
	textKeyringNoKeysHelp:       "Générez une clé RSA ou importez un certificat OpenPGP.",
	textKeyringGenerateKey:      "Générer une clé",
	textTabMessage:              "Message",
	textTabFile:                 "Fichier",
	textEncryptSubtitle:         "Protéger un message ou un fichier pour un ou plusieurs destinataires",
	textRecipientsTitle:         "Destinataires",
	textRecipientsNoKeys:        "Aucune clé adaptée au chiffrement",
	textRecipientsImportFirst:   "Importez la clé publique du destinataire ou utilisez le chiffrement par mot de passe.",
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
	textEncryptBatchFiles:       "Fichiers partagés",
	textEncryptBatchDestination: "Les fichiers chiffrés seront écrits à côté de chaque fichier d'origine.",
	textEncryptBatchButton:      "Chiffrer les fichiers",
	textEncryptBatchDone:        "Fichiers chiffrés: %d",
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
	textDecryptBatchFiles:       "Fichiers à déchiffrer",
	textDecryptBatchDestination: "Les fichiers déchiffrés seront enregistrés à côté de chaque fichier chiffré.",
	textDecryptBatchButton:      "Déchiffrer les fichiers",
	textDecryptBatchDone:        "Fichiers déchiffrés: %d",
	textSignSubtitle:            "Ajouter une signature cryptographique pour prouver l'origine",
	textSignatureDetached:       "Signature détachée",
	textSignatureInline:         "Message signé",
	textSignatureCleartext:      "Signature en clair",
	textSignSecretKey:           "Clé de signature",
	textSignContent:             "Contenu",
	textSignSignature:           "Signature",
	textSignInputHelp:           "Texte ou message à signer",
	textSignOutputHelp:          "La signature apparaîtra ici",
	textSignButton:              "Signer",
	textSignRunning:             "Signature...",
	textSignDone:                "Signature créée",
	textSignFileArmor:           "Armure ASCII",
	textSignFileButton:          "Signer le fichier",
	textSignFileRunning:         "Signature du fichier...",
	textSignFileDone:            "Fichier signé: ",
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
	textClipboardEmpty:          "Le presse-papiers est vide",
	textClipboardEncrypted:      "Presse-papiers chiffré",
	textClipboardDecrypted:      "Presse-papiers déchiffré",
	textPassphrasePlaceholder:   "Phrase secrète",
	textPassphraseRemember:      "Enregistrer dans le coffre système",
	textPassphraseUnlockLabel:   "Déverrouiller %s",
	textPassphraseRequired:      "Phrase secrète requise",
	textPassphraseUnlock:        "Déverrouiller",
	textSignatureValid:          "Signature valide",
	textSignatureNotValidated:   "Signature non validée: ",
	textOperationCopy:           "Copier",
	textOperationSave:           "Enregistrer...",
	textOperationNoSignature:    "Aucune signature",
	textOperationFile:           "Fichier",
	textOperationDestination:    "Destination",
	textOperationNoVerification: "Aucune vérification effectuée",
	textOperationFormat:         "Format",
	textOperationInput:          "Entrée",
	textOperationOutput:         "Sortie",
	textOperationResult:         "Résultat",
	textKeydetailsPublic:        "Publique",
	textKeydetailsPrivate:       "Privée",
	textKeydetailsSecret:        "Clé secrète",
	textKeydetailsProtected:     "Clé secrète protégée",
	textKeydetailsDelete:        "Supprimer",
	textKeydetailsKeyID:         "ID de clé",
	textKeydetailsCreated:       "Créée",
	textKeydetailsAlgorithm:     "Algorithme",
	textKeydetailsExpires:       "Expire",
	textKeydetailsNever:         "Jamais",
	textKeydetailsCopy:          "Copier",
	textKeydetailsCopied:        "Empreinte copiée",
	textKeydetailsCompare:       "Comparer",
	textKeydetailsFingerprint:   "Empreinte",
	textKeydetailsPaperBackup:   "Sauvegarde papier...",
	textKeydetailsNoIDs:         "Aucune identité disponible",
	textTrustUnknown:            "Inconnu",
	textTrustNever:              "Ne jamais faire confiance",
	textTrustMarginal:           "Confiance marginale",
	textTrustFull:               "Confiance complète",
	textTrustUltimate:           "Confiance ultime",
	textKeydetailsTrustSaved:    "Niveau de confiance mis à jour",
	textKeydetailsVerified:      "Empreinte vérifiée hors bande",
	textKeydetailsVerifySaved:   "État de vérification mis à jour",
	textKeydetailsManual:        "comparaison manuelle",
	textKeydetailsLocalTrust:    "Confiance locale",
	textKeydetailsRevoked:       "Cette clé a été révoquée",
	textKeydetailsExpired:       "Cette clé a expiré",
	textKeydetailsUsable:        "Certificat utilisable",
	textKeydetailsEncryption:    "Chiffrement",
	textKeydetailsVerification:  "Vérification",
	textKeydetailsStatus:        "État",
	textKeydetailsAvailable:     "Disponible",
	textKeydetailsUnavailable:   "Indisponible",
	textKeydetailsSent:          "Clé publique envoyée au serveur",
	textKeydetailsPublish:       "Publier sur le serveur",
	textKeydetailsPublishing:    "Publication de la clé publique...",
	textKeydetailsRefreshed:     "Clé actualisée depuis le serveur",
	textKeydetailsRefresh:       "Actualiser depuis le serveur",
	textKeydetailsRefreshing:    "Actualisation de la clé...",
	textKeydetailsEditExp:       "Modifier l'expiration...",
	textKeydetailsManageRev:     "Gérer la révocation...",
	textKeydetailsRevoke:        "Révoquer la clé...",
	textKeydetailsActions:       "Actions avancées",
	textKeydetailsIdentities:    "Identités",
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
})

var simplifiedChineseText = mergedText(map[string]string{
	textAppTitle:                "PGP Client",
	textAppSubtitle:             "OpenPGP 工具箱",
	textSidebarKeys:             "密钥",
	textSidebarActions:          "操作",
	textNavKeyring:              "密钥环",
	textNavEncrypt:              "加密",
	textNavDecrypt:              "解密",
	textNavSign:                 "签名",
	textNavVerify:               "验证",
	textPreferences:             "偏好设置",
	textLockNow:                 "立即锁定",
	textMenuFile:                "文件",
	textMenuKeys:                "密钥",
	textMenuHelp:                "帮助",
	textMenuNewKey:              "生成新密钥...",
	textMenuImportKey:           "导入密钥...",
	textMenuBackup:              "创建备份...",
	textMenuRestore:             "恢复备份...",
	textMenuEncryptClipboard:    "加密剪贴板",
	textMenuDecryptClipboard:    "解密剪贴板",
	textMenuQuit:                "退出",
	textMenuSearch:              "搜索服务器...",
	textMenuLock:                "锁定会话",
	textMenuAbout:               "关于 PGP Client",
	textStatusReady:             "就绪",
	textStatusReveal:            "显示",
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
	textStatusFinderSync:        "Finder Sync：%s",
	textActionCancel:            "取消",
	textFilePickerChoose:        "选择...",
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
	textSettingsTitle:           "偏好设置",
	textSettingsSave:            "保存",
	textSettingsCancel:          "取消",
	textSettingsSaved:           "偏好设置已保存",
	textSettingsGeneral:         "通用",
	textSettingsLanguage:        "语言",
	textSettingsEncryption:      "加密",
	textSettingsDefaultAlg:      "默认算法",
	textSettingsDefaultSize:     "默认密钥大小",
	textSettingsDefaultExp:      "默认过期时间（天）",
	textSettingsDefaultArmor:    "默认使用 ASCII 装甲",
	textSettingsSecurity:        "安全",
	textSettingsRemember:        "建议将密码短语存储在系统保险库中",
	textSettingsCache:           "密码短语缓存（分钟）",
	textSettingsVault:           "密码短语保险库",
	textSettingsClearVaultMsg:   "从系统保险库中清除所有已存储的密码短语",
	textSettingsClearVault:      "清空保险库",
	textSettingsClearVaultTitle: "清空保险库",
	textSettingsClearVaultConf:  "这将从系统保险库中删除所有已存储的密码短语。使用密钥时需要重新输入。",
	textSettingsVaultCleared:    "已清除存储的密码短语",
	textSettingsConfirmDel:      "删除密钥前确认",
	textSettingsWarnTrust:       "对没有本地信任的收件人发出警告",
	textSettingsInterface:       "界面",
	textSettingsShowFullID:      "显示完整密钥 ID",
	textSettingsNetwork:         "网络和备份",
	textSettingsKeyserver:       "密钥服务器",
	textSettingsEnabledServers:  "已启用的密钥服务器",
	textSettingsDefaultServer:   "默认服务器",
	textSettingsServer:          "服务器",
	textSettingsServerTimeout:   "超时（秒）",
	textSettingsInsecureFor:     "允许 %s 使用 HKP/HTTP",
	textSettingsInsecureHTTP:    "允许 HKP/HTTP 搜索和刷新",
	textSettingsBackup:          "备份",
	textSettingsBackupEnable:    "启用备份提醒",
	textSettingsBackupNotify:    "PGP Client 仅在启用备份提醒时请求通知权限。",
	textSettingsBackupDays:      "提醒（天）",
	textSettingsErrExpiry:       "默认过期时间无效",
	textSettingsErrCache:        "缓存必须至少为 1 分钟",
	textSettingsErrBackup:       "备份间隔无效",
	textSettingsErrTimeout:      "密钥服务器超时无效",
	textKeygenTitle:             "生成新密钥",
	textKeygenName:              "姓名",
	textKeygenNameHelp:          "全名",
	textKeygenEmail:             "电子邮件",
	textKeygenComment:           "备注",
	textKeygenOptional:          "可选",
	textKeygenAlgorithm:         "算法",
	textKeygenKeySize:           "密钥大小",
	textKeygenExpiration:        "过期时间（天，0 = 永不过期）",
	textKeygenPassphrase:        "密码短语",
	textKeygenRecommended:       "推荐",
	textKeygenConfirm:           "确认",
	textKeygenRepeat:            "再次输入密码短语",
	textKeygenStoreVault:        "存储在系统保险库中",
	textKeygenStrengthHelp:      "使用长且唯一的密码短语。",
	textKeygenNoPassphrase:      "无密码短语：密钥将不受本地保护地存储。",
	textKeygenShort:             "密码短语过短；请至少使用 12 个字符。",
	textKeygenReasonable:        "强度尚可；建议使用更长的密码短语。",
	textKeygenLong:              "密码短语较长。",
	textKeygenGenerate:          "生成",
	textKeygenErrMismatch:       "密码短语不匹配",
	textKeygenErrExpiration:     "过期时间无效",
	textKeygenGenerating:        "正在生成密钥...",
	textKeygenCreated:           "已创建新密钥",
	textBackupTitle:             "备份",
	textBackupEncrypt:           "使用密码加密备份",
	textBackupPlainWarning:      "未加密的备份以明文包含私钥。",
	textBackupPassword:          "备份密码",
	textBackupConfirm:           "确认",
	textBackupContinue:          "继续",
	textBackupMismatch:          "密码不匹配",
	textBackupCreating:          "正在创建备份...",
	textBackupCreated:           "已创建备份",
	textPaperBackupTitle:        "纸质密钥备份",
	textPaperBackupPrivateKey:   "私钥 ASCII 装甲",
	textPaperBackupWarning:      "这份纸质备份包含私钥材料。请安全保存打印和已保存的副本。",
	textPaperBackupGenerated:    "生成时间：%s",
	textPaperBackupNoQR:         "只有小于 2 KB 的私钥会显示二维码。",
	textPaperBackupPrint:        "打印",
	textPaperBackupPrinting:     "正在打印纸质备份...",
	textPaperBackupPrinted:      "纸质备份已发送到打印机",
	textPaperBackupPrintNoSys:   "此系统不支持打印",
	textPaperBackupSave:         "保存文本...",
	textPaperBackupSaved:        "已保存纸质备份",
	textKeyringLoadError:        "加载密钥失败：%s",
	textKeyringSearch:           "搜索密钥...",
	textKeyringFilterAll:        "全部",
	textKeyringFilterSecret:     "私钥",
	textKeyringFilterPublic:     "公钥",
	textKeyringFilterInvalid:    "无效",
	textKeyringSortName:         "名称",
	textKeyringSortCreated:      "创建时间",
	textKeyringSortKeyID:        "密钥 ID",
	textKeyringSelectKey:        "选择一个密钥",
	textKeyringNew:              "新建",
	textKeyringImport:           "导入",
	textKeyringServer:           "服务器",
	textKeyringRefresh:          "刷新",
	textKeyringCountFormat:      "本地密钥环中有 %d 个密钥",
	textKeyringNoKeys:           "没有密钥",
	textKeyringNoKeysHelp:       "生成 RSA 密钥或导入 OpenPGP 证书。",
	textKeyringGenerateKey:      "生成密钥",
	textTabMessage:              "消息",
	textTabFile:                 "文件",
	textEncryptSubtitle:         "为一个或多个收件人保护消息或文件",
	textRecipientsTitle:         "收件人",
	textRecipientsNoKeys:        "没有适合加密的密钥",
	textRecipientsImportFirst:   "导入收件人的公钥或使用密码加密。",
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
	textEncryptBatchFiles:       "共享文件",
	textEncryptBatchDestination: "加密文件将写入每个原始文件旁边。",
	textEncryptBatchButton:      "加密文件",
	textEncryptBatchDone:        "已加密文件：%d",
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
	textDecryptBatchFiles:       "要解密的文件",
	textDecryptBatchDestination: "解密后的文件将写入每个加密文件旁边。",
	textDecryptBatchButton:      "解密文件",
	textDecryptBatchDone:        "已解密文件：%d",
	textSignSubtitle:            "附加加密签名以证明作者身份",
	textSignatureDetached:       "分离签名",
	textSignatureInline:         "已签名消息",
	textSignatureCleartext:      "明文签名",
	textSignSecretKey:           "签名密钥",
	textSignContent:             "内容",
	textSignSignature:           "签名",
	textSignInputHelp:           "要签名的文本或消息",
	textSignOutputHelp:          "签名将显示在这里",
	textSignButton:              "签名",
	textSignRunning:             "正在签名...",
	textSignDone:                "签名已创建",
	textSignFileArmor:           "ASCII 装甲",
	textSignFileButton:          "签名文件",
	textSignFileRunning:         "正在签名文件...",
	textSignFileDone:            "文件已签名：",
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
	textClipboardEmpty:          "剪贴板为空",
	textClipboardEncrypted:      "剪贴板已加密",
	textClipboardDecrypted:      "剪贴板已解密",
	textPassphrasePlaceholder:   "密码短语",
	textPassphraseRemember:      "存储在系统保险库",
	textPassphraseUnlockLabel:   "解锁 %s",
	textPassphraseRequired:      "需要密码短语",
	textPassphraseUnlock:        "解锁",
	textSignatureValid:          "签名有效",
	textSignatureNotValidated:   "签名未验证：",
	textOperationCopy:           "复制",
	textOperationSave:           "保存...",
	textOperationNoSignature:    "无签名",
	textOperationFile:           "文件",
	textOperationDestination:    "目标",
	textOperationNoVerification: "未执行验证",
	textOperationFormat:         "格式",
	textOperationInput:          "输入",
	textOperationOutput:         "输出",
	textOperationResult:         "结果",
	textKeydetailsPublic:        "公钥",
	textKeydetailsPrivate:       "私钥",
	textKeydetailsSecret:        "私钥",
	textKeydetailsProtected:     "受保护的私钥",
	textKeydetailsDelete:        "删除",
	textKeydetailsKeyID:         "密钥 ID",
	textKeydetailsCreated:       "创建时间",
	textKeydetailsAlgorithm:     "算法",
	textKeydetailsExpires:       "过期",
	textKeydetailsNever:         "永不",
	textKeydetailsCopy:          "复制",
	textKeydetailsCopied:        "指纹已复制",
	textKeydetailsCompare:       "比较",
	textKeydetailsFingerprint:   "指纹",
	textKeydetailsPaperBackup:   "纸质备份...",
	textKeydetailsNoIDs:         "没有可用身份",
	textTrustUnknown:            "未知",
	textTrustNever:              "永不信任",
	textTrustMarginal:           "边际信任",
	textTrustFull:               "完全信任",
	textTrustUltimate:           "绝对信任",
	textKeydetailsTrustSaved:    "信任级别已更新",
	textKeydetailsVerified:      "指纹已通过带外方式验证",
	textKeydetailsVerifySaved:   "验证状态已更新",
	textKeydetailsManual:        "手动比较",
	textKeydetailsLocalTrust:    "本地信任",
	textKeydetailsRevoked:       "此密钥已被吊销",
	textKeydetailsExpired:       "此密钥已过期",
	textKeydetailsUsable:        "可用证书",
	textKeydetailsEncryption:    "加密",
	textKeydetailsVerification:  "验证",
	textKeydetailsStatus:        "状态",
	textKeydetailsAvailable:     "可用",
	textKeydetailsUnavailable:   "不可用",
	textKeydetailsSent:          "公钥已发送到服务器",
	textKeydetailsPublish:       "发布到服务器",
	textKeydetailsPublishing:    "正在发布公钥...",
	textKeydetailsRefreshed:     "已从服务器刷新密钥",
	textKeydetailsRefresh:       "从服务器刷新",
	textKeydetailsRefreshing:    "正在刷新密钥...",
	textKeydetailsEditExp:       "编辑过期时间...",
	textKeydetailsManageRev:     "管理吊销...",
	textKeydetailsRevoke:        "吊销密钥...",
	textKeydetailsActions:       "高级操作",
	textKeydetailsIdentities:    "身份",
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
})

type languageOption struct {
	code  string
	label string
}

var supportedLanguages = []languageOption{
	{code: "pt-BR", label: "Português (Brasil)"},
	{code: "en", label: "English"},
	{code: "de", label: "Deutsch"},
	{code: "es", label: "Español"},
	{code: "fr", label: "Français"},
	{code: "zh-Hans", label: "简体中文"},
}

func localize(language, key string) string {
	catalog := catalogForLanguage(language)
	if value, ok := catalog[key]; ok {
		return value
	}
	if value, ok := englishText[key]; ok {
		return value
	}
	return key
}

func catalogForLanguage(language string) map[string]string {
	switch normalizedLanguage(language) {
	case "pt-BR":
		return portugueseText
	case "de":
		return germanText
	case "es":
		return spanishText
	case "fr":
		return frenchText
	case "zh-Hans":
		return simplifiedChineseText
	default:
		return englishText
	}
}

func localizationCatalogs() map[string]map[string]string {
	return map[string]map[string]string{
		"en":      englishText,
		"pt-BR":   portugueseText,
		"de":      germanText,
		"es":      spanishText,
		"fr":      frenchText,
		"zh-Hans": simplifiedChineseText,
	}
}

func languageOptions() []string {
	labels := make([]string, 0, len(supportedLanguages))
	for _, option := range supportedLanguages {
		labels = append(labels, option.label)
	}
	return labels
}

func languageLabel(code string) string {
	normalized := normalizedLanguage(code)
	for _, option := range supportedLanguages {
		if option.code == normalized {
			return option.label
		}
	}
	return "English"
}

func languageCode(label string) string {
	normalized := strings.ToLower(strings.TrimSpace(label))
	for _, option := range supportedLanguages {
		if strings.ToLower(option.label) == normalized {
			return option.code
		}
	}
	return "en"
}

func normalizedLanguage(language string) string {
	normalized := strings.ToLower(strings.TrimSpace(language))
	switch {
	case strings.HasPrefix(normalized, "pt"):
		return "pt-BR"
	case strings.HasPrefix(normalized, "de"):
		return "de"
	case strings.HasPrefix(normalized, "es"):
		return "es"
	case strings.HasPrefix(normalized, "fr"):
		return "fr"
	case strings.HasPrefix(normalized, "zh"):
		return "zh-Hans"
	default:
		return "en"
	}
}

func mergedText(overrides map[string]string) map[string]string {
	catalog := make(map[string]string, len(englishText))
	for key, value := range englishText {
		catalog[key] = value
	}
	for key, value := range overrides {
		catalog[key] = value
	}
	return catalog
}
