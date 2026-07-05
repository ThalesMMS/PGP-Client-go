package pgp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/clearsign"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	gcrypto "github.com/ProtonMail/gopenpgp/v3/crypto"

	"github.com/ThalesMMS/PGP-Client-go/internal/fileutil"
	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

var (
	cleartextBegin          = []byte("-----BEGIN PGP SIGNED MESSAGE-----")
	cleartextSignatureBegin = []byte("-----BEGIN PGP SIGNATURE-----")
	cleartextSignatureEnd   = []byte("-----END PGP SIGNATURE-----")
	cleartextDashEscape     = []byte("- ")
	cleartextCRLF           = []byte("\r\n")
	cleartextLF             = []byte("\n")
	cleartextAllowedHashes  = map[string]struct{}{
		"MD5": {}, "SHA1": {}, "RIPEMD160": {}, "SHA224": {}, "SHA256": {}, "SHA384": {}, "SHA512": {}, "SHA3-256": {}, "SHA3-512": {},
	}
)

// EncryptFile performs streaming encryption and atomically replaces outputPath
// only after the OpenPGP writer has closed successfully.
func (s *Service) EncryptFile(ctx context.Context, inputPath, outputPath string, req model.EncryptRequest) error {
	builder := gcrypto.PGP().Encryption()
	if len(req.RecipientFingerprints) > 0 {
		recipients, err := s.publicKeyRing(req.RecipientFingerprints, true)
		if err != nil {
			return err
		}
		builder = builder.Recipients(recipients)
	} else if len(req.Password) > 0 {
		builder = builder.Password(append([]byte(nil), req.Password...))
	} else {
		return model.ErrNoRecipients
	}
	if req.SignerFingerprint != "" {
		signer, err := s.unlockPrivate(req.SignerFingerprint, req.SignerPassphrase, false)
		if err != nil {
			return err
		}
		builder = builder.SigningKey(signer)
	}
	if req.Compress {
		builder = builder.Compress()
	}
	if req.UTF8 {
		builder = builder.Utf8()
	}
	handle, err := builder.New()
	if err != nil {
		return err
	}
	defer handle.ClearPrivateParams()

	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()
	return atomicOutput(outputPath, 0o600, func(output *os.File) error {
		encoding := int8(gcrypto.Bytes)
		if req.Armor {
			encoding = gcrypto.Armor
		}
		writer, err := handle.EncryptingWriter(output, encoding)
		if err != nil {
			return err
		}
		if _, err := copyWithContext(ctx, writer, input); err != nil {
			_ = writer.Close()
			return err
		}
		return writer.Close()
	})
}

// EncryptFileWithPublicKeyBundle encrypts a file using only the supplied public
// key bundle. It is intended for extension surfaces that receive a public-only
// App Group projection and must not read the canonical app key store.
func EncryptFileWithPublicKeyBundle(ctx context.Context, inputPath, outputPath string, publicKeyBundle []byte, req model.EncryptRequest) error {
	if len(req.Password) > 0 {
		return errors.New("public key bundle encryption does not support password mode")
	}
	if strings.TrimSpace(req.SignerFingerprint) != "" {
		return errors.New("public key bundle encryption does not support signing")
	}
	keys, err := storage.ParseKeyBundle(publicKeyBundle)
	if err != nil {
		return err
	}
	recipients, err := publicKeyRingFromKeys(keys, req.RecipientFingerprints, true)
	if err != nil {
		return err
	}

	builder := gcrypto.PGP().Encryption().Recipients(recipients)
	if req.Compress {
		builder = builder.Compress()
	}
	if req.UTF8 {
		builder = builder.Utf8()
	}
	handle, err := builder.New()
	if err != nil {
		return err
	}
	defer handle.ClearPrivateParams()

	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()
	return atomicOutput(outputPath, 0o600, func(output *os.File) error {
		encoding := int8(gcrypto.Bytes)
		if req.Armor {
			encoding = gcrypto.Armor
		}
		writer, err := handle.EncryptingWriter(output, encoding)
		if err != nil {
			return err
		}
		if _, err := copyWithContext(ctx, writer, input); err != nil {
			_ = writer.Close()
			return err
		}
		return writer.Close()
	})
}

