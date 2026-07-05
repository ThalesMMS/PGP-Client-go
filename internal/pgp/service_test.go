package pgp

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"golang.org/x/crypto/pbkdf2"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.PassphraseCacheMinutes = 5
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	return service
}

func generateTestKey(t *testing.T, service *Service, name, email, passphrase string) model.KeyInfo {
	t.Helper()
	info, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       name,
		Email:      email,
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte(passphrase),
	})
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestEncryptDecryptSignedMultiRecipient(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	bob := generateTestKey(t, service, "Bob", "bob@example.test", "bob-long-passphrase")
	carol := generateTestKey(t, service, "Carol", "carol@example.test", "carol-long-passphrase")
	service.LockNow()

	plaintext := []byte("confidential message with accents: cafe")
	ciphertext, err := service.Encrypt(model.EncryptRequest{
		Plaintext:             plaintext,
		RecipientFingerprints: []string{bob.Fingerprint, carol.Fingerprint},
		SignerFingerprint:     alice.Fingerprint,
		SignerPassphrase:      []byte("alice-long-passphrase"),
		Armor:                 true,
		Compress:              true,
		UTF8:                  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(ciphertext, []byte("BEGIN PGP MESSAGE")) {
		t.Fatalf("expected ASCII armor, got %q", ciphertext[:min(40, len(ciphertext))])
	}

	service.LockNow()
	result, err := service.Decrypt(model.DecryptRequest{
		Ciphertext: ciphertext,
		Passphrases: map[string][]byte{
			bob.Fingerprint: []byte("bob-long-passphrase"),
		},
		UTF8: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(result.Plaintext, plaintext) {
		t.Fatalf("plaintext mismatch: %q", result.Plaintext)
	}
	if !result.SignaturePresent || !result.SignatureValid {
		t.Fatalf("expected valid embedded signature: %+v", result)
	}
	if result.SignerKeyID != alice.KeyID {
		t.Fatalf("signer key ID = %s, want %s", result.SignerKeyID, alice.KeyID)
	}
	if len(result.RecipientKeyIDs) != 2 {
		t.Fatalf("recipient IDs = %v", result.RecipientKeyIDs)
	}
}

func TestSignVerifyAllModes(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()
	data := []byte("signed content\nsecond line\n")

	tests := []struct {
		name  string
		mode  model.SignatureMode
		armor bool
	}{
		{"detached-armored", model.SignatureDetached, true},
		{"inline-armored", model.SignatureInline, true},
		{"cleartext", model.SignatureCleartext, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signature, err := service.Sign(model.SignRequest{
				Data:              data,
				SignerFingerprint: alice.Fingerprint,
				Passphrase:        []byte("alice-long-passphrase"),
				Mode:              tt.mode,
				Armor:             tt.armor,
				UTF8:              true,
			})
			if err != nil {
				t.Fatal(err)
			}
			request := model.VerifyRequest{Signature: signature, Mode: tt.mode, UTF8: true}
			if tt.mode == model.SignatureDetached {
				request.Data = data
			}
			verified, err := service.Verify(request)
			if err != nil {
				t.Fatal(err)
			}
			if !verified.Valid {
				t.Fatalf("verification failed: %+v", verified)
			}
			if verified.SignerKeyID != alice.KeyID {
				t.Fatalf("signer key ID = %s, want %s", verified.SignerKeyID, alice.KeyID)
			}
			if tt.mode != model.SignatureDetached && !bytes.Equal(verified.Data, data) {
				t.Fatalf("recovered data mismatch: %q", verified.Data)
			}
		})
	}
}

func TestPassphrasePromptAndInvalidPassphrase(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()

	_, err := service.Sign(model.SignRequest{
		Data:              []byte("test"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected PassphraseRequiredError, got %v", err)
	}
	if required.Fingerprint != alice.Fingerprint {
		t.Fatalf("fingerprint = %s", required.Fingerprint)
	}

	_, err = service.Sign(model.SignRequest{
		Data:              []byte("test"),
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("wrong"),
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	if !errors.Is(err, model.ErrInvalidPassphrase) {
		t.Fatalf("expected invalid passphrase, got %v", err)
	}
}

func TestGenerateEdDSAKeySupportsEncryptAndSign(t *testing.T) {
	service := newTestService(t)
	info, err := service.GenerateKey(model.KeyGenerationRequest{
		Algorithm:  "EdDSA",
		Name:       "Ed",
		Email:      "ed@example.test",
		Bits:       256,
		ExpiryDays: 30,
		Passphrase: []byte("ed-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Algorithm != "EdDSA" || info.Bits != 256 {
		t.Fatalf("algorithm = %s-%d, want EdDSA-256", info.Algorithm, info.Bits)
	}
	if !info.CanEncrypt || !info.CanVerify {
		t.Fatalf("generated EdDSA key lacks expected capabilities: %+v", info)
	}
	service.LockNow()
	ciphertext, err := service.Encrypt(model.EncryptRequest{
		Plaintext:             []byte("ed25519/x25519 round trip"),
		RecipientFingerprints: []string{info.Fingerprint},
		SignerFingerprint:     info.Fingerprint,
		SignerPassphrase:      []byte("ed-long-passphrase"),
		Armor:                 true,
	})
	if err != nil {
		t.Fatal(err)
	}
	service.LockNow()
	result, err := service.Decrypt(model.DecryptRequest{
		Ciphertext: ciphertext,
		Passphrases: map[string][]byte{
			info.Fingerprint: []byte("ed-long-passphrase"),
		},
		UTF8: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Plaintext) != "ed25519/x25519 round trip" || !result.SignatureValid {
		t.Fatalf("unexpected decrypt result: %+v", result)
	}
}

func TestSharedPublicKeyProjectionContainsPublicMaterialOnly(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	projection, err := os.ReadFile(service.SharedPublicKeyProjectionPath())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(projection, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatalf("projection missing public key armor: %q", projection[:min(len(projection), 80)])
	}
	if bytes.Contains(projection, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("projection contains private key material")
	}

	restored := newTestService(t)
	infos, err := restored.Import(projection)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("imported %d projected keys", len(infos))
	}
	if info, err := restored.KeyInfo(alice.Fingerprint); err != nil || info.IsPrivate {
		t.Fatalf("projected key restored as private or missing: info=%+v err=%v", info, err)
	}
}

func TestSharedPublicKeyProjectionMirrorsToAppGroupContainer(t *testing.T) {
	appGroupDir := filepath.Join(t.TempDir(), "group.com.thalesmms.pgpclientgo.shared")
	t.Setenv(sharedAppGroupContainerEnv, appGroupDir)
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	localProjection, err := os.ReadFile(service.SharedPublicKeyProjectionPath())
	if err != nil {
		t.Fatal(err)
	}
	appGroupProjection, err := os.ReadFile(filepath.Join(appGroupDir, sharedProjectionFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(appGroupProjection, localProjection) {
		t.Fatalf("app group projection differs from local projection")
	}
	if !bytes.Contains(appGroupProjection, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatalf("app group projection missing public key armor: %q", appGroupProjection[:min(len(appGroupProjection), 80)])
	}
	if bytes.Contains(appGroupProjection, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("app group projection contains private key material")
	}

	restored := newTestService(t)
	infos, err := restored.Import(appGroupProjection)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("imported %d app group projected keys", len(infos))
	}
	if info, err := restored.KeyInfo(alice.Fingerprint); err != nil || info.IsPrivate {
		t.Fatalf("app group projected key restored as private or missing: info=%+v err=%v", info, err)
	}
}

func TestSharedPublicKeyProjectionUpdatesAfterImportAndDelete(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	publicKey, err := source.ExportPublic(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	target := newTestService(t)
	if _, err := target.Import(publicKey); err != nil {
		t.Fatal(err)
	}
	projection, err := os.ReadFile(target.SharedPublicKeyProjectionPath())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(projection, []byte("BEGIN PGP PUBLIC KEY BLOCK")) || bytes.Contains(projection, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("unexpected projected public key material: %q", projection[:min(len(projection), 80)])
	}

	if err := target.DeleteKey(alice.Fingerprint); err != nil {
		t.Fatal(err)
	}
	projection, err = os.ReadFile(target.SharedPublicKeyProjectionPath())
	if err != nil {
		t.Fatal(err)
	}
	if len(bytes.TrimSpace(projection)) != 0 {
		t.Fatalf("projection was not cleared after delete: %q", projection)
	}
}

func TestNewServiceRepairsStaleSharedProjection(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	privateKey, err := service.ExportPrivate(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(privateKey, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("test fixture did not export private key material: %q", privateKey[:min(len(privateKey), 80)])
	}

	projectionPath := service.SharedPublicKeyProjectionPath()
	if err := os.WriteFile(projectionPath, privateKey, 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := storage.New(service.StoreRoot())
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}

	projection, err := os.ReadFile(restarted.SharedPublicKeyProjectionPath())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(projection, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("stale projection still contains private key material")
	}
	if !bytes.Contains(projection, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatalf("repaired projection missing public key armor: %q", projection[:min(len(projection), 80)])
	}

	restored := newTestService(t)
	infos, err := restored.Import(projection)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("imported %d projected keys", len(infos))
	}
	if info, err := restored.KeyInfo(alice.Fingerprint); err != nil || info.IsPrivate {
		t.Fatalf("repaired projected key restored as private or missing: info=%+v err=%v", info, err)
	}
}

func TestGenerateECDSAKeysSupportNISTCurves(t *testing.T) {
	for _, tt := range []struct {
		name string
		bits int
	}{
		{name: "P-256", bits: 256},
		{name: "P-384", bits: 384},
		{name: "P-521", bits: 521},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService(t)
			info, err := service.GenerateKey(model.KeyGenerationRequest{
				Algorithm:  "ECDSA",
				Name:       "Ecdsa " + tt.name,
				Email:      strings.ToLower(strings.ReplaceAll(tt.name, "-", "")) + "@example.test",
				Bits:       tt.bits,
				ExpiryDays: 30,
				Passphrase: []byte("ecdsa-long-passphrase"),
			})
			if err != nil {
				t.Fatal(err)
			}
			if info.Algorithm != "ECDSA" || info.Bits != tt.bits {
				t.Fatalf("algorithm = %s-%d, want ECDSA-%d", info.Algorithm, info.Bits, tt.bits)
			}
			if !info.CanEncrypt || !info.CanVerify {
				t.Fatalf("generated ECDSA key lacks expected capabilities: %+v", info)
			}

			service.LockNow()
			ciphertext, err := service.Encrypt(model.EncryptRequest{
				Plaintext:             []byte("ecdsa " + tt.name + " round trip"),
				RecipientFingerprints: []string{info.Fingerprint},
				SignerFingerprint:     info.Fingerprint,
				SignerPassphrase:      []byte("ecdsa-long-passphrase"),
				Armor:                 true,
			})
			if err != nil {
				t.Fatal(err)
			}

			service.LockNow()
			result, err := service.Decrypt(model.DecryptRequest{
				Ciphertext: ciphertext,
				Passphrases: map[string][]byte{
					info.Fingerprint: []byte("ecdsa-long-passphrase"),
				},
				UTF8: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if string(result.Plaintext) != "ecdsa "+tt.name+" round trip" || !result.SignatureValid {
				t.Fatalf("unexpected decrypt result: %+v", result)
			}
		})
	}
}

func TestGenerateKeyUsesDefaultAlgorithmAndSize(t *testing.T) {
	for _, tt := range []struct {
		name      string
		algorithm string
		bits      int
	}{
		{name: "ECDSA P-384", algorithm: "ECDSA", bits: 384},
		{name: "EdDSA", algorithm: "EdDSA", bits: 256},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService(t)
			settings := service.Settings()
			settings.DefaultKeyAlgorithm = tt.algorithm
			settings.DefaultKeyBits = tt.bits
			if err := service.SaveSettings(settings); err != nil {
				t.Fatal(err)
			}

			info, err := service.GenerateKey(model.KeyGenerationRequest{
				Name:       "Default " + tt.algorithm,
				Email:      strings.ToLower(tt.algorithm) + "@example.test",
				ExpiryDays: 30,
				Passphrase: []byte("default-long-passphrase"),
			})
			if err != nil {
				t.Fatal(err)
			}
			if info.Algorithm != tt.algorithm || info.Bits != tt.bits {
				t.Fatalf("algorithm = %s-%d, want %s-%d", info.Algorithm, info.Bits, tt.algorithm, tt.bits)
			}
		})
	}
}

func TestSetKeyExpirationUpdatesLockedSecretKey(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()

	newExpiration := time.Now().UTC().Add(90 * 24 * time.Hour).Truncate(time.Second)
	updated, err := service.SetKeyExpiration(alice.Fingerprint, []byte("alice-long-passphrase"), &newExpiration)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ExpiresAt == nil {
		t.Fatal("updated key has no expiration")
	}
	if updated.ExpiresAt.Sub(newExpiration) > 2*time.Second || newExpiration.Sub(*updated.ExpiresAt) > 2*time.Second {
		t.Fatalf("expiration = %s, want near %s", updated.ExpiresAt, newExpiration)
	}

	service.LockNow()
	if _, err := service.Sign(model.SignRequest{
		Data:              []byte("expiration edit keeps key usable"),
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("alice-long-passphrase"),
		Mode:              model.SignatureDetached,
		Armor:             true,
	}); err != nil {
		t.Fatalf("updated locked key could not sign: %v", err)
	}
}

func TestSetKeyExpirationCanClearExpiration(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	updated, err := service.SetKeyExpiration(alice.Fingerprint, []byte("alice-long-passphrase"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ExpiresAt != nil {
		t.Fatalf("expiration = %s, want never", updated.ExpiresAt)
	}
}

func TestRevocationCertificateRoundTrip(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()

	certificate, err := service.GenerateRevocationCertificate(alice.Fingerprint, []byte("alice-long-passphrase"), packet.KeyCompromised, "test certificate")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(certificate, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatalf("expected armored revocation certificate, got %q", certificate[:min(40, len(certificate))])
	}

	info, err := service.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if info.Revoked {
		t.Fatal("generating a revocation certificate should not revoke the local key")
	}

	updated, err := service.ApplyRevocationCertificate(alice.Fingerprint, certificate)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Revoked {
		t.Fatal("key is not revoked after applying certificate")
	}

	service.LockNow()
	if _, err := service.Encrypt(model.EncryptRequest{
		Plaintext:             []byte("should reject revoked recipient"),
		RecipientFingerprints: []string{alice.Fingerprint},
		Armor:                 true,
	}); err == nil {
		t.Fatal("encrypting to revoked key succeeded")
	}
}

func TestExportKeySupportsArmoredAndBinaryPublicFormats(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	armored, err := service.ExportKey(model.KeyExportRequest{
		Fingerprint: alice.Fingerprint,
		Armor:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(armored, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatalf("expected armored public key, got %q", armored[:min(40, len(armored))])
	}

	binary, err := service.ExportKey(model.KeyExportRequest{
		Fingerprint: alice.Fingerprint,
		Armor:       false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(binary, []byte("BEGIN PGP PUBLIC KEY BLOCK")) {
		t.Fatal("binary public export was ASCII-armored")
	}

	target := newTestService(t)
	infos, err := target.Import(binary)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 || infos[0].Fingerprint != alice.Fingerprint || infos[0].IsPrivate {
		t.Fatalf("binary public import mismatch: %+v", infos)
	}
}

func TestExportKeySupportsArmoredAndBinarySecretFormats(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	armored, err := service.ExportKey(model.KeyExportRequest{
		Fingerprint:      alice.Fingerprint,
		IncludeSecretKey: true,
		Armor:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(armored, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatalf("expected armored secret key, got %q", armored[:min(40, len(armored))])
	}

	binary, err := service.ExportKey(model.KeyExportRequest{
		Fingerprint:      alice.Fingerprint,
		IncludeSecretKey: true,
		Armor:            false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(binary, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatal("binary secret export was ASCII-armored")
	}

	target := newTestService(t)
	infos, err := target.Import(binary)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 || infos[0].Fingerprint != alice.Fingerprint || !infos[0].IsPrivate {
		t.Fatalf("binary secret import mismatch: %+v", infos)
	}
}

func TestEncryptedBackupRoundTripAndAuthentication(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	if err := service.SetTrust(alice.Fingerprint, model.TrustUltimate); err != nil {
		t.Fatal(err)
	}
	archive, err := service.CreateBackup([]byte("backup-password-long"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(archive, []byte(backupMagic)) {
		t.Fatal("backup magic missing")
	}

	restored := newTestService(t)
	infos, err := restored.RestoreBackup(archive, []byte("backup-password-long"), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("restored %d keys", len(infos))
	}
	info, err := restored.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsPrivate || info.Metadata.Trust != model.TrustUltimate {
		t.Fatalf("restored key mismatch: %+v", info)
	}

	if _, err := restored.RestoreBackup(archive, []byte("wrong-password"), false); err == nil {
		t.Fatal("expected wrong password failure")
	}
	tampered := append([]byte(nil), archive...)
	tampered[len(tampered)-8] ^= 0x01
	if _, err := restored.RestoreBackup(tampered, []byte("backup-password-long"), false); err == nil {
		t.Fatal("expected tamper failure")
	}
}

func TestUnencryptedBackupRoundTrip(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	if err := service.SetTrust(alice.Fingerprint, model.TrustUltimate); err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	archive, err := service.CreateUnencryptedBackup()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(archive, []byte(backupPlainMagic)) {
		t.Fatal("plain backup magic missing")
	}
	if !bytes.Contains(archive, []byte("BEGIN PGP PRIVATE KEY BLOCK")) {
		t.Fatal("plain backup does not expose armored key material")
	}

	restored := newTestService(t)
	infos, err := restored.RestoreBackup(archive, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("restored %d keys", len(infos))
	}
	info, err := restored.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsPrivate || info.Metadata.Trust != model.TrustUltimate {
		t.Fatalf("restored key mismatch: %+v", info)
	}
	if restored.Settings().Language != "pt-BR" {
		t.Fatalf("restored language = %q", restored.Settings().Language)
	}
}

func TestRestoreMacPGPUnencryptedBackup(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	keyData, err := source.ExportPrivate(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	archive := macPGPTestBackupPayload(t, keyData, []string{alice.Fingerprint})

	restored := newTestService(t)
	infos, err := restored.RestoreBackup(archive, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("restored %d keys", len(infos))
	}
	info, err := restored.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsPrivate {
		t.Fatalf("MacPGP backup restored public-only key: %+v", info)
	}

	tampered := append([]byte(nil), archive...)
	tampered[len(tampered)-len(macPGPBackupEndMarker)-8] ^= 0x01
	if _, err := newTestService(t).RestoreBackup(tampered, nil, false); err == nil {
		t.Fatal("expected MacPGP checksum mismatch")
	}

	encryptedMetadata := macPGPTestBackupPayload(t, keyData, []string{alice.Fingerprint}, "aes256")
	if _, err := newTestService(t).RestoreBackup(encryptedMetadata, nil, false); err == nil {
		t.Fatal("expected raw MacPGP encrypted metadata to be rejected")
	}
}

func TestRestoreMacPGPEncryptedV2Backup(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	keyData, err := source.ExportPrivate(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	payload := macPGPTestBackupPayload(t, keyData, []string{alice.Fingerprint}, "aes256")
	archive := macPGPTestSealV2(t, payload, []byte("macpgp-backup-password"))

	restored := newTestService(t)
	infos, err := restored.RestoreBackup(archive, []byte("macpgp-backup-password"), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("restored %d keys", len(infos))
	}
	if info, err := restored.KeyInfo(alice.Fingerprint); err != nil || !info.IsPrivate {
		t.Fatalf("MacPGP V2 restore mismatch: info=%+v err=%v", info, err)
	}
	if _, err := newTestService(t).RestoreBackup(archive, []byte("wrong-password"), false); err == nil {
		t.Fatal("expected wrong MacPGP V2 password failure")
	}
}

func TestRestoreMacPGPEncryptedV1Backup(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	keyData, err := source.ExportPrivate(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	payload := macPGPTestBackupPayload(t, keyData, []string{alice.Fingerprint}, "aes256")
	archive := macPGPTestSealV1(t, payload, []byte("macpgp-backup-password"))

	restored := newTestService(t)
	infos, err := restored.RestoreBackup(archive, []byte("macpgp-backup-password"), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 {
		t.Fatalf("restored %d keys", len(infos))
	}
	if info, err := restored.KeyInfo(alice.Fingerprint); err != nil || !info.IsPrivate {
		t.Fatalf("MacPGP V1 restore mismatch: info=%+v err=%v", info, err)
	}
}

func macPGPTestBackupPayload(t *testing.T, keyData []byte, fingerprints []string, encryptionTypes ...string) []byte {
	t.Helper()
	encryptionType := "none"
	if len(encryptionTypes) > 0 {
		encryptionType = encryptionTypes[0]
	}
	checksum := sha256.Sum256(keyData)
	metadata := map[string]any{
		"id":              "11111111-1111-1111-1111-111111111111",
		"version":         "1.0",
		"createdDate":     "2026-07-04T12:00:00Z",
		"createdBy":       "MacPGP Tests",
		"keyFingerprints": fingerprints,
		"encryptionType":  encryptionType,
		"checksum":        hex.EncodeToString(checksum[:]),
		"metadata": map[string]any{
			"name":        "Test Backup",
			"description": "MacPGP unencrypted payload",
			"deviceName":  "Test Mac",
		},
	}
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}
	archive := make([]byte, 0, len(macPGPBackupBeginMarker)+len(metadataBytes)+len(macPGPBackupMetadataEndMarker)+len(keyData)+len(macPGPBackupEndMarker))
	archive = append(archive, macPGPBackupBeginMarker...)
	archive = append(archive, metadataBytes...)
	archive = append(archive, macPGPBackupMetadataEndMarker...)
	archive = append(archive, keyData...)
	archive = append(archive, macPGPBackupEndMarker...)
	return archive
}

func macPGPTestSealV2(t *testing.T, plaintext, passphrase []byte) []byte {
	t.Helper()
	salt := bytes.Repeat([]byte{0x42}, 16)
	header := map[string]any{
		"version": 2,
		"kdf":     "PBKDF2-HMAC-SHA256",
		"kdfParams": map[string]any{
			"iterations": 100000,
			"keyLength":  32,
		},
		"salt":   salt,
		"cipher": "AES-256-GCM",
	}
	headerBytes, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	combined := macPGPTestAESGCMSeal(t, plaintext, passphrase, salt, 100000, headerBytes)
	out := make([]byte, 0, len(macPGPEncryptedV2Magic)+4+len(headerBytes)+len(combined))
	out = append(out, macPGPEncryptedV2Magic...)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(headerBytes)))
	out = append(out, length...)
	out = append(out, headerBytes...)
	out = append(out, combined...)
	return out
}

func macPGPTestSealV1(t *testing.T, plaintext, passphrase []byte) []byte {
	t.Helper()
	salt := bytes.Repeat([]byte{0x42}, 16)
	combined := macPGPTestAESGCMSeal(t, plaintext, passphrase, salt, 100000, nil)
	out := make([]byte, 0, len(macPGPEncryptedV1Magic)+len(salt)+len(combined))
	out = append(out, macPGPEncryptedV1Magic...)
	out = append(out, salt...)
	out = append(out, combined...)
	return out
}

func macPGPTestAESGCMSeal(t *testing.T, plaintext, passphrase, salt []byte, iterations int, aad []byte) []byte {
	t.Helper()
	key := pbkdf2.Key(passphrase, salt, iterations, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := bytes.Repeat([]byte{0x24}, gcm.NonceSize())
	sealed := gcm.Seal(nil, nonce, plaintext, aad)
	combined := make([]byte, 0, len(nonce)+len(sealed))
	combined = append(combined, nonce...)
	combined = append(combined, sealed...)
	return combined
}

func TestStreamingFileRoundTrip(t *testing.T) {
	service := newTestService(t)
	bob := generateTestKey(t, service, "Bob", "bob@example.test", "bob-long-passphrase")
	service.LockNow()

	input := filepath.Join(t.TempDir(), "large.bin")
	encrypted := input + ".gpg"
	decrypted := input + ".out"
	payload := bytes.Repeat([]byte("0123456789abcdef"), 128*1024) // 2 MiB
	if err := os.WriteFile(input, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.EncryptFile(context.Background(), input, encrypted, model.EncryptRequest{
		RecipientFingerprints: []string{bob.Fingerprint},
		Compress:              true,
	}); err != nil {
		t.Fatal(err)
	}
	service.LockNow()
	if _, err := service.DecryptFile(context.Background(), encrypted, decrypted, model.DecryptRequest{
		Passphrases: map[string][]byte{bob.Fingerprint: []byte("bob-long-passphrase")},
	}); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(decrypted)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, payload) {
		t.Fatalf("decrypted file mismatch: got %d bytes, want %d", len(actual), len(payload))
	}
}

func TestEncryptFileWithPublicKeyBundleDoesNotRequireStoredRecipient(t *testing.T) {
	source := newTestService(t)
	bob := generateTestKey(t, source, "Bob", "bob@example.test", "bob-long-passphrase")
	publicBundle, err := source.ExportPublic(bob.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	input := filepath.Join(directory, "shared.txt")
	encrypted := filepath.Join(directory, "shared.txt.gpg")
	decrypted := filepath.Join(directory, "shared.txt.out")
	payload := []byte("share extension public bundle encryption")
	if err := os.WriteFile(input, payload, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EncryptFileWithPublicKeyBundle(context.Background(), input, encrypted, publicBundle, model.EncryptRequest{
		RecipientFingerprints: []string{bob.Fingerprint},
		Compress:              true,
	}); err != nil {
		t.Fatal(err)
	}

	source.LockNow()
	if _, err := source.DecryptFile(context.Background(), encrypted, decrypted, model.DecryptRequest{
		Passphrases: map[string][]byte{bob.Fingerprint: []byte("bob-long-passphrase")},
	}); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(decrypted)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, payload) {
		t.Fatalf("decrypted payload = %q, want %q", actual, payload)
	}
}

func TestKeyserverMachineReadableParser(t *testing.T) {
	input := strings.Join([]string{
		"info:1:1",
		"pub:0123456789ABCDEF:1:3072:1700000000:1800000000:",
		"fpr:0123456789ABCDEF0123456789ABCDEF01234567",
		"uid:Alice%20Example%20%3Calice%40example.test%3E:1700000000:1800000000:",
	}, "\n")
	results, err := parseMachineReadableIndex([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d", len(results))
	}
	got := results[0]
	if got.Algorithm != "RSA" || got.Bits != 3072 || got.Fingerprint != "0123456789ABCDEF0123456789ABCDEF01234567" {
		t.Fatalf("unexpected result: %+v", got)
	}
	if len(got.UserIDs) != 1 || got.UserIDs[0] != "Alice Example <alice@example.test>" {
		t.Fatalf("UIDs = %v", got.UserIDs)
	}
}

func TestKeyserverInsecureTransportRequiresExplicitOptIn(t *testing.T) {
	_, err := NewKeyserverClientWithPolicy("http://keys.example.test", false)
	var insecureErr *InsecureKeyserverTransportError
	if !errors.As(err, &insecureErr) {
		t.Fatalf("expected InsecureKeyserverTransportError, got %T %v", err, err)
	}
	if insecureErr.Host != "keys.example.test" {
		t.Fatalf("host = %q, want keys.example.test", insecureErr.Host)
	}

	if _, err := NewKeyserverClientWithPolicy("http://keys.example.test", true); err != nil {
		t.Fatalf("explicit insecure lookup opt-in was rejected: %v", err)
	}
}

func TestKeyserverClientUsesConfiguredTimeout(t *testing.T) {
	client, err := NewKeyserverClientWithOptions("https://keys.example.test", KeyserverClientOptions{
		Timeout: 15 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if client.client.Timeout != 15*time.Second {
		t.Fatalf("timeout = %s, want 15s", client.client.Timeout)
	}

	client, err = NewKeyserverClientWithOptions("https://keys.example.test", KeyserverClientOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := time.Duration(model.DefaultKeyserverTimeoutSeconds) * time.Second
	if client.client.Timeout != want {
		t.Fatalf("default timeout = %s, want %s", client.client.Timeout, want)
	}
}

func TestSaveSettingsPersistsKeyserverTimeout(t *testing.T) {
	service := newTestService(t)
	settings := service.Settings()
	settings.KeyserverTimeoutSeconds = 90
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	persisted := service.Settings()
	if persisted.KeyserverTimeoutSeconds != 90 {
		t.Fatalf("timeout setting = %d, want 90", persisted.KeyserverTimeoutSeconds)
	}
	client, err := service.keyserverClient()
	if err != nil {
		t.Fatal(err)
	}
	if client.client.Timeout != 90*time.Second {
		t.Fatalf("client timeout = %s, want 1m30s", client.client.Timeout)
	}

	persisted.KeyserverTimeoutSeconds = 0
	if err := service.SaveSettings(persisted); err != nil {
		t.Fatal(err)
	}
	if got := service.Settings().KeyserverTimeoutSeconds; got != model.DefaultKeyserverTimeoutSeconds {
		t.Fatalf("normalized timeout = %d, want %d", got, model.DefaultKeyserverTimeoutSeconds)
	}

	persisted.KeyserverTimeoutSeconds = 45
	if err := service.SaveSettings(persisted); err == nil {
		t.Fatal("expected unsupported keyserver timeout to be rejected")
	}
}

func TestSaveSettingsNormalizesEnabledKeyserversAndDefault(t *testing.T) {
	service := newTestService(t)
	settings := service.Settings()
	settings.EnabledKeyservers = []string{"https://keyserver.ubuntu.com"}
	settings.DefaultKeyserver = "https://keys.openpgp.org"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	persisted := service.Settings()
	if !slices.Equal(persisted.EnabledKeyservers, []string{"https://keyserver.ubuntu.com"}) {
		t.Fatalf("enabled keyservers = %v", persisted.EnabledKeyservers)
	}
	if persisted.DefaultKeyserver != "https://keyserver.ubuntu.com" {
		t.Fatalf("default keyserver = %q, want enabled Ubuntu server", persisted.DefaultKeyserver)
	}

	settings = service.Settings()
	settings.DefaultKeyserver = "https://keys.example.test"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	persisted = service.Settings()
	if persisted.DefaultKeyserver != "https://keys.example.test" {
		t.Fatalf("custom default keyserver = %q", persisted.DefaultKeyserver)
	}
	if !slices.Contains(persisted.EnabledKeyservers, "https://keys.example.test") {
		t.Fatalf("custom default was not added to enabled keyservers: %v", persisted.EnabledKeyservers)
	}

	settings = service.Settings()
	settings.EnabledKeyservers = nil
	settings.DefaultKeyserver = ""
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	persisted = service.Settings()
	if !slices.Equal(persisted.EnabledKeyservers, model.DefaultEnabledKeyservers()) {
		t.Fatalf("default enabled keyservers = %v, want %v", persisted.EnabledKeyservers, model.DefaultEnabledKeyservers())
	}
	if persisted.DefaultKeyserver != model.DefaultSettings().DefaultKeyserver {
		t.Fatalf("default keyserver = %q, want %q", persisted.DefaultKeyserver, model.DefaultSettings().DefaultKeyserver)
	}
}

func TestSaveSettingsAllowsInsecureKeyserverOnlyWithOptIn(t *testing.T) {
	service := newTestService(t)
	settings := service.Settings()
	settings.DefaultKeyserver = "http://keys.example.test"
	settings.AllowInsecureKeyserverLookup = false

	err := service.SaveSettings(settings)
	var insecureErr *InsecureKeyserverTransportError
	if !errors.As(err, &insecureErr) {
		t.Fatalf("expected InsecureKeyserverTransportError, got %T %v", err, err)
	}

	settings.AllowInsecureKeyserverLookup = true
	if err := service.SaveSettings(settings); err != nil {
		t.Fatalf("explicit insecure lookup opt-in was rejected: %v", err)
	}
	persisted := service.Settings()
	if !persisted.AllowInsecureKeyserverLookup {
		t.Fatal("insecure lookup opt-in was not persisted")
	}
}

func TestSaveSettingsAllowsInsecureKeyserverPerServer(t *testing.T) {
	service := newTestService(t)
	settings := service.Settings()
	settings.DefaultKeyserver = "http://pgp.mit.edu:11371"
	settings.EnabledKeyservers = []string{"http://pgp.mit.edu:11371"}
	settings.AllowInsecureKeyserverLookup = false
	settings.AllowedInsecureKeyservers = nil

	err := service.SaveSettings(settings)
	var insecureErr *InsecureKeyserverTransportError
	if !errors.As(err, &insecureErr) {
		t.Fatalf("expected InsecureKeyserverTransportError, got %T %v", err, err)
	}

	settings.AllowedInsecureKeyservers = []string{"http://pgp.mit.edu:11371"}
	if err := service.SaveSettings(settings); err != nil {
		t.Fatalf("per-server insecure lookup opt-in was rejected: %v", err)
	}
	persisted := service.Settings()
	if persisted.AllowInsecureKeyserverLookup {
		t.Fatal("per-server insecure opt-in should not enable legacy global opt-in")
	}
	if !slices.Equal(persisted.AllowedInsecureKeyservers, []string{"http://pgp.mit.edu:11371"}) {
		t.Fatalf("allowed insecure keyservers = %v", persisted.AllowedInsecureKeyservers)
	}
}

func TestSearchKeyserverAtUsesSelectedServer(t *testing.T) {
	defaultHits := 0
	defaultServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defaultHits++
		http.Error(w, "wrong server", http.StatusInternalServerError)
	}))
	defer defaultServer.Close()
	selectedHits := 0
	selectedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		selectedHits++
		if r.URL.Path != "/pks/lookup" || r.URL.Query().Get("search") != "alice@example.test" {
			t.Fatalf("unexpected selected-server request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(strings.Join([]string{
			"info:1:1",
			"pub:0123456789ABCDEF:1:3072:1700000000:1800000000:",
			"fpr:0123456789ABCDEF0123456789ABCDEF01234567",
			"uid:Alice%20Example%20%3Calice%40example.test%3E:1700000000:1800000000:",
		}, "\n")))
	}))
	defer selectedServer.Close()

	service := newTestService(t)
	settings := service.Settings()
	settings.DefaultKeyserver = defaultServer.URL
	settings.EnabledKeyservers = []string{defaultServer.URL, selectedServer.URL}
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	results, err := service.SearchKeyserverAt(context.Background(), selectedServer.URL, "alice@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if defaultHits != 0 {
		t.Fatalf("default server was queried %d time(s)", defaultHits)
	}
	if selectedHits != 1 {
		t.Fatalf("selected server hits = %d, want 1", selectedHits)
	}
	if len(results) != 1 || results[0].Fingerprint != "0123456789ABCDEF0123456789ABCDEF01234567" {
		t.Fatalf("unexpected selected-server results: %+v", results)
	}
}

func TestKeyserverUploadRejectsInsecureTransportEvenWithOptIn(t *testing.T) {
	client, err := NewKeyserverClientWithPolicy("http://keys.example.test", true)
	if err != nil {
		t.Fatal(err)
	}

	err = client.Upload(context.Background(), []byte("-----BEGIN PGP PUBLIC KEY BLOCK-----\n"))
	var uploadErr *InsecureKeyserverUploadError
	if !errors.As(err, &uploadErr) {
		t.Fatalf("expected InsecureKeyserverUploadError, got %T %v", err, err)
	}
	if uploadErr.Host != "keys.example.test" {
		t.Fatalf("host = %q, want keys.example.test", uploadErr.Host)
	}
}

func TestImportFromKeyserverMatchingRejectsMismatchedKeyMaterial(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	bob := generateTestKey(t, source, "Bob", "bob@example.test", "bob-long-passphrase")
	bobPublic, err := source.ExportPublic(bob.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	target := newTestService(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pks/lookup" || r.URL.Query().Get("op") != "get" {
			t.Fatalf("unexpected keyserver request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write(bobPublic)
	}))
	defer server.Close()
	settings := target.Settings()
	settings.DefaultKeyserver = server.URL
	if err := target.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	_, err = target.ImportFromKeyserverMatching(context.Background(), alice.KeyID, alice.Fingerprint)
	if err == nil || !strings.Contains(err.Error(), "fingerprint mismatch") {
		t.Fatalf("expected fingerprint mismatch, got %v", err)
	}
	keys, err := target.ListKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Fatalf("mismatched key material was imported: %+v", keys)
	}
}

func TestRefreshFromKeyserverUpdatesExistingKeySyncMetadata(t *testing.T) {
	source := newTestService(t)
	alice := generateTestKey(t, source, "Alice", "alice@example.test", "alice-long-passphrase")
	alicePublic, err := source.ExportPublic(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	target := newTestService(t)
	if _, err := target.Import(alicePublic); err != nil {
		t.Fatal(err)
	}
	before, err := target.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if before.Metadata.LastKeyserverSync != nil {
		t.Fatalf("unexpected preexisting sync time: %v", before.Metadata.LastKeyserverSync)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pks/lookup" || r.URL.Query().Get("op") != "get" {
			t.Fatalf("unexpected keyserver request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if got := strings.TrimPrefix(r.URL.Query().Get("search"), "0x"); !strings.EqualFold(got, alice.Fingerprint) {
			t.Fatalf("refresh searched for %q, want %s", got, alice.Fingerprint)
		}
		_, _ = w.Write(alicePublic)
	}))
	defer server.Close()
	settings := target.Settings()
	settings.DefaultKeyserver = server.URL
	if err := target.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	refreshed, err := target.RefreshFromKeyserver(context.Background(), alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.Fingerprint != alice.Fingerprint {
		t.Fatalf("refreshed fingerprint = %s, want %s", refreshed.Fingerprint, alice.Fingerprint)
	}
	after, err := target.KeyInfo(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if after.Metadata.LastKeyserverSync == nil {
		t.Fatal("refresh did not record LastKeyserverSync")
	}
}

func TestVerifyInlineFileCommitsOnlyAfterValidSignature(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	data := []byte("content that can only be published after verification")

	signed, err := service.Sign(model.SignRequest{
		Data:              data,
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("alice-long-passphrase"),
		Mode:              model.SignatureInline,
		Armor:             false,
		UTF8:              true,
	})
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	signedPath := filepath.Join(directory, "message.pgp")
	outputPath := filepath.Join(directory, "verified.txt")
	if err := os.WriteFile(signedPath, signed, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath, []byte("sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := service.VerifyFile(context.Background(), "", signedPath, outputPath, model.VerifyRequest{
		Mode: model.SignatureInline,
		UTF8: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Fatalf("valid signed file rejected: %+v", result)
	}
	verified, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(verified, data) {
		t.Fatalf("verified output mismatch: %q", verified)
	}

	payloadAt := bytes.Index(signed, data)
	if payloadAt < 0 {
		t.Fatal("literal payload not found in inline message")
	}
	tampered := append([]byte(nil), signed...)
	tampered[payloadAt] ^= 0x01
	if err := os.WriteFile(signedPath, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath, []byte("sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, _ = service.VerifyFile(context.Background(), "", signedPath, outputPath, model.VerifyRequest{
		Mode: model.SignatureInline,
		UTF8: true,
	})
	preserved, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(preserved) != "sentinel" {
		t.Fatalf("unverified plaintext replaced output: %q", preserved)
	}
}

func TestCleartextSignFileHonorsCanceledContext(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	directory := t.TempDir()
	inputPath := filepath.Join(directory, "message.txt")
	outputPath := filepath.Join(directory, "message.asc")
	if err := os.WriteFile(inputPath, bytes.Repeat([]byte("cleartext streaming\n"), 1024), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := service.SignFile(ctx, inputPath, outputPath, model.SignRequest{
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("alice-long-passphrase"),
		Mode:              model.SignatureCleartext,
		UTF8:              true,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if _, statErr := os.Stat(outputPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("output file exists after canceled signing: %v", statErr)
	}
}

func TestCleartextSignFileRoundTrip(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	data := []byte("cleartext file signing\nsecond line\n")

	directory := t.TempDir()
	inputPath := filepath.Join(directory, "message.txt")
	signedPath := filepath.Join(directory, "message.asc")
	verifiedPath := filepath.Join(directory, "verified.txt")
	if err := os.WriteFile(inputPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := service.SignFile(context.Background(), inputPath, signedPath, model.SignRequest{
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("alice-long-passphrase"),
		Mode:              model.SignatureCleartext,
		UTF8:              true,
	}); err != nil {
		t.Fatal(err)
	}

	result, err := service.VerifyFile(context.Background(), "", signedPath, verifiedPath, model.VerifyRequest{
		Mode: model.SignatureCleartext,
		UTF8: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid || result.SignerKeyID != alice.KeyID {
		t.Fatalf("unexpected verification result: %+v", result)
	}
	verified, err := os.ReadFile(verifiedPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(verified, data) {
		t.Fatalf("verified output mismatch: %q", verified)
	}
}

func TestCleartextVerifyFileHonorsCanceledContext(t *testing.T) {
	service := newTestService(t)
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")

	directory := t.TempDir()
	inputPath := filepath.Join(directory, "message.txt")
	signedPath := filepath.Join(directory, "message.asc")
	verifiedPath := filepath.Join(directory, "verified.txt")
	if err := os.WriteFile(inputPath, bytes.Repeat([]byte("cleartext verification\n"), 1024), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.SignFile(context.Background(), inputPath, signedPath, model.SignRequest{
		SignerFingerprint: alice.Fingerprint,
		Passphrase:        []byte("alice-long-passphrase"),
		Mode:              model.SignatureCleartext,
		UTF8:              true,
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.VerifyFile(ctx, "", signedPath, verifiedPath, model.VerifyRequest{
		Mode: model.SignatureCleartext,
		UTF8: true,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if _, statErr := os.Stat(verifiedPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("output file exists after canceled verification: %v", statErr)
	}
}

func TestDecryptFilePromptsOnlyForMatchingRecipient(t *testing.T) {
	service := newTestService(t)
	_ = generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	bob := generateTestKey(t, service, "Bob", "bob@example.test", "bob-long-passphrase")

	directory := t.TempDir()
	input := filepath.Join(directory, "message.txt")
	encrypted := filepath.Join(directory, "message.gpg")
	decrypted := filepath.Join(directory, "message.out")
	payload := []byte("recipient-aware streaming decryption")
	if err := os.WriteFile(input, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.EncryptFile(context.Background(), input, encrypted, model.EncryptRequest{
		RecipientFingerprints: []string{bob.Fingerprint},
	}); err != nil {
		t.Fatal(err)
	}

	service.LockNow()
	_, err := service.DecryptFile(context.Background(), encrypted, decrypted, model.DecryptRequest{
		Passphrases: map[string][]byte{},
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected passphrase prompt, got %v", err)
	}
	if required.Fingerprint != bob.Fingerprint {
		t.Fatalf("prompted for %s, want Bob %s", required.Fingerprint, bob.Fingerprint)
	}
	if _, statErr := os.Stat(decrypted); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("output should not be committed before decryption, stat error = %v", statErr)
	}
}

func TestSymmetricFileDecryptDoesNotPromptForUnrelatedPrivateKeys(t *testing.T) {
	service := newTestService(t)
	_ = generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()

	directory := t.TempDir()
	input := filepath.Join(directory, "message.txt")
	encrypted := filepath.Join(directory, "message.gpg")
	decrypted := filepath.Join(directory, "message.out")
	payload := []byte("password-only encrypted payload")
	password := []byte("symmetric-password-long")
	if err := os.WriteFile(input, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.EncryptFile(context.Background(), input, encrypted, model.EncryptRequest{
		Password: password,
		Compress: true,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := service.DecryptFile(context.Background(), encrypted, decrypted, model.DecryptRequest{}); !errors.Is(err, model.ErrPasswordRequired) {
		t.Fatalf("expected symmetric password requirement, got %v", err)
	}
	result, err := service.DecryptFile(context.Background(), encrypted, decrypted, model.DecryptRequest{Password: password})
	if err != nil {
		t.Fatal(err)
	}
	if !result.UsedSymmetricMode {
		t.Fatalf("expected symmetric mode result: %+v", result)
	}
	actual, err := os.ReadFile(decrypted)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, payload) {
		t.Fatalf("decrypted payload = %q, want %q", actual, payload)
	}
}

func TestStaleVaultPassphraseFallsBackToManualPrompt(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	secrets := storage.NewMemorySecretStore()
	service, err := NewService(store, secrets)
	if err != nil {
		t.Fatal(err)
	}
	alice := generateTestKey(t, service, "Alice", "alice@example.test", "alice-long-passphrase")
	service.LockNow()
	if err := secrets.Set(alice.Fingerprint, []byte("stale-wrong-passphrase")); err != nil {
		t.Fatal(err)
	}

	_, err = service.Sign(model.SignRequest{
		Data:              []byte("test"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected manual passphrase prompt, got %v", err)
	}
	if required.Fingerprint != alice.Fingerprint {
		t.Fatalf("prompted for %s, want %s", required.Fingerprint, alice.Fingerprint)
	}
}

func TestClearStoredPassphrasesRemovesVaultEntriesAndCache(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	secrets := storage.NewMemorySecretStore()
	service, err := NewService(store, secrets)
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:           "Alice",
		Email:          "alice@example.test",
		Bits:           2048,
		ExpiryDays:     30,
		Passphrase:     []byte("alice-long-passphrase"),
		RememberSecret: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := secrets.Get(alice.Fingerprint); err != nil {
		t.Fatalf("expected generated passphrase in vault: %v", err)
	}

	if err := service.ClearStoredPassphrases(); err != nil {
		t.Fatal(err)
	}
	if _, err := secrets.Get(alice.Fingerprint); err == nil {
		t.Fatal("stored passphrase was not removed from vault")
	}

	_, err = service.Sign(model.SignRequest{
		Data:              []byte("test"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected manual passphrase prompt after clearing vault, got %v", err)
	}
}

type rejectingSecretStore struct{}

func (rejectingSecretStore) Get(string) ([]byte, error) { return nil, errors.New("vault unavailable") }
func (rejectingSecretStore) Set(string, []byte) error   { return errors.New("vault unavailable") }
func (rejectingSecretStore) Delete(string) error        { return nil }

func TestGenerateKeyRollsBackWhenRememberingSecretFails(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(store, rejectingSecretStore{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.GenerateKey(model.KeyGenerationRequest{
		Name:           "Alice",
		Email:          "alice@example.test",
		Bits:           2048,
		ExpiryDays:     30,
		Passphrase:     []byte("alice-long-passphrase"),
		RememberSecret: true,
	})
	if err == nil {
		t.Fatal("expected vault error")
	}
	keys, listErr := service.ListKeys()
	if listErr != nil {
		t.Fatal(listErr)
	}
	if len(keys) != 0 {
		t.Fatalf("generated key survived failed vault transaction: %+v", keys)
	}
}
