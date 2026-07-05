package pgp

import (
	"bytes"
	"errors"
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	openpgp "github.com/ProtonMail/go-crypto/openpgp/v2"
	"github.com/ProtonMail/gopenpgp/v3/constants"
	gcrypto "github.com/ProtonMail/gopenpgp/v3/crypto"
	"github.com/ProtonMail/gopenpgp/v3/profile"
	keyring "github.com/zalando/go-keyring"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

// Service coordinates OpenPGP operations and persistence. The implementation
// deliberately keeps GUI concerns out of cryptographic code.
type Service struct {
	store    *storage.Store
	secrets  storage.SecretStore
	cache    *storage.SecretCache
	mu       sync.RWMutex
	settings model.Settings
}

func NewService(store *storage.Store, secrets storage.SecretStore) (*Service, error) {
	if store == nil {
		return nil, errors.New("nil storage")
	}
	if secrets == nil {
		secrets = storage.SystemSecretStore{}
	}
	settings, err := store.LoadSettings()
	if err != nil {
		return nil, err
	}
	service := &Service{
		store:    store,
		secrets:  secrets,
		cache:    storage.NewSecretCache(),
		settings: settings,
	}
	if err := service.syncSharedPublicKeyProjection(); err != nil {
		return nil, err
	}
	return service, nil
}

func NewDefaultService() (*Service, error) {
	store, err := storage.New("")
	if err != nil {
		return nil, err
	}
	return NewService(store, storage.SystemSecretStore{})
}

func (s *Service) StoreRoot() string { return s.store.Root() }

func (s *Service) Settings() model.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneSettings(s.settings)
}

func (s *Service) SaveSettings(settings model.Settings) error {
	settings.DefaultKeyAlgorithm = model.NormalizeDefaultKeyAlgorithm(settings.DefaultKeyAlgorithm)
	if settings.DefaultKeyBits == 0 {
		settings.DefaultKeyBits = model.DefaultKeyBitsForAlgorithm(settings.DefaultKeyAlgorithm)
	}
	if !model.SupportsKeyBitsForAlgorithm(settings.DefaultKeyAlgorithm, settings.DefaultKeyBits) {
		return model.ErrUnsupportedKeySize
	}
	if settings.DefaultExpiryDays < 0 {
		return errors.New("default expiration cannot be negative")
	}
	if settings.BackupReminderDays < 0 {
		return errors.New("backup interval cannot be negative")
	}
	if settings.PassphraseCacheMinutes < 1 {
		settings.PassphraseCacheMinutes = 1
	}
	settings.EnabledKeyservers = model.NormalizeEnabledKeyservers(settings.EnabledKeyservers)
	settings.DefaultKeyserver = model.NormalizeKeyserverURL(settings.DefaultKeyserver)
	if settings.DefaultKeyserver == "" {
		settings.DefaultKeyserver = model.PreferredDefaultKeyserver(settings.EnabledKeyservers)
	} else if !model.KeyserverURLIsEnabled(settings.EnabledKeyservers, settings.DefaultKeyserver) {
		if model.KeyserverURLIsPreset(settings.DefaultKeyserver) {
			settings.DefaultKeyserver = model.PreferredDefaultKeyserver(settings.EnabledKeyservers)
		} else {
			settings.EnabledKeyservers = append(settings.EnabledKeyservers, settings.DefaultKeyserver)
		}
	}
	settings.AllowedInsecureKeyservers = model.NormalizeAllowedInsecureKeyservers(settings.AllowedInsecureKeyservers)
	if settings.KeyserverTimeoutSeconds <= 0 {
		settings.KeyserverTimeoutSeconds = model.DefaultKeyserverTimeoutSeconds
	}
	if !model.SupportsKeyserverTimeoutSeconds(settings.KeyserverTimeoutSeconds) {
		return errors.New("unsupported keyserver timeout")
	}
	if _, err := NewKeyserverClientWithOptions(settings.DefaultKeyserver, KeyserverClientOptions{
		AllowInsecureLookup: settings.AllowInsecureKeyserverLookup || model.KeyserverURLIsInsecureAllowed(settings.AllowedInsecureKeyservers, settings.DefaultKeyserver),
		Timeout:             time.Duration(settings.KeyserverTimeoutSeconds) * time.Second,
	}); err != nil {
		return err
	}
	settings = cloneSettings(settings)
	if err := s.store.SaveSettings(settings); err != nil {
		return err
	}
	s.mu.Lock()
	s.settings = settings
	s.mu.Unlock()
	return nil
}