func publicKeyRingFromKeys(keys []*gcrypto.Key, fingerprints []string, requireEncryption bool) (*gcrypto.KeyRing, error) {
	if len(fingerprints) == 0 {
		return nil, model.ErrNoRecipients
	}
	byFingerprint := make(map[string]*gcrypto.Key, len(keys))
	for _, key := range keys {
		if key == nil {
			continue
		}
		fingerprint := normalizeFingerprint(key.GetFingerprint())
		if fingerprint == "" {
			continue
		}
		byFingerprint[fingerprint] = key
	}

	ring, _ := gcrypto.NewKeyRing(nil)
	seen := make(map[string]bool, len(fingerprints))
	for _, fingerprint := range fingerprints {
		fingerprint = normalizeFingerprint(fingerprint)
		if fingerprint == "" || seen[fingerprint] {
			continue
		}
		seen[fingerprint] = true
		key, ok := byFingerprint[fingerprint]
		if !ok {
			return nil, model.ErrKeyNotFound
		}
		public, err := publicKeyMaterial(key)
		if err != nil {
			return nil, fmt.Errorf("extract public key: %w", err)
		}
		if requireEncryption && !public.CanEncrypt(time.Now().Unix()) {
			return nil, fmt.Errorf("%s: key is not suitable for encryption", fingerprint)
		}
		if err := ring.AddKey(public); err != nil {
			return nil, err
		}
	}
	if ring.CountEntities() == 0 {
		return nil, model.ErrNoRecipients
	}
	return ring, nil
}

// DecryptFile streams plaintext to a temporary file. Signature details are
// returned after the input has been consumed completely.
func (s *Service) DecryptFile(ctx context.Context, inputPath, outputPath string, req model.DecryptRequest) (model.DecryptResult, error) {
	var result model.DecryptResult
	envelope, inspectErr := inspectEncryptionFile(inputPath)
	if inspectErr == nil {
		result.RecipientKeyIDs = append([]string(nil), envelope.recipientIDs...)
		result.UsedSymmetricMode = envelope.symmetricRecipient && !envelope.hasPublicRecipient()
		if result.UsedSymmetricMode && len(req.Password) == 0 {
			return result, model.ErrPasswordRequired
		}
	}

	var privateRing *gcrypto.KeyRing
	var required *model.PassphraseRequiredError
	needPrivateKeys := inspectErr != nil || envelope.hasPublicRecipient() || !envelope.symmetricRecipient
	if len(req.Password) > 0 && envelope.symmetricRecipient {
		// A password recipient is sufficient. Avoid prompting for unrelated
		// locked private keys in mixed or symmetric-only messages.
		needPrivateKeys = false
	}
	if needPrivateKeys {
		lookupIDs := envelope.recipientIDs
		if inspectErr != nil || envelope.anonymousRecipient {
			lookupIDs = nil
		}
		var err error
		privateRing, required, err = s.decryptionKeyRing(lookupIDs, req.Passphrases)
		if err != nil {
			return result, err
		}
	}
	builder := gcrypto.PGP().Decryption().MaxDecompressedMessageSize(16 << 30)
	if privateRing != nil && privateRing.CountEntities() > 0 {
		builder = builder.DecryptionKeys(privateRing)
	}
	if len(req.Password) > 0 {
		builder = builder.Password(append([]byte(nil), req.Password...))
		result.UsedSymmetricMode = true
	}
	if (privateRing == nil || privateRing.CountEntities() == 0) && len(req.Password) == 0 {
		if required != nil {
			return result, required
		}
		return result, model.ErrNoPrivateKey
	}
	verificationRing, _ := s.allPublicKeyRing()
	if verificationRing != nil && verificationRing.CountEntities() > 0 {
		builder = builder.VerificationKeys(verificationRing)
	}
	if req.UTF8 {
		builder = builder.Utf8()
	}
	handle, err := builder.New()
	if err != nil {
		return result, err
	}
	defer handle.ClearPrivateParams()
	input, err := os.Open(inputPath)
	if err != nil {
		return result, err
	}
	defer input.Close()

	err = atomicOutput(outputPath, 0o600, func(output *os.File) error {
		reader, err := handle.DecryptingReader(input, gcrypto.Auto)
		if err != nil {
			return err
		}
		if metadata := reader.GetMetadata(); metadata != nil {
			result.Filename = metadata.Filename()
		}
		if _, err := copyWithContext(ctx, output, reader); err != nil {
			return err
		}
		verification, err := reader.VerifySignature()
		if err != nil {
			return err
		}
		fillDecryptSignature(&result, verification)
		return nil
	})
	if err != nil {
		if required != nil {
			return result, required
		}
		return result, fmt.Errorf("decrypt file: %w", err)
	}
	return result, nil
}

type encryptionEnvelope struct {
	recipientIDs       []string
	anonymousRecipient bool
	symmetricRecipient bool
}

