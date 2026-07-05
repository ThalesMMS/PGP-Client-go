package pgp

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gcrypto "github.com/ProtonMail/gopenpgp/v3/crypto"

	"github.com/ThalesMMS/PGP-Client-go/internal/fileutil"
)

const (
	sharedProjectionDirName    = "shared"
	sharedProjectionFileName   = "keys.pgp"
	sharedAppGroupIdentifier   = "group.com.thalesmms.pgpclientgo.shared"
	sharedAppGroupContainerEnv = "PGP_CLIENT_GO_APP_GROUP_CONTAINER"
)

// SharedPublicKeyProjectionPath returns the local public-key bundle path used
// by macOS integration surfaces that must never receive secret key material.
func (s *Service) SharedPublicKeyProjectionPath() string {
	return filepath.Join(s.store.Root(), sharedProjectionDirName, sharedProjectionFileName)
}

// SharedPublicKeyProjectionPaths returns every public-key projection destination
// the service can currently write. The local config-root copy is always first.
func (s *Service) SharedPublicKeyProjectionPaths() []string {
	return sharedPublicKeyProjectionPaths(s.store.Root())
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
	var syncErr error
	for _, path := range s.SharedPublicKeyProjectionPaths() {
		if err := fileutil.AtomicWrite(path, projection, 0o644, 0o700); err != nil {
			syncErr = errors.Join(syncErr, fmt.Errorf("write shared public key projection %s: %w", path, err))
		}
	}
	return syncErr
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

func sharedPublicKeyProjectionPaths(root string) []string {
	local := filepath.Join(root, sharedProjectionDirName, sharedProjectionFileName)
	paths := []string{local}
	if container := sharedAppGroupContainerPath(); container != "" {
		paths = append(paths, filepath.Join(container, sharedProjectionFileName))
	}
	return uniqueNonEmptyPaths(paths)
}

func sharedAppGroupContainerPath() string {
	if value := strings.TrimSpace(os.Getenv(sharedAppGroupContainerEnv)); value != "" {
		return value
	}
	return platformSharedAppGroupContainerPath(sharedAppGroupIdentifier)
}

// SharedAppGroupContainerPath returns the macOS App Group container path used by
// native extension surfaces, honoring the deterministic test override.
func SharedAppGroupContainerPath() string {
	return sharedAppGroupContainerPath()
}

func uniqueNonEmptyPaths(paths []string) []string {
	seen := make(map[string]struct{}, len(paths))
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		path = filepath.Clean(strings.TrimSpace(path))
		if path == "." {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		result = append(result, path)
	}
	return result
}