func cloneSettings(settings model.Settings) model.Settings {
	if settings.EnabledKeyservers != nil {
		settings.EnabledKeyservers = append([]string(nil), settings.EnabledKeyservers...)
	}
	if settings.AllowedInsecureKeyservers != nil {
		settings.AllowedInsecureKeyservers = append([]string(nil), settings.AllowedInsecureKeyservers...)
	}
	if settings.LastBackupAt != nil {
		lastBackup := *settings.LastBackupAt
		settings.LastBackupAt = &lastBackup
	}
	return settings
}

func (s *Service) LockNow() { s.cache.Clear() }

func (s *Service) MarkBackupCreated() error {
	settings := s.Settings()
	now := time.Now().UTC()
	settings.LastBackupAt = &now
	return s.SaveSettings(settings)
}

func (s *Service) GenerateKey(req model.KeyGenerationRequest) (model.KeyInfo, error) {
	req.Algorithm = strings.TrimSpace(req.Algorithm)
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Comment = strings.TrimSpace(req.Comment)
	if req.Name == "" && req.Email == "" {
		return model.KeyInfo{}, errors.New("provide a name or email")
	}
	if req.Email != "" {
		address, err := mail.ParseAddress(req.Email)
		if err != nil || !strings.EqualFold(address.Address, req.Email) {
			return model.KeyInfo{}, errors.New("invalid email")
		}
	}
	if req.ExpiryDays < 0 {
		return model.KeyInfo{}, errors.New("expiration cannot be negative")
	}
	var lifetime uint32
	if req.ExpiryDays > 0 {
		seconds := int64(req.ExpiryDays) * 24 * 60 * 60
		if seconds > int64(^uint32(0)) {
			return model.KeyInfo{}, errors.New("expiration exceeds the OpenPGP format limit")
		}
		lifetime = uint32(seconds)
	}

	config, err := s.keyGenerationConfig(req, lifetime)
	if err != nil {
		return model.KeyInfo{}, err
	}
	entity, err := openpgp.NewEntity(req.Name, req.Comment, req.Email, config)
	if err != nil {
		return model.KeyInfo{}, fmt.Errorf("generate %s key: %w", keyAlgorithmLabel(req.Algorithm), err)
	}
	key, err := gcrypto.NewKeyFromEntity(entity)
	if err != nil {
		return model.KeyInfo{}, err
	}
	if len(req.Passphrase) > 0 {
		key, err = gcrypto.PGP().LockKey(key, req.Passphrase)
		if err != nil {
			return model.KeyInfo{}, fmt.Errorf("protect private key: %w", err)
		}
	}
	if err := s.store.SaveKey(key); err != nil {
		return model.KeyInfo{}, err
	}
	fingerprint := normalizeFingerprint(key.GetFingerprint())
	if len(req.Passphrase) > 0 {
		s.cache.Put(fingerprint, req.Passphrase, s.cacheTTL())
		if req.RememberSecret {
			if err := s.secrets.Set(fingerprint, req.Passphrase); err != nil {
				s.cache.Delete(fingerprint)
				_ = s.secrets.Delete(fingerprint)
				if cleanupErr := s.store.DeleteKey(fingerprint); cleanupErr != nil {
					return model.KeyInfo{}, errors.Join(
						fmt.Errorf("save passphrase in system vault: %w", err),
						fmt.Errorf("roll back created key: %w", cleanupErr),
					)
				}
				return model.KeyInfo{}, fmt.Errorf("save passphrase in system vault: %w", err)
			}
		}
	}
	if err := s.syncSharedPublicKeyProjection(); err != nil {
		return model.KeyInfo{}, err
	}
	return s.KeyInfo(fingerprint)
}

