package model

import (
	"strings"
	"time"
)

// TrustLevel represents the local trust assigned by the user. It is intentionally
// stored outside the OpenPGP certificate because local trust is application state.
type TrustLevel string

const (
	TrustUnknown  TrustLevel = "unknown"
	TrustNever    TrustLevel = "never"
	TrustMarginal TrustLevel = "marginal"
	TrustFull     TrustLevel = "full"
	TrustUltimate TrustLevel = "ultimate"
)

// KeyMetadata is application-owned state associated with an OpenPGP key.
type KeyMetadata struct {
	Fingerprint        string     `json:"fingerprint"`
	Trust              TrustLevel `json:"trust"`
	Verified           bool       `json:"verified"`
	VerificationMethod string     `json:"verificationMethod,omitempty"`
	VerifiedAt         *time.Time `json:"verifiedAt,omitempty"`
	ImportedAt         time.Time  `json:"importedAt"`
	LastKeyserverSync  *time.Time `json:"lastKeyserverSync,omitempty"`
}

// KeyInfo is the immutable projection used by the UI and CLI.
type KeyInfo struct {
	Fingerprint string
	KeyID       string
	ShortKeyID  string
	Name        string
	Email       string
	Comment     string
	UserIDs     []string
	Algorithm   string
	Bits        int
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	IsPrivate   bool
	IsLocked    bool
	CanEncrypt  bool
	CanVerify   bool
	Expired     bool
	Revoked     bool
	Metadata    KeyMetadata
}

func (k KeyInfo) DisplayName() string {
	if k.Name != "" {
		return k.Name
	}
	if k.Email != "" {
		return k.Email
	}
	return k.ShortKeyID
}

func (k KeyInfo) PrimaryIdentity() string {
	if k.Name != "" && k.Email != "" {
		return k.Name + " <" + k.Email + ">"
	}
	return k.DisplayName()
}

// Settings contains non-secret application preferences.
type Settings struct {
	Language                     string     `json:"language"`
	DefaultArmor                 bool       `json:"defaultArmor"`
	DefaultKeyAlgorithm          string     `json:"defaultKeyAlgorithm"`
	DefaultKeyBits               int        `json:"defaultKeyBits"`
	DefaultExpiryDays            int        `json:"defaultExpiryDays"`
	RememberPassphrases          bool       `json:"rememberPassphrases"`
	PassphraseCacheMinutes       int        `json:"passphraseCacheMinutes"`
	ConfirmBeforeDelete          bool       `json:"confirmBeforeDelete"`
	ShowFullKeyID                bool       `json:"showFullKeyID"`
	EnabledKeyservers            []string   `json:"enabledKeyservers"`
	DefaultKeyserver             string     `json:"defaultKeyserver"`
	KeyserverTimeoutSeconds      int        `json:"keyserverTimeoutSeconds"`
	AllowedInsecureKeyservers    []string   `json:"allowedInsecureKeyservers"`
	AllowInsecureKeyserverLookup bool       `json:"allowInsecureKeyserverLookup"`
	BackupReminderEnabled        bool       `json:"backupReminderEnabled"`
	BackupReminderDays           int        `json:"backupReminderDays"`
	LastBackupAt                 *time.Time `json:"lastBackupAt,omitempty"`
	WarnOnUntrustedRecipient     bool       `json:"warnOnUntrustedRecipient"`
}

func DefaultSettings() Settings {
	return Settings{
		Language:                 "pt-BR",
		DefaultArmor:             true,
		DefaultKeyAlgorithm:      KeyAlgorithmRSA,
		DefaultKeyBits:           3072,
		DefaultExpiryDays:        730,
		RememberPassphrases:      false,
		PassphraseCacheMinutes:   15,
		ConfirmBeforeDelete:      true,
		ShowFullKeyID:            true,
		EnabledKeyservers:        DefaultEnabledKeyservers(),
		DefaultKeyserver:         "https://keys.openpgp.org",
		KeyserverTimeoutSeconds:  DefaultKeyserverTimeoutSeconds,
		BackupReminderDays:       30,
		WarnOnUntrustedRecipient: true,
	}
}

const DefaultKeyserverTimeoutSeconds = 30

type KeyserverPreset struct {
	Name   string
	URL    string
	Secure bool
}

func KeyserverPresets() []KeyserverPreset {
	return []KeyserverPreset{
		{Name: "keys.openpgp.org", URL: "https://keys.openpgp.org", Secure: true},
		{Name: "Ubuntu Keyserver", URL: "https://keyserver.ubuntu.com", Secure: true},
		{Name: "MIT PGP Keyserver", URL: "http://pgp.mit.edu:11371", Secure: false},
	}
}

func DefaultEnabledKeyservers() []string {
	return []string{"https://keys.openpgp.org", "https://keyserver.ubuntu.com"}
}

func NormalizeEnabledKeyservers(values []string) []string {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		keyserver := NormalizeKeyserverURL(value)
		if keyserver == "" || seen[keyserver] {
			continue
		}
		normalized = append(normalized, keyserver)
		seen[keyserver] = true
	}
	if len(normalized) == 0 {
		return DefaultEnabledKeyservers()
	}
	return normalized
}

func NormalizeKeyserverURL(value string) string {
	return strings.TrimSuffix(strings.TrimSpace(value), "/")
}

func KeyserverURLIsEnabled(enabled []string, rawURL string) bool {
	keyserver := NormalizeKeyserverURL(rawURL)
	for _, enabledKeyserver := range NormalizeEnabledKeyservers(enabled) {
		if enabledKeyserver == keyserver {
			return true
		}
	}
	return false
}