func (envelope encryptionEnvelope) hasPublicRecipient() bool {
	return envelope.anonymousRecipient || len(envelope.recipientIDs) > 0
}

// inspectEncryptionFile parses only the OpenPGP session-key packet prefix. It
// never consumes the encrypted payload and therefore preserves streaming file
// operations while allowing the UI to request the correct private-key secret.
func inspectEncryptionFile(path string) (encryptionEnvelope, error) {
	file, err := os.Open(path)
	if err != nil {
		return encryptionEnvelope{}, err
	}
	defer file.Close()

	header := make([]byte, 128)
	n, readErr := file.Read(header)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return encryptionEnvelope{}, readErr
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return encryptionEnvelope{}, err
	}

	var source io.Reader = file
	if bytes.Contains(header[:n], []byte("-----BEGIN PGP MESSAGE-----")) {
		block, err := armor.Decode(file)
		if err != nil {
			return encryptionEnvelope{}, err
		}
		if block == nil || block.Type != "PGP MESSAGE" {
			return encryptionEnvelope{}, errors.New("ASCII armor block is not a PGP message")
		}
		source = block.Body
	}
	return inspectEncryptionPackets(source)
}

func inspectEncryptionPackets(source io.Reader) (encryptionEnvelope, error) {
	packets := packet.NewReader(source)
	seen := make(map[string]struct{})
	var envelope encryptionEnvelope
	for {
		item, err := packets.Next()
		if errors.Is(err, io.EOF) {
			return envelope, nil
		}
		if err != nil {
			return encryptionEnvelope{}, err
		}
		switch typed := item.(type) {
		case *packet.EncryptedKey:
			if typed.KeyId == 0 {
				envelope.anonymousRecipient = true
				continue
			}
			keyID := fmt.Sprintf("%016X", typed.KeyId)
			if _, ok := seen[keyID]; !ok {
				seen[keyID] = struct{}{}
				envelope.recipientIDs = append(envelope.recipientIDs, keyID)
			}
		case *packet.SymmetricKeyEncrypted:
			envelope.symmetricRecipient = true
		case *packet.SymmetricallyEncrypted, *packet.AEADEncrypted:
			return envelope, nil
		}
	}
}

func (s *Service) SignFile(ctx context.Context, inputPath, outputPath string, req model.SignRequest) error {
	if req.Mode == model.SignatureCleartext {
		signer, err := s.unlockPrivate(req.SignerFingerprint, req.Passphrase, false)
		if err != nil {
			return err
		}
		entity := signer.GetEntity()
		if entity == nil {
			return model.ErrNoPrivateKey
		}
		signingKey, ok := entity.SigningKey(time.Now(), nil)
		if !ok || signingKey.PrivateKey == nil {
			return model.ErrNoPrivateKey
		}
		input, err := os.Open(inputPath)
		if err != nil {
			return err
		}
		defer input.Close()
		return atomicOutput(outputPath, 0o644, func(output *os.File) error {
			writer, err := clearsign.Encode(output, signingKey.PrivateKey, nil)
			if err != nil {
				return err
			}
			if _, err := copyWithContext(ctx, writer, input); err != nil {
				_ = writer.Close()
				return err
			}
			return writer.Close()
		})
	}
	signer, err := s.unlockPrivate(req.SignerFingerprint, req.Passphrase, false)
	if err != nil {
		return err
	}
	builder := gcrypto.PGP().Sign().SigningKey(signer)
	if req.Mode == model.SignatureDetached {
		builder = builder.Detached()
	}
	if req.UTF8 {
		builder = builder.Utf8()
	}
	handle, err := builder.New()
	if err != nil {
		return err
	}
	defer handle.ClearPrivateParams()
	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()
	return atomicOutput(outputPath, 0o644, func(output *os.File) error {
		encoding := int8(gcrypto.Bytes)
		if req.Armor {
			encoding = gcrypto.Armor
		}
		writer, err := handle.SigningWriter(output, encoding)
		if err != nil {
			return err
		}
		if _, err := copyWithContext(ctx, writer, input); err != nil {
			_ = writer.Close()
			return err
		}
		return writer.Close()
	})
}