func (s *Service) keyGenerationConfig(req model.KeyGenerationRequest, lifetime uint32) (*packet.Config, error) {
	algorithm := strings.TrimSpace(req.Algorithm)
	if algorithm == "" {
		algorithm = s.Settings().DefaultKeyAlgorithm
	}
	algorithm, ok := model.CanonicalKeyAlgorithm(algorithm)
	if !ok {
		return nil, errors.New("unsupported key algorithm")
	}
	switch algorithm {
	case model.KeyAlgorithmRSA:
		if req.Bits == 0 {
			req.Bits = s.defaultKeyBitsForAlgorithm(algorithm)
		}
		if req.Bits != 2048 && req.Bits != 3072 && req.Bits != 4096 {
			return nil, model.ErrUnsupportedKeySize
		}
		return &packet.Config{
			Algorithm:       packet.PubKeyAlgoRSA,
			RSABits:         req.Bits,
			KeyLifetimeSecs: lifetime,
		}, nil
	case model.KeyAlgorithmEdDSA:
		if req.Bits == 0 {
			req.Bits = s.defaultKeyBitsForAlgorithm(algorithm)
		}
		if req.Bits != 256 {
			return nil, errors.New("unsupported EdDSA key size")
		}
		config := profile.Default().KeyGenerationConfig(constants.StandardSecurity)
		config.KeyLifetimeSecs = lifetime
		return config, nil
	case model.KeyAlgorithmECDSA:
		if req.Bits == 0 {
			req.Bits = s.defaultKeyBitsForAlgorithm(algorithm)
		}
		curve, err := ecdsaCurveForBits(req.Bits)
		if err != nil {
			return nil, err
		}
		return &packet.Config{
			Algorithm:       packet.PubKeyAlgoECDSA,
			Curve:           curve,
			KeyLifetimeSecs: lifetime,
		}, nil
	default:
		return nil, errors.New("unsupported key algorithm")
	}
}

func (s *Service) defaultKeyBitsForAlgorithm(algorithm string) int {
	settings := s.Settings()
	if model.SupportsKeyBitsForAlgorithm(algorithm, settings.DefaultKeyBits) {
		return settings.DefaultKeyBits
	}
	return model.DefaultKeyBitsForAlgorithm(algorithm)
}

func ecdsaCurveForBits(bits int) (packet.Curve, error) {
	switch bits {
	case 256:
		return packet.CurveNistP256, nil
	case 384:
		return packet.CurveNistP384, nil
	case 521:
		return packet.CurveNistP521, nil
	default:
		return "", errors.New("unsupported ECDSA key size")
	}
}

func keyAlgorithmLabel(algorithm string) string {
	algorithm = strings.TrimSpace(algorithm)
	if algorithm == "" {
		return "RSA"
	}
	return algorithm
}