func KeyserverURLIsPreset(rawURL string) bool {
	keyserver := NormalizeKeyserverURL(rawURL)
	for _, preset := range KeyserverPresets() {
		if preset.URL == keyserver {
			return true
		}
	}
	return false
}

func KeyserverURLIsInsecure(rawURL string) bool {
	return strings.HasPrefix(strings.ToLower(NormalizeKeyserverURL(rawURL)), "http://")
}

func NormalizeAllowedInsecureKeyservers(values []string) []string {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		keyserver := NormalizeKeyserverURL(value)
		if keyserver == "" || !KeyserverURLIsInsecure(keyserver) || seen[keyserver] {
			continue
		}
		normalized = append(normalized, keyserver)
		seen[keyserver] = true
	}
	return normalized
}

func KeyserverURLIsInsecureAllowed(allowed []string, rawURL string) bool {
	keyserver := NormalizeKeyserverURL(rawURL)
	if keyserver == "" {
		return false
	}
	for _, allowedKeyserver := range NormalizeAllowedInsecureKeyservers(allowed) {
		if allowedKeyserver == keyserver {
			return true
		}
	}
	return false
}

func PreferredDefaultKeyserver(enabled []string) string {
	enabled = NormalizeEnabledKeyservers(enabled)
	for _, keyserver := range enabled {
		if strings.HasPrefix(strings.ToLower(keyserver), "https://") {
			return keyserver
		}
	}
	return enabled[0]
}

func SupportedKeyserverTimeoutSeconds() []int {
	return []int{15, 30, 60, 90}
}

func SupportsKeyserverTimeoutSeconds(seconds int) bool {
	for _, supported := range SupportedKeyserverTimeoutSeconds() {
		if seconds == supported {
			return true
		}
	}
	return false
}

const (
	KeyAlgorithmRSA   = "RSA"
	KeyAlgorithmECDSA = "ECDSA"
	KeyAlgorithmEdDSA = "EdDSA"
)

func CanonicalKeyAlgorithm(algorithm string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(algorithm)) {
	case "RSA":
		return KeyAlgorithmRSA, true
	case "ECDSA":
		return KeyAlgorithmECDSA, true
	case "EDDSA", "ED25519":
		return KeyAlgorithmEdDSA, true
	default:
		return "", false
	}
}

func NormalizeDefaultKeyAlgorithm(algorithm string) string {
	if canonical, ok := CanonicalKeyAlgorithm(algorithm); ok {
		return canonical
	}
	return KeyAlgorithmRSA
}

func DefaultKeyBitsForAlgorithm(algorithm string) int {
	switch NormalizeDefaultKeyAlgorithm(algorithm) {
	case KeyAlgorithmECDSA, KeyAlgorithmEdDSA:
		return 256
	default:
		return 3072
	}
}

func SupportedKeyBitsForAlgorithm(algorithm string) []int {
	switch NormalizeDefaultKeyAlgorithm(algorithm) {
	case KeyAlgorithmECDSA:
		return []int{256, 384, 521}
	case KeyAlgorithmEdDSA:
		return []int{256}
	default:
		return []int{2048, 3072, 4096}
	}
}

func SupportsKeyBitsForAlgorithm(algorithm string, bits int) bool {
	for _, supported := range SupportedKeyBitsForAlgorithm(algorithm) {
		if bits == supported {
			return true
		}
	}
	return false
}

// KeyGenerationRequest defines a new OpenPGP key.
type KeyGenerationRequest struct {
	Algorithm      string
	Name           string
	Email          string
	Comment        string
	Bits           int
	ExpiryDays     int
	Passphrase     []byte
	RememberSecret bool
}

// KeyExportRequest selects which key material and encoding to export.
type KeyExportRequest struct {
	Fingerprint      string
	IncludeSecretKey bool
	Armor            bool
}

// EncryptRequest defines public-key or password-based encryption.
type EncryptRequest struct {
	Plaintext             []byte
	RecipientFingerprints []string
	Password              []byte
	SignerFingerprint     string
	SignerPassphrase      []byte
	Armor                 bool
	Compress              bool
	UTF8                  bool
}

// DecryptRequest defines decryption and optional embedded-signature verification.
type DecryptRequest struct {
	Ciphertext  []byte
	Passphrases map[string][]byte
	Password    []byte
	UTF8        bool
}

// DecryptResult contains plaintext and signature information.
type DecryptResult struct {
	Plaintext         []byte
	Filename          string
	SignaturePresent  bool
	SignatureValid    bool
	SignatureError    string
	SignerKeyID       string
	SignatureTime     *time.Time
	RecipientKeyIDs   []string
	UsedSymmetricMode bool
}

type SignatureMode string

const (
	SignatureDetached  SignatureMode = "detached"
	SignatureInline    SignatureMode = "inline"
	SignatureCleartext SignatureMode = "cleartext"
)

type SignRequest struct {
	Data              []byte
	SignerFingerprint string
	Passphrase        []byte
	Mode              SignatureMode
	Armor             bool
	UTF8              bool
}

type VerifyRequest struct {
	Data      []byte
	Signature []byte
	Mode      SignatureMode
	UTF8      bool
}

type VerifyResult struct {
	Data          []byte
	Valid         bool
	SignatureErr  string
	SignerKeyID   string
	SignerName    string
	SignerEmail   string
	SignatureTime *time.Time
}

// KeyserverResult is a machine-readable HKP search result.
type KeyserverResult struct {
	KeyID       string
	Fingerprint string
	Algorithm   string
	Bits        int
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	Revoked     bool
	Disabled    bool
	Expired     bool
	UserIDs     []string
}
