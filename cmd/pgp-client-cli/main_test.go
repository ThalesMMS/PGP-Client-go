package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	pgpcore "github.com/ThalesMMS/PGP-Client-go/internal/pgp"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

func TestShareEncryptUsesPublicKeyBundle(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	bob, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Bob",
		Email:      "bob@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("bob-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	publicBundle, err := service.ExportPublic(bob.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	keysPath := filepath.Join(directory, "keys.pgp")
	input := filepath.Join(directory, "shared.txt")
	encrypted := filepath.Join(directory, "shared.txt.gpg")
	decrypted := filepath.Join(directory, "shared.txt.out")
	payload := []byte("share extension CLI encryption")
	for path, data := range map[string][]byte{
		keysPath: publicBundle,
		input:    payload,
	} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := shareEncryptFile([]string{"--keys", keysPath, "--recipient", bob.Fingerprint, input, encrypted}); err != nil {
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
		t.Fatalf("decrypted payload = %q, want %q", actual, payload)
	}
}