func (s *Service) Import(data []byte) ([]model.KeyInfo, error) {
	keys, err := storage.ParseKeyBundle(data)
	if err != nil {
		return nil, err
	}
	infos := make([]model.KeyInfo, 0, len(keys))
	for _, key := range keys {
		if err := s.store.SaveKey(key); err != nil {
			return nil, err
		}
		info, err := s.KeyInfo(key.GetFingerprint())
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	if err := s.syncSharedPublicKeyProjection(); err != nil {
		return nil, err
	}
	return infos, nil
}

func (s *Service) ListKeys() ([]model.KeyInfo, error) {
	keys, err := s.store.LoadAllKeys()
	if err != nil {
		return nil, err
	}
	metadata, err := s.store.Metadata()
	if err != nil {
		return nil, err
	}
	infos := make([]model.KeyInfo, 0, len(keys))
	for _, key := range keys {
		info, err := extractKeyInfo(key, metadata[normalizeFingerprint(key.GetFingerprint())])
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	sort.SliceStable(infos, func(i, j int) bool {
		left := strings.ToLower(infos[i].DisplayName() + infos[i].Email)
		right := strings.ToLower(infos[j].DisplayName() + infos[j].Email)
		if left == right {
			return infos[i].Fingerprint < infos[j].Fingerprint
		}
		return left < right
	})
	return infos, nil
}

func (s *Service) KeyInfo(fingerprint string) (model.KeyInfo, error) {
	key, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	metadata, err := s.store.Metadata()
	if err != nil {
		return model.KeyInfo{}, err
	}
	return extractKeyInfo(key, metadata[normalizeFingerprint(key.GetFingerprint())])
}

func (s *Service) DeleteKey(fingerprint string) error {
	fingerprint = normalizeFingerprint(fingerprint)
	if err := s.store.DeleteKey(fingerprint); err != nil {
		return err
	}
	s.cache.Delete(fingerprint)
	_ = s.secrets.Delete(fingerprint)
	return s.syncSharedPublicKeyProjection()
}

func (s *Service) ExportPublic(fingerprint string) ([]byte, error) {
	return s.ExportKey(model.KeyExportRequest{Fingerprint: fingerprint, Armor: true})
}

func (s *Service) ExportPrivate(fingerprint string) ([]byte, error) {
	return s.ExportKey(model.KeyExportRequest{Fingerprint: fingerprint, IncludeSecretKey: true, Armor: true})
}

func (s *Service) ExportKey(req model.KeyExportRequest) ([]byte, error) {
	key, err := s.store.LoadKey(req.Fingerprint)
	if err != nil {
		return nil, err
	}
	if req.IncludeSecretKey {
		if !key.IsPrivate() {
			return nil, model.ErrNoPrivateKey
		}
		if req.Armor {
			armored, err := key.Armor()
			if err != nil {
				return nil, fmt.Errorf("export private key: %w", err)
			}
			return []byte(armored), nil
		}
		data, err := key.Serialize()
		if err != nil {
			return nil, fmt.Errorf("export private key: %w", err)
		}
		return data, nil
	}
	if req.Armor {
		armored, err := key.GetArmoredPublicKey()
		if err != nil {
			return nil, fmt.Errorf("export public key: %w", err)
		}
		return []byte(armored), nil
	}
	data, err := key.GetPublicKey()
	if err != nil {
		return nil, fmt.Errorf("export public key: %w", err)
	}
	return data, nil
}

func (s *Service) SetTrust(fingerprint string, trust model.TrustLevel) error {
	switch trust {
	case model.TrustUnknown, model.TrustNever, model.TrustMarginal, model.TrustFull, model.TrustUltimate:
	default:
		return errors.New("invalid trust level")
	}
	return s.store.UpdateMetadata(fingerprint, func(metadata *model.KeyMetadata) {
		metadata.Trust = trust
	})
}

func (s *Service) MarkVerified(fingerprint, method string, verified bool) error {
	return s.store.UpdateMetadata(fingerprint, func(metadata *model.KeyMetadata) {
		metadata.Verified = verified
		metadata.VerificationMethod = strings.TrimSpace(method)
		if verified {
			now := time.Now().UTC()
			metadata.VerifiedAt = &now
		} else {
			metadata.VerifiedAt = nil
		}
	})
}

func (s *Service) RememberPassphrase(fingerprint string, passphrase []byte) error {
	key, err := s.unlockPrivate(fingerprint, passphrase, false)
	if err != nil {
		return err
	}
	_ = key
	return s.secrets.Set(normalizeFingerprint(fingerprint), passphrase)
}

func (s *Service) ForgetPassphrase(fingerprint string) error {
	s.cache.Delete(fingerprint)
	return s.secrets.Delete(normalizeFingerprint(fingerprint))
}

func (s *Service) ClearStoredPassphrases() error {
	keys, err := s.store.LoadAllKeys()
	if err != nil {
		return err
	}
	var cleanupErr error
	for _, key := range keys {
		if key == nil || !key.IsPrivate() {
			continue
		}
		fingerprint := normalizeFingerprint(key.GetFingerprint())
		if err := s.secrets.Delete(fingerprint); err != nil {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("delete stored passphrase for %s: %w", fingerprint, err))
		}
	}
	s.cache.Clear()
	return cleanupErr
}

func (s *Service) RevokeKey(fingerprint string, passphrase []byte, reason packet.ReasonForRevocation, reasonText string) error {
	stored, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return err
	}
	wasLocked, _ := stored.IsLocked()
	key, err := s.unlockPrivate(fingerprint, passphrase, false)
	if err != nil {
		return err
	}
	if err := key.GetEntity().Revoke(reason, strings.TrimSpace(reasonText), &packet.Config{}); err != nil {
		return fmt.Errorf("revoke key: %w", err)
	}
	if wasLocked {
		used, err := s.obtainPassphrase(fingerprint, passphrase)
		if err != nil {
			return err
		}
		key, err = gcrypto.PGP().LockKey(key, used)
		if err != nil {
			return fmt.Errorf("re-protect revoked key: %w", err)
		}
	}
	if err := s.store.SaveKey(key); err != nil {
		return err
	}
	return s.syncSharedPublicKeyProjection()
}

