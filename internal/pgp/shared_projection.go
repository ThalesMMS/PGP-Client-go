package pgp

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	gcrypto "github.com/ProtonMail/gopenpgp/v3/crypto"

	"github.com/ThalesMMS/PGP-Client-go/internal/fileutil"
)

const (
	sharedProjectionDirName  = "shared"
	sharedProjectionFileName = "keys.pgp"
)

// SharedPublicKeyProjectionPath returns the local public-key bundle path used
// by macOS integration surfaces that must never receive secret key material.
func (s *Service) SharedPublicKeyProjectionPath() string {
	return filepath.Join(s.store.Root(), sharedProjectionDirName, sharedProjectionFileName)
}

// SyncSharedPublicKeyProjection rewrites the public-only key projection from
// the canonical key store. Private keys are exported as public certificates.
func (s *Service) SyncSharedPublicKeyProjection() error {
	keys, err := s.store.LoadAllKeys()
	if err != nil {
		return err
	}
	projection, err := sharedPublicKeyProjection(keys)
	if err != nil {
		return err
	}
	return fileutil.AtomicWrite(s.SharedPublicKeyProjectionPath(), projection, 0o644, 0o700)
}

func (s *Service) syncSharedPublicKeyProjection() error {
	if err := s.SyncSharedPublicKeyProjection(); err != nil {
		return fmt.Errorf("sync shared public key projection: %w", err)
	}
	return nil
}

func sharedPublicKeyProjection(keys []*gcrypto.Key) ([]byte, error) {
	var projected bytes.Buffer
	for _, key := range keys {
		if key == nil {
			continue
		}
		armored, err := key.GetArmoredPublicKey()
		if err != nil {
			return nil, fmt.Errorf("export public projection: %w", err)
		}
		armored = strings.TrimSpace(armored)
		if armored == "" {
			continue
		}
		projected.WriteString(armored)
		projected.WriteByte('\n')
	}
	return projected.Bytes(), nil
}