func (s *Service) VerifyFile(ctx context.Context, dataPath, signaturePath, outputPath string, req model.VerifyRequest) (model.VerifyResult, error) {
	if req.Mode == model.SignatureCleartext {
		return s.verifyCleartextFile(ctx, signaturePath, outputPath)
	}

	ring, err := s.allPublicKeyRing()
	if err != nil {
		return model.VerifyResult{}, err
	}
	if ring == nil || ring.CountEntities() == 0 {
		return model.VerifyResult{}, model.ErrNoVerificationKeys
	}
	builder := gcrypto.PGP().Verify().VerificationKeys(ring).MaxDecompressedMessageSize(16 << 30)
	if req.UTF8 {
		builder = builder.Utf8()
	}
	handle, err := builder.New()
	if err != nil {
		return model.VerifyResult{}, err
	}

	signature, err := os.Open(signaturePath)
	if err != nil {
		return model.VerifyResult{}, err
	}
	defer signature.Close()

	// Use an interface-typed nil for inline signatures. Passing a typed nil
	// *os.File would create a non-nil interface and incorrectly select the
	// detached-signature path inside GopenPGP.
	var detachedData gcrypto.Reader
	var dataFile *os.File
	if req.Mode == model.SignatureDetached {
		dataFile, err = os.Open(dataPath)
		if err != nil {
			return model.VerifyResult{}, err
		}
		defer dataFile.Close()
		detachedData = dataFile
	}

	reader, err := handle.VerifyingReader(detachedData, signature, gcrypto.Auto)
	if err != nil {
		return model.VerifyResult{}, err
	}

	var pending *fileutil.PendingFile
	if req.Mode != model.SignatureDetached && outputPath != "" {
		pending, err = fileutil.NewPending(outputPath, 0o644, 0o755)
		if err != nil {
			return model.VerifyResult{}, err
		}
		defer pending.Abort()
		if _, err := copyWithContext(ctx, pending.File, reader); err != nil {
			return model.VerifyResult{}, err
		}
	} else if _, err := copyWithContext(ctx, io.Discard, reader); err != nil {
		return model.VerifyResult{}, err
	}

	verification, err := reader.VerifySignature()
	if err != nil {
		return model.VerifyResult{}, err
	}
	result := model.VerifyResult{}
	fillVerifyResult(&result, verification)

	// Never expose inline plaintext as "verified" until the cryptographic
	// validation has completed successfully.
	if pending != nil && result.Valid {
		if err := pending.Commit(); err != nil {
			return model.VerifyResult{}, err
		}
	}
	return result, nil
}

func (s *Service) verifyCleartextFile(ctx context.Context, signaturePath, outputPath string) (model.VerifyResult, error) {
	ring, err := s.allPublicKeyRing()
	if err != nil {
		return model.VerifyResult{}, err
	}
	if ring == nil || ring.CountEntities() == 0 {
		return model.VerifyResult{}, model.ErrNoVerificationKeys
	}
	builder := gcrypto.PGP().Verify().VerificationKeys(ring).MaxDecompressedMessageSize(16 << 30).Utf8()
	handle, err := builder.New()
	if err != nil {
		return model.VerifyResult{}, err
	}

	input, err := os.Open(signaturePath)
	if err != nil {
		return model.VerifyResult{}, err
	}
	defer input.Close()

	signed, err := os.CreateTemp(filepath.Dir(signaturePath), ".cleartext-signed-*")
	if err != nil {
		return model.VerifyResult{}, err
	}
	defer func() {
		_ = signed.Close()
		_ = os.Remove(signed.Name())
	}()

	var pending *fileutil.PendingFile
	plaintext := io.Discard
	if outputPath != "" {
		pending, err = fileutil.NewPending(outputPath, 0o644, 0o755)
		if err != nil {
			return model.VerifyResult{}, err
		}
		defer pending.Abort()
		plaintext = pending.File
	}

	var armoredSignature bytes.Buffer
	if err := streamCleartextSignedMessage(ctx, input, signed, plaintext, &armoredSignature); err != nil {
		return model.VerifyResult{}, err
	}
	if _, err := signed.Seek(0, io.SeekStart); err != nil {
		return model.VerifyResult{}, err
	}
	reader, err := handle.VerifyingReader(signed, bytes.NewReader(armoredSignature.Bytes()), gcrypto.Auto)
	if err != nil {
		return model.VerifyResult{}, err
	}
	if _, err := copyWithContext(ctx, io.Discard, reader); err != nil {
		return model.VerifyResult{}, err
	}
	verification, err := reader.VerifySignature()
	if err != nil {
		return model.VerifyResult{}, err
	}
	result := model.VerifyResult{}
	fillVerifyResult(&result, verification)
	if pending != nil && result.Valid {
		if err := pending.Commit(); err != nil {
			return model.VerifyResult{}, err
		}
	}
	return result, nil
}