func (s *Service) GenerateRevocationCertificate(fingerprint string, passphrase []byte, reason packet.ReasonForRevocation, reasonText string) ([]byte, error) {
	stored, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return nil, err
	}
	if !stored.IsPrivate() {
		return nil, model.ErrNoPrivateKey
	}
	key, err := s.unlockPrivate(fingerprint, passphrase, false)
	if err != nil {
		return nil, err
	}
	entity := key.GetEntity()
	if entity == nil || entity.PrimaryKey == nil || entity.PrivateKey == nil {
		return nil, errors.New("OpenPGP certificate without private primary key")
	}
	publicEntity, err := clonePublicEntity(entity)
	if err != nil {
		return nil, err
	}
	publicEntity.PrivateKey = entity.PrivateKey
	if err := publicEntity.Revoke(reason, strings.TrimSpace(reasonText), &packet.Config{}); err != nil {
		return nil, fmt.Errorf("generate revocation certificate: %w", err)
	}
	publicEntity.PrivateKey = nil

	var binary bytes.Buffer
	if err := publicEntity.Serialize(&binary); err != nil {
		return nil, fmt.Errorf("serialize revocation certificate: %w", err)
	}
	var armored bytes.Buffer
	writer, err := armor.Encode(&armored, openpgp.PublicKeyType, nil)
	if err != nil {
		return nil, fmt.Errorf("armor revocation certificate: %w", err)
	}
	if _, err := writer.Write(binary.Bytes()); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("armor revocation certificate: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("armor revocation certificate: %w", err)
	}
	return armored.Bytes(), nil
}

func (s *Service) ApplyRevocationCertificate(fingerprint string, certificate []byte) (model.KeyInfo, error) {
	fingerprint = normalizeFingerprint(fingerprint)
	stored, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	storedEntity := stored.GetEntity()
	if storedEntity == nil || storedEntity.PrimaryKey == nil {
		return model.KeyInfo{}, errors.New("OpenPGP certificate without primary key")
	}
	certificateEntity, err := parseSingleRevocationCertificate(certificate)
	if err != nil {
		return model.KeyInfo{}, err
	}
	if normalizeFingerprint(fmt.Sprintf("%X", certificateEntity.PrimaryKey.Fingerprint)) != fingerprint {
		return model.KeyInfo{}, errors.New("revocation certificate does not match this key")
	}
	added := 0
	for _, revocation := range certificateEntity.Revocations {
		if revocation == nil || revocation.Packet == nil {
			continue
		}
		if err := storedEntity.PrimaryKey.VerifyRevocationSignature(revocation.Packet); err != nil {
			return model.KeyInfo{}, fmt.Errorf("verify revocation certificate: %w", err)
		}
		if appendRevocationIfMissing(storedEntity, revocation) {
			added++
		}
	}
	if added == 0 {
		return model.KeyInfo{}, errors.New("revocation certificate contains no new revocation signatures")
	}
	updated, err := gcrypto.NewKeyFromEntity(storedEntity)
	if err != nil {
		return model.KeyInfo{}, err
	}
	if err := s.store.SaveKey(updated); err != nil {
		return model.KeyInfo{}, err
	}
	if err := s.syncSharedPublicKeyProjection(); err != nil {
		return model.KeyInfo{}, err
	}
	info, err := s.KeyInfo(fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	if !info.Revoked {
		return model.KeyInfo{}, errors.New("revocation certificate did not revoke the key")
	}
	return info, nil
}

func clonePublicEntity(entity *openpgp.Entity) (*openpgp.Entity, error) {
	var buf bytes.Buffer
	if err := entity.Serialize(&buf); err != nil {
		return nil, fmt.Errorf("serialize public certificate: %w", err)
	}
	entities, err := openpgp.ReadKeyRing(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return nil, fmt.Errorf("parse public certificate: %w", err)
	}
	if len(entities) != 1 {
		return nil, errors.New("expected one OpenPGP certificate")
	}
	return entities[0], nil
}

func parseSingleRevocationCertificate(data []byte) (*openpgp.Entity, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New("empty revocation certificate")
	}
	var (
		entities openpgp.EntityList
		err      error
	)
	if bytes.HasPrefix(trimmed, []byte("-----BEGIN PGP")) {
		entities, err = openpgp.ReadArmoredKeyRing(bytes.NewReader(trimmed))
	} else {
		entities, err = openpgp.ReadKeyRing(bytes.NewReader(trimmed))
	}
	if err != nil {
		return nil, fmt.Errorf("parse revocation certificate: %w", err)
	}
	if len(entities) != 1 {
		return nil, errors.New("expected one revocation certificate")
	}
	entity := entities[0]
	if entity == nil || entity.PrimaryKey == nil {
		return nil, errors.New("OpenPGP revocation certificate without primary key")
	}
	if len(entity.Revocations) == 0 {
		return nil, errors.New("OpenPGP certificate has no revocation signatures")
	}
	return entity, nil
}

func appendRevocationIfMissing(entity *openpgp.Entity, revocation *packet.VerifiableSignature) bool {
	candidate, err := serializedRevocation(revocation)
	if err != nil {
		return false
	}
	for _, existing := range entity.Revocations {
		current, err := serializedRevocation(existing)
		if err == nil && bytes.Equal(current, candidate) {
			return false
		}
	}
	entity.Revocations = append(entity.Revocations, revocation)
	return true
}

func serializedRevocation(revocation *packet.VerifiableSignature) ([]byte, error) {
	if revocation == nil || revocation.Packet == nil {
		return nil, errors.New("nil revocation signature")
	}
	var buf bytes.Buffer
	if err := revocation.Packet.Serialize(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) SetKeyExpiration(fingerprint string, passphrase []byte, expiresAt *time.Time) (model.KeyInfo, error) {
	fingerprint = normalizeFingerprint(fingerprint)
	stored, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	if !stored.IsPrivate() {
		return model.KeyInfo{}, model.ErrNoPrivateKey
	}
	wasLocked, _ := stored.IsLocked()
	key, err := s.unlockPrivate(fingerprint, passphrase, false)
	if err != nil {
		return model.KeyInfo{}, err
	}
	entity := key.GetEntity()
	if entity == nil || entity.PrimaryKey == nil || entity.PrivateKey == nil {
		return model.KeyInfo{}, errors.New("OpenPGP secret key is incomplete")
	}
	lifetime, err := lifetimeForExpiration(entity.PrimaryKey.CreationTime, expiresAt)
	if err != nil {
		return model.KeyInfo{}, err
	}
	applyKeyLifetime(entity, lifetime)

	var serialized bytes.Buffer
	if err := entity.SerializePrivate(&serialized, &packet.Config{}); err != nil {
		return model.KeyInfo{}, fmt.Errorf("re-sign key expiration: %w", err)
	}
	updated, err := gcrypto.NewKey(serialized.Bytes())
	if err != nil {
		return model.KeyInfo{}, fmt.Errorf("reload updated key: %w", err)
	}
	if wasLocked {
		used, err := s.obtainPassphrase(fingerprint, passphrase)
		if err != nil {
			return model.KeyInfo{}, err
		}
		updated, err = gcrypto.PGP().LockKey(updated, used)
		if err != nil {
			return model.KeyInfo{}, fmt.Errorf("re-protect updated key: %w", err)
		}
	}
	if err := s.store.SaveKey(updated); err != nil {
		return model.KeyInfo{}, err
	}
	if err := s.syncSharedPublicKeyProjection(); err != nil {
		return model.KeyInfo{}, err
	}
	return s.KeyInfo(fingerprint)
}

func lifetimeForExpiration(createdAt time.Time, expiresAt *time.Time) (uint32, error) {
	if expiresAt == nil {
		return 0, nil
	}
	expires := expiresAt.UTC()
	if !expires.After(time.Now().UTC()) {
		return 0, errors.New("expiration must be in the future")
	}
	if !expires.After(createdAt) {
		return 0, errors.New("expiration must be after key creation")
	}
	seconds := expires.Sub(createdAt.UTC()).Seconds()
	if seconds <= 0 || seconds > float64(^uint32(0)) {
		return 0, errors.New("expiration exceeds the OpenPGP format limit")
	}
	return uint32(seconds), nil
}

func applyKeyLifetime(entity *openpgp.Entity, lifetime uint32) {
	setLifetime := func(sig *packet.Signature) {
		if sig != nil {
			value := lifetime
			sig.KeyLifetimeSecs = &value
		}
	}
	for _, direct := range entity.DirectSignatures {
		if direct != nil {
			setLifetime(direct.Packet)
		}
	}
	for _, identity := range entity.Identities {
		for _, self := range identity.SelfCertifications {
			if self != nil {
				setLifetime(self.Packet)
			}
		}
	}
	for index := range entity.Subkeys {
		for _, binding := range entity.Subkeys[index].Bindings {
			if binding != nil {
				setLifetime(binding.Packet)
			}
		}
	}
}

func (s *Service) unlockPrivate(fingerprint string, supplied []byte, remember bool) (*gcrypto.Key, error) {
	fingerprint = normalizeFingerprint(fingerprint)
	key, err := s.store.LoadKey(fingerprint)
	if err != nil {
		return nil, err
	}
	if !key.IsPrivate() {
		return nil, model.ErrNoPrivateKey
	}
	locked, err := key.IsLocked()
	if err != nil {
		return nil, fmt.Errorf("check key protection: %w", err)
	}
	if !locked {
		return key, nil
	}
	passphrase, err := s.obtainPassphrase(fingerprint, supplied)
	if err != nil {
		if errors.Is(err, model.ErrPassphraseRequired) {
			return nil, s.passphraseRequired(fingerprint)
		}
		return nil, err
	}
	unlocked, err := key.Unlock(passphrase)
	if err != nil {
		if len(supplied) > 0 {
			return nil, model.ErrInvalidPassphrase
		}
		// A stale cache or vault entry must not prevent a manual retry.
		s.cache.Delete(fingerprint)
		return nil, s.passphraseRequired(fingerprint)
	}
	s.cache.Put(fingerprint, passphrase, s.cacheTTL())
	if remember {
		if err := s.secrets.Set(fingerprint, passphrase); err != nil {
			return nil, err
		}
	}
	return unlocked, nil
}

func (s *Service) passphraseRequired(fingerprint string) *model.PassphraseRequiredError {
	info, _ := s.KeyInfo(fingerprint)
	return &model.PassphraseRequiredError{Fingerprint: fingerprint, Identity: info.PrimaryIdentity()}
}

func (s *Service) obtainPassphrase(fingerprint string, supplied []byte) ([]byte, error) {
	if len(supplied) > 0 {
		return append([]byte(nil), supplied...), nil
	}
	if passphrase, ok := s.cache.Get(fingerprint); ok {
		return passphrase, nil
	}
	passphrase, err := s.secrets.Get(normalizeFingerprint(fingerprint))
	if err == nil && len(passphrase) > 0 {
		return passphrase, nil
	}
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		// Platform vault unavailability must not block a manual passphrase prompt.
		return nil, model.ErrPassphraseRequired
	}
	return nil, model.ErrPassphraseRequired
}