func streamCleartextSignedMessage(ctx context.Context, source io.Reader, signed, plaintext, armoredSignature io.Writer) error {
	reader := bufio.NewReader(source)
	for {
		line, err := readCleartextLine(ctx, reader)
		if errors.Is(err, io.EOF) {
			return errors.New("cleartext signed message not found")
		}
		if err != nil {
			return err
		}
		if bytes.Equal(line, cleartextBegin) {
			break
		}
	}
	for {
		line, err := readCleartextLine(ctx, reader)
		if err != nil {
			return errors.New("invalid cleartext signed message headers")
		}
		if len(strings.TrimSpace(string(line))) == 0 {
			break
		}
		if err := validateCleartextHeader(line); err != nil {
			return err
		}
	}

	firstLine := true
	for {
		line, err := readCleartextLine(ctx, reader)
		if err != nil {
			return errors.New("incomplete cleartext signed message")
		}
		if bytes.Equal(line, cleartextSignatureBegin) {
			if err := writeCleartextLine(ctx, armoredSignature, line); err != nil {
				return err
			}
			return copyCleartextSignatureArmor(ctx, reader, armoredSignature)
		}
		if firstLine {
			firstLine = false
		} else {
			if err := writeAllWithContext(ctx, signed, cleartextCRLF); err != nil {
				return err
			}
			if err := writeAllWithContext(ctx, plaintext, cleartextLF); err != nil {
				return err
			}
		}
		if bytes.HasPrefix(line, cleartextDashEscape) {
			line = line[len(cleartextDashEscape):]
		}
		line = bytes.TrimRight(line, " \t")
		if err := writeAllWithContext(ctx, signed, line); err != nil {
			return err
		}
		if err := writeAllWithContext(ctx, plaintext, line); err != nil {
			return err
		}
	}
}

func validateCleartextHeader(line []byte) error {
	for _, r := range string(line) {
		if r < 0x20 || r > 0x7e {
			return errors.New("invalid cleartext signed message header")
		}
	}
	separator := bytes.IndexByte(line, ':')
	if separator < 0 {
		return errors.New("invalid cleartext signed message header")
	}
	key := strings.TrimSpace(string(line[:separator]))
	if key != "Hash" {
		return errors.New("unsupported cleartext signed message header")
	}
	values := strings.Split(string(line[separator+1:]), ",")
	for _, value := range values {
		value = strings.ToUpper(strings.TrimSpace(value))
		if _, ok := cleartextAllowedHashes[value]; !ok {
			return errors.New("unsupported cleartext signed message hash")
		}
	}
	return nil
}

func copyCleartextSignatureArmor(ctx context.Context, reader *bufio.Reader, output io.Writer) error {
	for {
		line, err := readCleartextLine(ctx, reader)
		if err != nil {
			return errors.New("incomplete cleartext signature armor")
		}
		if err := writeCleartextLine(ctx, output, line); err != nil {
			return err
		}
		if bytes.Equal(line, cleartextSignatureEnd) {
			break
		}
	}
	for {
		line, err := readCleartextLine(ctx, reader)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(line)) != "" {
			return errors.New("cleartext message has trailing text")
		}
	}
}

func readCleartextLine(ctx context.Context, reader *bufio.Reader) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	line, err := reader.ReadBytes('\n')
	if len(line) == 0 {
		return nil, err
	}
	line = bytes.TrimSuffix(line, []byte{'\n'})
	line = bytes.TrimSuffix(line, []byte{'\r'})
	return line, nil
}

func writeCleartextLine(ctx context.Context, writer io.Writer, line []byte) error {
	if err := writeAllWithContext(ctx, writer, line); err != nil {
		return err
	}
	return writeAllWithContext(ctx, writer, cleartextLF)
}

func writeAllWithContext(ctx context.Context, writer io.Writer, data []byte) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	written, err := writer.Write(data)
	if err != nil {
		return err
	}
	if written != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

func atomicBytes(path string, data []byte, mode os.FileMode) error {
	return fileutil.AtomicWrite(path, data, mode, 0o755)
}

func atomicOutput(path string, mode os.FileMode, write func(*os.File) error) error {
	return fileutil.AtomicOutput(path, mode, 0o755, write)
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buffer := make([]byte, 128*1024)
	var total int64
	for {
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}
		n, readErr := src.Read(buffer)
		if n > 0 {
			written, writeErr := dst.Write(buffer[:n])
			total += int64(written)
			if writeErr != nil {
				return total, writeErr
			}
			if written != n {
				return total, io.ErrShortWrite
			}
		}
		if errors.Is(readErr, io.EOF) {
			return total, nil
		}
		if readErr != nil {
			return total, readErr
		}
	}
}