func (s *Service) cacheTTL() time.Duration {
	minutes := s.Settings().PassphraseCacheMinutes
	if minutes < 1 {
		minutes = 1
	}
	return time.Duration(minutes) * time.Minute
}

func normalizeFingerprint(value string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(value), " ", ""))
}

func extractKeyInfo(key *gcrypto.Key, metadata model.KeyMetadata) (model.KeyInfo, error) {
	entity := key.GetEntity()
	if entity == nil || entity.PrimaryKey == nil {
		return model.KeyInfo{}, errors.New("OpenPGP certificate without primary key")
	}
	fingerprint := normalizeFingerprint(key.GetFingerprint())
	if metadata.Fingerprint == "" {
		metadata = model.KeyMetadata{Fingerprint: fingerprint, Trust: model.TrustUnknown, ImportedAt: time.Now().UTC()}
	}

	identities := make([]string, 0, len(entity.Identities))
	type identity struct{ name, email, comment, rendered string }
	parsed := make([]identity, 0, len(entity.Identities))
	for _, item := range entity.Identities {
		if item == nil || item.UserId == nil {
			continue
		}
		rendered := item.UserId.Id
		if rendered == "" {
			rendered = strings.TrimSpace(item.UserId.Name + " <" + item.UserId.Email + ">")
		}
		parsed = append(parsed, identity{item.UserId.Name, item.UserId.Email, item.UserId.Comment, rendered})
	}
	sort.Slice(parsed, func(i, j int) bool { return parsed[i].rendered < parsed[j].rendered })
	for _, item := range parsed {
		identities = append(identities, item.rendered)
	}
	var name, email, comment string
	if len(parsed) > 0 {
		name, email, comment = parsed[0].name, parsed[0].email, parsed[0].comment
	}

	bits, _ := entity.PrimaryKey.BitLength()
	algorithm := algorithmName(entity.PrimaryKey.PubKeyAlgo)
	switch algorithm {
	case "EdDSA":
		bits = 256
	case "ECDSA":
		if curve, err := entity.PrimaryKey.Curve(); err == nil {
			switch curve {
			case packet.CurveNistP256:
				bits = 256
			case packet.CurveNistP384:
				bits = 384
			case packet.CurveNistP521:
				bits = 521
			}
		}
	}
	created := entity.PrimaryKey.CreationTime
	var expiresAt *time.Time
	if selfSignature, err := entity.PrimarySelfSignature(time.Time{}, &packet.Config{}); err == nil &&
		selfSignature != nil && selfSignature.KeyLifetimeSecs != nil && *selfSignature.KeyLifetimeSecs > 0 {
		expires := created.Add(time.Duration(*selfSignature.KeyLifetimeSecs) * time.Second)
		expiresAt = &expires
	}
	locked := false
	if key.IsPrivate() {
		locked, _ = key.IsLocked()
	}
	now := time.Now()
	return model.KeyInfo{
		Fingerprint: fingerprint,
		KeyID:       strings.ToUpper(key.GetHexKeyID()),
		ShortKeyID:  shortKeyID(key.GetHexKeyID()),
		Name:        name,
		Email:       email,
		Comment:     comment,
		UserIDs:     identities,
		Algorithm:   algorithm,
		Bits:        int(bits),
		CreatedAt:   created,
		ExpiresAt:   expiresAt,
		IsPrivate:   key.IsPrivate(),
		IsLocked:    locked,
		CanEncrypt:  key.CanEncrypt(now.Unix()),
		CanVerify:   key.CanVerify(now.Unix()),
		Expired:     key.IsExpired(now.Unix()),
		Revoked:     key.IsRevoked(now.Unix()),
		Metadata:    metadata,
	}, nil
}

func shortKeyID(value string) string {
	value = strings.ToUpper(value)
	if len(value) > 8 {
		return value[len(value)-8:]
	}
	return value
}

func algorithmName(algorithm packet.PublicKeyAlgorithm) string {
	switch algorithm {
	case packet.PubKeyAlgoRSA, packet.PubKeyAlgoRSAEncryptOnly, packet.PubKeyAlgoRSASignOnly:
		return "RSA"
	case packet.PubKeyAlgoDSA:
		return "DSA"
	case packet.PubKeyAlgoElGamal:
		return "ElGamal"
	case packet.PubKeyAlgoECDSA:
		return "ECDSA"
	case packet.PubKeyAlgoECDH:
		return "ECDH"
	case packet.PubKeyAlgoEdDSA, packet.PubKeyAlgoEd25519:
		return "EdDSA"
	default:
		return fmt.Sprintf("OpenPGP (%d)", algorithm)
	}
}
