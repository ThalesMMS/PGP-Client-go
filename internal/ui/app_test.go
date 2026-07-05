//go:build ci

package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fynedesktop "fyne.io/fyne/v2/driver/desktop"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/ProtonMail/go-crypto/openpgp/packet"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	pgpcore "github.com/ThalesMMS/PGP-Client-go/internal/pgp"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

func TestDesktopPagesRender(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}

	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	for _, page := range []pageID{pageKeyring, pageEncrypt, pageDecrypt, pageSign, pageVerify} {
		desktop.showPage(page)
		if markup := fynetest.RenderObjectToMarkup(desktop.content); markup == "" {
			t.Fatalf("page %q rendered empty markup", page)
		}
	}
}

func TestDesktopSidebarUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	labels := buttonLabels(desktop.window.Content())
	for _, want := range []string{"Chaves", "Criptografar", "Descriptografar", "Assinar", "Verificar", "Preferências", "Bloquear agora", "Revelar"} {
		if !labels[want] {
			t.Fatalf("localized button %q not found in %v", want, labels)
		}
	}

	texts := textLabels(desktop.window.Content())
	if !texts["Pronto"] {
		t.Fatalf("localized status label not found in %v", texts)
	}

	lockButton := findButtonByLabel(desktop.window.Content(), "Bloquear agora")
	if lockButton == nil {
		t.Fatal("localized lock button not found")
	}
	lockButton.OnTapped()
	if desktop.status.Text != "Sessão sensível bloqueada" {
		t.Fatalf("lock status = %q", desktop.status.Text)
	}
}

func TestMainMenuDefinesMacPGPShortcuts(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	menu := desktop.mainMenu()
	for _, tt := range []struct {
		menu     string
		item     string
		key      fyne.KeyName
		modifier fyne.KeyModifier
	}{
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuNewKey), key: fyne.KeyN, modifier: fyne.KeyModifierShortcutDefault},
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuImportKey), key: fyne.KeyI, modifier: fyne.KeyModifierShortcutDefault},
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuBackup), key: fyne.KeyB, modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuRestore), key: fyne.KeyR, modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuEncryptClipboard), key: fyne.KeyE, modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
		{menu: desktop.tr(textMenuFile), item: desktop.tr(textMenuDecryptClipboard), key: fyne.KeyD, modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
		{menu: desktop.tr(textMenuKeys), item: desktop.tr(textMenuSearch), key: fyne.KeyK, modifier: fyne.KeyModifierShortcutDefault},
		{menu: desktop.tr(textMenuKeys), item: desktop.tr(textMenuLock), key: fyne.KeyL, modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierControl},
	} {
		t.Run(tt.item, func(t *testing.T) {
			item := findMenuItem(menu, tt.menu, tt.item)
			if item == nil {
				t.Fatalf("menu item %q/%q not found", tt.menu, tt.item)
			}
			shortcut, ok := item.Shortcut.(*fynedesktop.CustomShortcut)
			if !ok {
				t.Fatalf("shortcut for %q = %T, want desktop.CustomShortcut", tt.item, item.Shortcut)
			}
			if shortcut.KeyName != tt.key || shortcut.Modifier != tt.modifier {
				t.Fatalf("shortcut for %q = key %q modifier %v, want key %q modifier %v", tt.item, shortcut.KeyName, shortcut.Modifier, tt.key, tt.modifier)
			}
		})
	}
}

func TestClipboardTextEncryptionUsesSelectedRecipients(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.workflow.Encrypt.TextRecipientKeys = []string{alice.Fingerprint}
	desktop.workflow.Encrypt.TextCompress = true
	encrypted, err := desktop.encryptClipboardText("clipboard secret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(encrypted, "BEGIN PGP MESSAGE") {
		t.Fatalf("encrypted clipboard did not produce ASCII armor: %q", encrypted)
	}
	if desktop.workflow.Encrypt.TextInput != "clipboard secret" || desktop.workflow.Encrypt.TextOutput != encrypted {
		t.Fatalf("encrypt workflow state = input %q output %q", desktop.workflow.Encrypt.TextInput, desktop.workflow.Encrypt.TextOutput)
	}

	result, err := service.Decrypt(model.DecryptRequest{
		Ciphertext: []byte(encrypted),
		Passphrases: map[string][]byte{
			alice.Fingerprint: []byte("alice-long-passphrase"),
		},
		UTF8: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Plaintext) != "clipboard secret" {
		t.Fatalf("decrypted clipboard = %q", result.Plaintext)
	}
}

func TestClipboardTextDecryptionUsesPassphrases(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := service.Encrypt(model.EncryptRequest{
		Plaintext:             []byte("clipboard plaintext"),
		RecipientFingerprints: []string{alice.Fingerprint},
		Armor:                 true,
		Compress:              true,
		UTF8:                  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	service.LockNow()
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	plaintext, err := desktop.decryptClipboardText(string(ciphertext), map[string][]byte{
		alice.Fingerprint: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "clipboard plaintext" {
		t.Fatalf("decrypted clipboard = %q", plaintext)
	}
	if desktop.workflow.Decrypt.TextInput != string(ciphertext) || desktop.workflow.Decrypt.TextOutput != plaintext {
		t.Fatalf("decrypt workflow state = input %q output %q", desktop.workflow.Decrypt.TextInput, desktop.workflow.Decrypt.TextOutput)
	}
}

func TestTextServicesUseWorkflowConfiguration(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.workflow.Encrypt.TextRecipientKeys = []string{alice.Fingerprint}
	desktop.workflow.Encrypt.TextCompress = true
	encrypted, err := desktop.performTextService(textServiceEncrypt, "service secret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(encrypted, "BEGIN PGP MESSAGE") {
		t.Fatalf("encrypted service text missing armor: %q", encrypted)
	}

	decrypted, err := desktop.performTextService(textServiceDecrypt, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "service secret" {
		t.Fatalf("decrypted service text = %q", decrypted)
	}

	desktop.workflow.Sign.TextSignerKey = alice.Fingerprint
	signed, err := desktop.performTextService(textServiceSign, "service signature")
	if err != nil {
		t.Fatal(err)
	}
	verified, err := service.Verify(model.VerifyRequest{
		Signature: []byte(signed),
		Mode:      model.SignatureCleartext,
		UTF8:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !verified.Valid || string(verified.Data) != "service signature" {
		t.Fatalf("service signature verification = %+v", verified)
	}
}

func TestTextServicesCanUseExplicitRecipientSelection(t *testing.T) {
	aliceStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	aliceService, err := pgpcore.NewService(aliceStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := aliceService.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	alicePublic, err := aliceService.ExportPublic(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	bobStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bobService, err := pgpcore.NewService(bobStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	bob, err := bobService.GenerateKey(model.KeyGenerationRequest{
		Name:       "Bob",
		Email:      "bob@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("bob-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	bobPublic, err := bobService.ExportPublic(bob.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	encryptStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	encryptService, err := pgpcore.NewService(encryptStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encryptService.Import(alicePublic); err != nil {
		t.Fatal(err)
	}
	if _, err := encryptService.Import(bobPublic); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(encryptService)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.workflow.Encrypt.TextRecipientKeys = []string{alice.Fingerprint}
	encrypted, err := desktop.performTextServiceWithSelection(textServiceEncrypt, "service secret", textServiceSelection{
		RecipientFingerprints: []string{bob.Fingerprint},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := aliceService.Decrypt(model.DecryptRequest{
		Ciphertext: []byte(encrypted),
		UTF8:       true,
	}); err == nil {
		t.Fatal("Alice decrypted Services text, expected explicit Bob recipient selection")
	}
	decrypted, err := bobService.Decrypt(model.DecryptRequest{
		Ciphertext: []byte(encrypted),
		UTF8:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted.Plaintext) != "service secret" {
		t.Fatalf("decrypted explicit-recipient service text = %q", decrypted.Plaintext)
	}
}

func TestNativeTextServicesUsePickerRecipientSelection(t *testing.T) {
	aliceStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	aliceService, err := pgpcore.NewService(aliceStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := aliceService.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	alicePublic, err := aliceService.ExportPublic(alice.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	bobStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bobService, err := pgpcore.NewService(bobStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	bob, err := bobService.GenerateKey(model.KeyGenerationRequest{
		Name:       "Bob",
		Email:      "bob@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("bob-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	bobPublic, err := bobService.ExportPublic(bob.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}

	encryptStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	encryptService, err := pgpcore.NewService(encryptStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encryptService.Import(alicePublic); err != nil {
		t.Fatal(err)
	}
	if _, err := encryptService.Import(bobPublic); err != nil {
		t.Fatal(err)
	}
	picker := &stubTextServiceSelectionProvider{
		selection: textServiceSelection{RecipientFingerprints: []string{bob.Fingerprint}},
		ok:        true,
	}
	desktop, err := newDesktopWithOptions(encryptService, desktopOptions{textServices: picker})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.workflow.Encrypt.TextRecipientKeys = []string{alice.Fingerprint}
	encrypted, ok, err := desktop.performNativeTextService(textServiceEncrypt, "native service secret")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("native Services operation was cancelled")
	}
	if picker.operation != textServiceEncrypt || picker.input != "native service secret" {
		t.Fatalf("picker saw operation %q input %q", picker.operation, picker.input)
	}
	if _, err := aliceService.Decrypt(model.DecryptRequest{
		Ciphertext: []byte(encrypted),
		UTF8:       true,
	}); err == nil {
		t.Fatal("Alice decrypted native Services text, expected picker-selected Bob recipient")
	}
	decrypted, err := bobService.Decrypt(model.DecryptRequest{
		Ciphertext: []byte(encrypted),
		UTF8:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(decrypted.Plaintext) != "native service secret" {
		t.Fatalf("native Services plaintext = %q", decrypted.Plaintext)
	}
}

func TestNativeTextServicesUsePickerSignerAndPassphrase(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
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
	service.LockNow()
	picker := &stubTextServiceSelectionProvider{
		selection: textServiceSelection{
			SignerFingerprint: bob.Fingerprint,
			HasSigner:         true,
			Passphrases: map[string][]byte{
				bob.Fingerprint: []byte("bob-long-passphrase"),
			},
		},
		ok: true,
	}
	desktop, err := newDesktopWithOptions(service, desktopOptions{textServices: picker})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.workflow.Sign.TextSignerKey = alice.Fingerprint
	signed, ok, err := desktop.performNativeTextService(textServiceSign, "native signature")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("native Services signing was cancelled")
	}
	verified, err := service.Verify(model.VerifyRequest{
		Signature: []byte(signed),
		Mode:      model.SignatureCleartext,
		UTF8:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !verified.Valid || string(verified.Data) != "native signature" {
		t.Fatalf("native Services signature verification = %+v", verified)
	}
	if verified.SignerKeyID != bob.KeyID {
		t.Fatalf("native Services signer = %s, want %s", verified.SignerKeyID, bob.KeyID)
	}
}

func TestNativeTextServicesUsePickerDecryptionPassphrase(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := service.Encrypt(model.EncryptRequest{
		Plaintext:             []byte("native decrypted secret"),
		RecipientFingerprints: []string{alice.Fingerprint},
		Armor:                 true,
		Compress:              true,
		UTF8:                  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	service.LockNow()
	picker := &stubTextServiceSelectionProvider{
		selection: textServiceSelection{
			Passphrases: map[string][]byte{
				alice.Fingerprint: []byte("alice-long-passphrase"),
			},
		},
		ok: true,
	}
	desktop, err := newDesktopWithOptions(service, desktopOptions{textServices: picker})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	plaintext, ok, err := desktop.performNativeTextService(textServiceDecrypt, string(ciphertext))
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("native Services decryption was cancelled")
	}
	if plaintext != "native decrypted secret" {
		t.Fatalf("native Services decrypted text = %q", plaintext)
	}
}

type stubTextServiceSelectionProvider struct {
	selection textServiceSelection
	ok        bool
	err       error
	operation textServiceOperation
	input     string
}

func (p *stubTextServiceSelectionProvider) SelectTextService(operation textServiceOperation, input string) (textServiceSelection, bool, error) {
	p.operation = operation
	p.input = input
	return p.selection, p.ok, p.err
}

func TestKeyringPageUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageKeyring)

	labels := buttonLabels(desktop.content)
	for _, want := range []string{"Nova", "Importar", "Servidor", "Atualizar", "Gerar chave"} {
		if !labels[want] {
			t.Fatalf("localized keyring button %q not found in %v", want, labels)
		}
	}
	texts := textLabels(desktop.content)
	for _, want := range []string{"Chaves", "Nenhuma chave", "Gere uma chave RSA ou importe um certificado OpenPGP."} {
		if !texts[want] {
			t.Fatalf("localized keyring text %q not found in %v", want, texts)
		}
	}
}

func TestOperationPagesUseConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	for _, tt := range []struct {
		page  pageID
		title string
	}{
		{page: pageEncrypt, title: "Criptografar"},
		{page: pageDecrypt, title: "Descriptografar"},
		{page: pageSign, title: "Assinar"},
		{page: pageVerify, title: "Verificar"},
	} {
		t.Run(string(tt.page), func(t *testing.T) {
			desktop.showPage(tt.page)
			texts := textLabels(desktop.content)
			if !texts[tt.title] {
				t.Fatalf("localized page title %q not found in %v", tt.title, texts)
			}
			tabs := findAppTabs(desktop.content)
			if tabs == nil {
				t.Fatal("operation tabs not found")
			}
			labels := tabLabels(tabs)
			for _, want := range []string{"Mensagem", "Arquivo"} {
				if !labels[want] {
					t.Fatalf("localized tab %q not found in %v", want, labels)
				}
			}
		})
	}
}

func TestEncryptTextViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageEncrypt)

	texts := textLabels(desktop.content)
	for _, want := range []string{"Destinatários", "Assinar com", "ENTRADA", "SAÍDA"} {
		if !texts[want] {
			t.Fatalf("localized encrypt text label %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(desktop.content)
	for _, want := range []string{
		"Criptografar com senha em vez de chaves",
		"ASCII armor (obrigatório para texto)",
		"Comprimir antes de criptografar",
	} {
		if !checks[want] {
			t.Fatalf("localized encrypt text check %q not found in %v", want, checks)
		}
	}

	buttons := buttonLabels(desktop.content)
	for _, want := range []string{"Criptografar", "Copiar", "Salvar..."} {
		if !buttons[want] {
			t.Fatalf("localized encrypt text button %q not found in %v", want, buttons)
		}
	}

	options := selectOptions(desktop.content)
	if !options["Não assinar"] {
		t.Fatalf("localized signer option not found in %v", options)
	}

	for _, want := range []string{
		"Senha da mensagem",
		"Mensagem em texto claro",
		"A mensagem criptografada aparecerá aqui",
	} {
		if findEntryByPlaceholder(desktop.content, want) == nil {
			t.Fatalf("localized encrypt text placeholder %q not found", want)
		}
	}
}

func TestEncryptFileViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageEncrypt)

	texts := textLabels(desktop.content)
	for _, want := range []string{"Arquivo", "Destino", "Assinar com"} {
		if !texts[want] {
			t.Fatalf("localized encrypt file label %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(desktop.content)
	for _, want := range []string{
		"ASCII armor",
		"Comprimir",
		"Usar senha em vez de destinatários",
	} {
		if !checks[want] {
			t.Fatalf("localized encrypt file check %q not found in %v", want, checks)
		}
	}

	buttons := buttonLabels(desktop.content)
	for _, want := range []string{"Criptografar arquivo", "Escolher..."} {
		if !buttons[want] {
			t.Fatalf("localized encrypt file button %q not found in %v", want, buttons)
		}
	}
}

func TestDecryptTextViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageDecrypt)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"MENSAGEM CRIPTOGRAFADA",
		"Senha simétrica (opcional)",
		"Nenhuma verificação realizada",
		"RESULTADO",
	} {
		if !texts[want] {
			t.Fatalf("localized decrypt text label %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(desktop.content)
	for _, want := range []string{"Descriptografar", "Copiar", "Salvar..."} {
		if !buttons[want] {
			t.Fatalf("localized decrypt text button %q not found in %v", want, buttons)
		}
	}

	for _, want := range []string{
		"Cole uma mensagem PGP com ASCII armor",
		"Senha simétrica, se aplicável",
		"O texto descriptografado aparecerá aqui",
	} {
		if findEntryByPlaceholder(desktop.content, want) == nil {
			t.Fatalf("localized decrypt text placeholder %q not found", want)
		}
	}
}

func TestDecryptFileViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageDecrypt)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"Arquivo PGP",
		"Destino",
		"Senha simétrica",
		"A assinatura será verificada quando presente.",
	} {
		if !texts[want] {
			t.Fatalf("localized decrypt file label %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(desktop.content)
	if !buttons["Descriptografar arquivo"] {
		t.Fatalf("localized decrypt file button not found in %v", buttons)
	}

	if findEntryByPlaceholder(desktop.content, "Somente para mensagens criptografadas por senha") == nil {
		t.Fatal("localized decrypt file password placeholder not found")
	}
}

func TestSignTextViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageSign)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"Chave de assinatura",
		"Formato",
		"CONTEÚDO",
		"ASSINATURA",
	} {
		if !texts[want] {
			t.Fatalf("localized sign text label %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(desktop.content)
	if !checks["ASCII armor (obrigatório para texto)"] {
		t.Fatalf("localized sign text armor check not found in %v", checks)
	}

	buttons := buttonLabels(desktop.content)
	for _, want := range []string{"Assinar", "Copiar", "Salvar..."} {
		if !buttons[want] {
			t.Fatalf("localized sign text button %q not found in %v", want, buttons)
		}
	}

	options := selectOptions(desktop.content)
	for _, want := range []string{"Assinatura destacada", "Mensagem assinada", "Texto claro assinado"} {
		if !options[want] {
			t.Fatalf("localized signature mode option %q not found in %v", want, options)
		}
	}

	for _, want := range []string{
		"Texto ou mensagem para assinar",
		"A assinatura aparecerá aqui",
	} {
		if findEntryByPlaceholder(desktop.content, want) == nil {
			t.Fatalf("localized sign text placeholder %q not found", want)
		}
	}
}

func TestSignFileViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageSign)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"Arquivo",
		"Destino",
		"Chave de assinatura",
		"Formato",
	} {
		if !texts[want] {
			t.Fatalf("localized sign file label %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(desktop.content)
	if !checks["ASCII armor"] {
		t.Fatalf("localized sign file armor check not found in %v", checks)
	}

	buttons := buttonLabels(desktop.content)
	if !buttons["Assinar arquivo"] {
		t.Fatalf("localized sign file button not found in %v", buttons)
	}

	options := selectOptions(desktop.content)
	for _, want := range []string{"Assinatura destacada", "Mensagem assinada", "Texto claro assinado"} {
		if !options[want] {
			t.Fatalf("localized signature mode option %q not found in %v", want, options)
		}
	}
}

func TestVerifyTextViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageVerify)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"Formato",
		"MENSAGEM ORIGINAL",
		"ASSINATURA OU MENSAGEM ASSINADA",
		"Nenhuma verificação realizada",
		"RESULTADO",
	} {
		if !texts[want] {
			t.Fatalf("localized verify text label %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(desktop.content)
	for _, want := range []string{"Verificar", "Copiar", "Salvar..."} {
		if !buttons[want] {
			t.Fatalf("localized verify text button %q not found in %v", want, buttons)
		}
	}

	options := selectOptions(desktop.content)
	for _, want := range []string{"Assinatura destacada", "Mensagem assinada", "Texto claro assinado"} {
		if !options[want] {
			t.Fatalf("localized signature mode option %q not found in %v", want, options)
		}
	}

	for _, want := range []string{
		"Dados originais (obrigatórios para assinaturas destacadas)",
		"Cole a assinatura destacada ou a mensagem assinada",
		"Conteúdo recuperado de uma assinatura inline/texto claro",
	} {
		if findEntryByPlaceholder(desktop.content, want) == nil {
			t.Fatalf("localized verify text placeholder %q not found", want)
		}
	}
}

func TestVerifyFileViewUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageVerify)

	texts := textLabels(desktop.content)
	for _, want := range []string{
		"Formato",
		"Dados originais",
		"Assinatura/mensagem",
		"Saída verificada (inline)",
		"Nenhuma verificação realizada",
	} {
		if !texts[want] {
			t.Fatalf("localized verify file label %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(desktop.content)
	if !buttons["Verificar arquivo"] {
		t.Fatalf("localized verify file button not found in %v", buttons)
	}

	options := selectOptions(desktop.content)
	for _, want := range []string{"Assinatura destacada", "Mensagem assinada", "Texto claro assinado"} {
		if !options[want] {
			t.Fatalf("localized signature mode option %q not found in %v", want, options)
		}
	}
}

func TestSettingsDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showSettings()
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("settings dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	tabs := findAppTabs(popup.Content)
	if tabs == nil {
		t.Fatal("settings tabs not found")
	}
	for _, want := range []string{"Geral", "Rede e backup"} {
		if !tabLabels(tabs)[want] {
			t.Fatalf("localized settings tab %q not found in %v", want, tabLabels(tabs))
		}
	}

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"CRIPTOGRAFIA",
		"Algoritmo padrão",
		"Tamanho padrão da chave",
		"Expiração padrão (dias)",
		"SEGURANÇA",
		"Cache de senha (min)",
		"COFRE DE SENHAS",
		"Limpar todas as senhas armazenadas do cofre do sistema",
		"INTERFACE",
		"SERVIDOR DE CHAVES",
		"Servidores ativos",
		"Servidor padrão",
		"Tempo limite (s)",
		"BACKUP",
		"O PGP Client solicita permissão de notificação somente quando os lembretes de backup são ativados.",
		"Lembrete (dias)",
	} {
		if !texts[want] {
			t.Fatalf("localized settings text %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(popup.Content)
	for _, want := range []string{
		"Usar ASCII armor por padrão",
		"Sugerir armazenamento de senhas no cofre do sistema",
		"Confirmar antes de excluir chaves",
		"Mostrar ID completo da chave",
		"Avisar sobre destinatários sem confiança local",
		"keys.openpgp.org",
		"Ubuntu Keyserver",
		"MIT PGP Keyserver",
		"Permitir HKP/HTTP para MIT PGP Keyserver",
		"Ativar lembretes de backup",
	} {
		if !checks[want] {
			t.Fatalf("localized settings check %q not found in %v", want, checks)
		}
	}

	options := selectOptions(popup.Content)
	for _, want := range []string{"15", "30", "60", "90"} {
		if !options[want] {
			t.Fatalf("settings timeout option %q not found in %v", want, options)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Salvar", "Cancelar", "Limpar cofre"} {
		if !buttons[want] {
			t.Fatalf("localized settings button %q not found in %v", want, buttons)
		}
	}
}

func TestGenerateKeyDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showGenerateKey()
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("generate key dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Gerar nova chave",
		"Nome",
		"E-mail",
		"Comentário",
		"Algoritmo",
		"Tamanho da chave",
		"Expiração (dias, 0 = nunca)",
		"Senha",
		"Confirmar",
		"Use uma senha longa e única.",
	} {
		if !texts[want] {
			t.Fatalf("localized generate-key text %q not found in %v", want, texts)
		}
	}

	for _, want := range []string{"Nome completo", "Opcional", "Recomendada", "Repita a senha"} {
		if findEntryByPlaceholder(popup.Content, want) == nil {
			t.Fatalf("localized generate-key placeholder %q not found", want)
		}
	}

	checks := checkLabels(popup.Content)
	if !checks["Armazenar no cofre do sistema"] {
		t.Fatalf("localized store-passphrase check not found in %v", checks)
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Gerar", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized generate-key button %q not found in %v", want, buttons)
		}
	}
}

func TestKeyDetailsUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	details := desktop.buildKeyDetails(key)
	texts := textLabels(details)
	for _, want := range []string{
		"Chave secreta protegida",
		"ID da chave",
		"Criada",
		"Algoritmo",
		"Expira",
		"Nunca",
		"IMPRESSÃO DIGITAL",
		"IDENTIDADES",
		"CONFIANÇA LOCAL",
		"STATUS",
		"Certificado utilizável",
		"Criptografia",
		"Verificação",
		"Disponível",
		"AÇÕES AVANÇADAS",
	} {
		if !texts[want] {
			t.Fatalf("localized key detail text %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(details)
	for _, want := range []string{
		"Pública",
		"Privada",
		"Excluir",
		"Copiar",
		"Comparar",
		"Mostrar QR",
		"Ler em voz alta",
		"Backup em papel...",
		"Publicar no servidor",
		"Atualizar do servidor",
		"Editar expiração...",
		"Gerenciar revogação...",
		"Revogar chave...",
	} {
		if !buttons[want] {
			t.Fatalf("localized key detail button %q not found in %v", want, buttons)
		}
	}

	checks := checkLabels(details)
	if !checks["Impressão digital verificada fora do aplicativo"] {
		t.Fatalf("localized fingerprint verification check not found in %v", checks)
	}
}

func TestPaperBackupDataIncludesPrivateKeyAndSmallKeyQR(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Algorithm:  "EdDSA",
		Bits:       256,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	bundle, err := desktop.paperBackupData(key)
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Info.Fingerprint != key.Fingerprint {
		t.Fatalf("paper backup fingerprint = %s, want %s", bundle.Info.Fingerprint, key.Fingerprint)
	}
	if !strings.Contains(bundle.ArmoredKey, "BEGIN PGP PRIVATE KEY BLOCK") {
		t.Fatalf("paper backup missing secret key armor: %q", bundle.ArmoredKey[:min(40, len(bundle.ArmoredKey))])
	}
	if bundle.QRImage == nil {
		t.Fatal("small paper backup did not include QR image")
	}
	targetStore, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target, err := pgpcore.NewService(targetStore, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	infos, err := target.Import([]byte(bundle.ArmoredKey))
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 || infos[0].Fingerprint != key.Fingerprint || !infos[0].IsPrivate {
		t.Fatalf("paper backup import mismatch: %+v", infos)
	}
}

func TestFingerprintPhoneticTextUsesNATOAlphabet(t *testing.T) {
	got := fingerprintPhoneticText("A1 b2-c3")
	want := "Alpha One Bravo Two Charlie Three"
	if got != want {
		t.Fatalf("phonetic text = %q, want %q", got, want)
	}
}

func TestFingerprintQRCodeImageEncodesFingerprint(t *testing.T) {
	img, err := fingerprintQRCodeImage("A1B2C3D4E5F6789012345678901234567890ABCD", 200)
	if err != nil {
		t.Fatal(err)
	}
	if img == nil {
		t.Fatal("QR image is nil")
	}
	bounds := img.Bounds()
	if bounds.Dx() != 200 || bounds.Dy() != 200 {
		t.Fatalf("QR image bounds = %v, want 200x200", bounds)
	}
	darkPixels := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a > 0 && r+g+b < 3*0x8000 {
				darkPixels++
			}
		}
	}
	if darkPixels == 0 {
		t.Fatal("QR image has no dark pixels")
	}
}

func TestExportKeyDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showExportOptions(key, true)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("export dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Exportar chave secreta",
		"O arquivo conterá material criptográfico privado. Armazene-o em um local seguro.",
	} {
		if !texts[want] {
			t.Fatalf("localized export dialog text %q not found in %v", want, texts)
		}
	}

	options := radioOptions(popup.Content)
	for _, want := range []string{"ASCII armor (.asc)", "OpenPGP binário (.gpg)"} {
		if !options[want] {
			t.Fatalf("localized export format option %q not found in %v", want, options)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Exportar", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized export button %q not found in %v", want, buttons)
		}
	}
}

func TestEditExpirationDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showEditExpiration(key)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("edit-expiration dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{"Editar expiração", "Data de expiração"} {
		if !texts[want] {
			t.Fatalf("localized edit-expiration text %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(popup.Content)
	if !checks["Nunca expirar"] {
		t.Fatalf("localized never-expire check not found in %v", checks)
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Salvar", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized edit-expiration button %q not found in %v", want, buttons)
		}
	}
}

func TestDeleteKeyDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	settings.ConfirmBeforeDelete = true
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.deleteKeyDialog(key)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("delete dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Excluir chave",
		"Excluir Alice <alice@example.test> do chaveiro local? Esta ação não pode ser desfeita.",
	} {
		if !texts[want] {
			t.Fatalf("localized delete dialog text %q not found in %v", want, texts)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Excluir", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized delete dialog button %q not found in %v", want, buttons)
		}
	}

	deleteButton := findButtonByLabel(popup.Content, "Excluir")
	if deleteButton == nil {
		t.Fatal("localized delete button not found")
	}
	deleteButton.OnTapped()

	if desktop.status.Text != "Chave excluída" {
		t.Fatalf("delete status = %q", desktop.status.Text)
	}
	keys, err := service.ListKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Fatalf("keys after delete = %d, want 0", len(keys))
	}
}

func TestRevokeKeyDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showRevokeKey(key)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("revoke dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Revogar chave",
		"A revogação será embutida na chave local e exportada com o certificado.",
		"Motivo",
		"Descrição",
		"Senha",
	} {
		if !texts[want] {
			t.Fatalf("localized revoke dialog text %q not found in %v", want, texts)
		}
	}

	if findEntryByPlaceholder(popup.Content, "Motivo opcional") == nil {
		t.Fatal("localized optional reason placeholder not found")
	}

	options := selectOptions(popup.Content)
	for _, want := range []string{"Sem motivo", "Substituída", "Comprometida", "Aposentada"} {
		if !options[want] {
			t.Fatalf("localized revoke reason option %q not found in %v", want, options)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Revogar", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized revoke button %q not found in %v", want, buttons)
		}
	}
}

func TestLocalizedRevocationReasonFromLabel(t *testing.T) {
	tests := []struct {
		label string
		want  packet.ReasonForRevocation
	}{
		{label: "Sem motivo", want: packet.NoReason},
		{label: "Substituída", want: packet.KeySuperseded},
		{label: "Comprometida", want: packet.KeyCompromised},
		{label: "Aposentada", want: packet.KeyRetired},
	}
	for _, tt := range tests {
		if got := revocationReasonFromLabel(tt.label); got != tt.want {
			t.Fatalf("revocationReasonFromLabel(%q) = %v, want %v", tt.label, got, tt.want)
		}
	}
}

func TestManageRevocationDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showManageRevocation(key)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("manage-revocation dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Gerenciar revogação",
		"Motivo",
		"Descrição",
		"Senha",
	} {
		if !texts[want] {
			t.Fatalf("localized manage-revocation text %q not found in %v", want, texts)
		}
	}

	for _, want := range []string{"Motivo opcional", "Senha"} {
		if findEntryByPlaceholder(popup.Content, want) == nil {
			t.Fatalf("localized manage-revocation placeholder %q not found", want)
		}
	}

	options := selectOptions(popup.Content)
	for _, want := range []string{"Sem motivo", "Substituída", "Comprometida", "Aposentada"} {
		if !options[want] {
			t.Fatalf("localized manage-revocation reason option %q not found in %v", want, options)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Gerar certificado", "Aplicar certificado", "Fechar"} {
		if !buttons[want] {
			t.Fatalf("localized manage-revocation button %q not found in %v", want, buttons)
		}
	}
}

func TestBackupDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showBackup()
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("backup dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{"Backup", "Senha do backup", "Confirmar"} {
		if !texts[want] {
			t.Fatalf("localized backup dialog text %q not found in %v", want, texts)
		}
	}

	checks := checkLabels(popup.Content)
	if !checks["Criptografar backup com senha"] {
		t.Fatalf("localized backup encryption toggle not found in %v", checks)
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Continuar", "Cancelar"} {
		if !buttons[want] {
			t.Fatalf("localized backup button %q not found in %v", want, buttons)
		}
	}
}

func TestKeyserverDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showKeyserverSearch()
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("keyserver dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	if !texts["Servidor de chaves"] {
		t.Fatalf("localized keyserver title not found in %v", texts)
	}

	if findEntryByPlaceholder(popup.Content, "E-mail, impressão digital ou ID da chave") == nil {
		t.Fatal("localized keyserver query placeholder not found")
	}

	options := selectOptions(popup.Content)
	for _, want := range []string{"https://keys.openpgp.org", "https://keyserver.ubuntu.com"} {
		if !options[want] {
			t.Fatalf("keyserver dialog option %q not found in %v", want, options)
		}
	}

	buttons := buttonLabels(popup.Content)
	for _, want := range []string{"Buscar", "Importar selecionada", "Fechar"} {
		if !buttons[want] {
			t.Fatalf("localized keyserver button %q not found in %v", want, buttons)
		}
	}
}

func TestFingerprintComparisonDialogUsesConfiguredLanguage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.Language = "pt-BR"
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	key, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 0,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showFingerprintComparison(key)
	popup, ok := desktop.window.Canvas().Overlays().Top().(*widget.PopUp)
	if !ok || popup == nil {
		t.Fatalf("fingerprint dialog popup not found: %T", desktop.window.Canvas().Overlays().Top())
	}
	defer desktop.window.Canvas().Overlays().Remove(popup)

	texts := textLabels(popup.Content)
	for _, want := range []string{
		"Impressão digital local:",
		"Impressão digital externa:",
		"A comparação ignora espaços e maiúsculas/minúsculas.",
	} {
		if !texts[want] {
			t.Fatalf("localized fingerprint comparison text %q not found in %v", want, texts)
		}
	}

	entry := findEntryByPlaceholder(popup.Content, "Cole a impressão digital recebida por um canal confiável")
	if entry == nil {
		t.Fatal("localized fingerprint placeholder not found")
	}
	entry.SetText(key.Fingerprint)
	texts = textLabels(popup.Content)
	if !texts["Correspondência exata."] {
		t.Fatalf("localized exact-match result not found in %v", texts)
	}

	buttons := buttonLabels(popup.Content)
	if !buttons["Fechar"] {
		t.Fatalf("localized close button not found in %v", buttons)
	}
}

func TestBackupReminderDecisionCreatesNotificationWhenBackupIsMissing(t *testing.T) {
	decision := backupReminderDecisionFor(model.Settings{
		BackupReminderEnabled: true,
		BackupReminderDays:    30,
	}, time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC))
	if decision.Status != "Backup recommended: no backup recorded" {
		t.Fatalf("status = %q", decision.Status)
	}
	if decision.Notification == nil {
		t.Fatal("missing backup did not create a notification")
	}
	if decision.Notification.Title != "Backup recommended" || !strings.Contains(decision.Notification.Content, "No backup has been recorded") {
		t.Fatalf("unexpected notification: %+v", decision.Notification)
	}
}

func TestBackupReminderDecisionCreatesNotificationWhenBackupIsOverdue(t *testing.T) {
	lastBackup := time.Date(2026, 5, 1, 9, 30, 0, 0, time.Local)
	decision := backupReminderDecisionFor(model.Settings{
		BackupReminderEnabled: true,
		BackupReminderDays:    30,
		LastBackupAt:          &lastBackup,
	}, lastBackup.Add(31*24*time.Hour))
	if decision.Status != "Backup recommended: last backup on 2026-05-01" {
		t.Fatalf("status = %q", decision.Status)
	}
	if decision.Notification == nil {
		t.Fatal("overdue backup did not create a notification")
	}
	if decision.Notification.Title != "Backup recommended" || !strings.Contains(decision.Notification.Content, "2026-05-01") {
		t.Fatalf("unexpected notification: %+v", decision.Notification)
	}
}

func TestBackupReminderDecisionSkipsNotificationWhenDisabledOrCurrent(t *testing.T) {
	lastBackup := time.Date(2026, 7, 1, 9, 30, 0, 0, time.Local)
	for _, tt := range []struct {
		name     string
		settings model.Settings
	}{
		{name: "disabled", settings: model.Settings{BackupReminderEnabled: false, BackupReminderDays: 30}},
		{name: "zero interval", settings: model.Settings{BackupReminderEnabled: true, BackupReminderDays: 0, LastBackupAt: &lastBackup}},
		{name: "current", settings: model.Settings{BackupReminderEnabled: true, BackupReminderDays: 30, LastBackupAt: &lastBackup}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			decision := backupReminderDecisionFor(tt.settings, lastBackup.Add(24*time.Hour))
			if decision.Status != "" || decision.Notification != nil {
				t.Fatalf("decision = %+v, want no reminder", decision)
			}
		})
	}
}

func TestBackupReminderScheduleDecision(t *testing.T) {
	now := time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC)
	lastBackup := time.Date(2026, 7, 1, 9, 30, 0, 0, time.UTC)
	tests := []struct {
		name     string
		settings model.Settings
		wantDate *time.Time
	}{
		{
			name:     "disabled",
			settings: model.Settings{BackupReminderEnabled: false, BackupReminderDays: 30},
		},
		{
			name:     "no backup",
			settings: model.Settings{BackupReminderEnabled: true, BackupReminderDays: 30},
			wantDate: ptrTime(now.Add(24 * time.Hour)),
		},
		{
			name: "current backup",
			settings: model.Settings{
				BackupReminderEnabled: true,
				BackupReminderDays:    30,
				LastBackupAt:          &lastBackup,
			},
			wantDate: ptrTime(lastBackup.Add(30 * 24 * time.Hour)),
		},
		{
			name: "overdue backup",
			settings: model.Settings{
				BackupReminderEnabled: true,
				BackupReminderDays:    30,
				LastBackupAt:          ptrTime(now.Add(-31 * 24 * time.Hour)),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision := backupReminderScheduleFor(tt.settings, now)
			if tt.wantDate == nil {
				if decision.ScheduleAt != nil {
					t.Fatalf("schedule = %s, want none", decision.ScheduleAt)
				}
				return
			}
			if decision.ScheduleAt == nil || !decision.ScheduleAt.Equal(*tt.wantDate) {
				t.Fatalf("schedule = %v, want %s", decision.ScheduleAt, tt.wantDate)
			}
			if decision.Title == "" || decision.Body == "" {
				t.Fatalf("scheduled reminder missing content: %+v", decision)
			}
		})
	}
}

func TestDesktopSchedulesBackupReminderOnLaunch(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	lastBackup := time.Now().Add(-24 * time.Hour).UTC()
	settings := service.Settings()
	settings.BackupReminderEnabled = true
	settings.BackupReminderDays = 30
	settings.LastBackupAt = &lastBackup
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	scheduler := &recordingBackupReminderScheduler{}
	desktop, err := newDesktopWithOptions(service, desktopOptions{backupReminders: scheduler})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	if len(scheduler.decisions) != 1 {
		t.Fatalf("scheduled decisions = %d, want 1", len(scheduler.decisions))
	}
	want := lastBackup.Add(30 * 24 * time.Hour)
	if scheduler.decisions[0].ScheduleAt == nil || !scheduler.decisions[0].ScheduleAt.Equal(want) {
		t.Fatalf("schedule = %v, want %s", scheduler.decisions[0].ScheduleAt, want)
	}
}

func TestDesktopSaveSettingsUpdatesBackupReminderSchedule(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	scheduler := &recordingBackupReminderScheduler{}
	desktop, err := newDesktopWithOptions(service, desktopOptions{backupReminders: scheduler})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	lastBackup := time.Now().Add(-48 * time.Hour).UTC()
	settings := service.Settings()
	settings.BackupReminderEnabled = true
	settings.BackupReminderDays = 14
	settings.LastBackupAt = &lastBackup
	if err := desktop.saveSettings(settings); err != nil {
		t.Fatal(err)
	}

	if len(scheduler.decisions) != 2 {
		t.Fatalf("scheduled decisions = %d, want launch + save", len(scheduler.decisions))
	}
	want := lastBackup.Add(14 * 24 * time.Hour)
	got := scheduler.decisions[1].ScheduleAt
	if got == nil || !got.Equal(want) {
		t.Fatalf("schedule after settings save = %v, want %s", got, want)
	}
}

func TestDesktopMarkBackupCreatedUpdatesBackupReminderSchedule(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	settings := service.Settings()
	settings.BackupReminderEnabled = true
	settings.BackupReminderDays = 30
	if err := service.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	scheduler := &recordingBackupReminderScheduler{}
	desktop, err := newDesktopWithOptions(service, desktopOptions{backupReminders: scheduler})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	before := time.Now().UTC()
	if err := desktop.markBackupCreated(); err != nil {
		t.Fatal(err)
	}

	if len(scheduler.decisions) != 2 {
		t.Fatalf("scheduled decisions = %d, want launch + backup", len(scheduler.decisions))
	}
	got := scheduler.decisions[1].ScheduleAt
	if got == nil {
		t.Fatal("backup completion did not schedule next reminder")
	}
	if got.Before(before.Add(30*24*time.Hour)) || got.After(time.Now().UTC().Add(30*24*time.Hour+time.Minute)) {
		t.Fatalf("schedule after backup = %s, want about 30 days from now", got)
	}
}

func TestDesktopLifecycleLockClearsCachedPassphrases(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Sign(model.SignRequest{
		Data:              []byte("cached passphrase check"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	}); err != nil {
		t.Fatalf("expected generated key passphrase to be cached: %v", err)
	}

	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.lockSensitiveSession("test lifecycle lock")

	_, err = service.Sign(model.SignRequest{
		Data:              []byte("cached passphrase check"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected passphrase prompt after lifecycle lock, got %v", err)
	}
	if desktop.status.Text != "test lifecycle lock" {
		t.Fatalf("status = %q", desktop.status.Text)
	}
}

func TestLockSensitiveSessionCancelsActiveOperation(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	canceled := false
	desktop.setActiveCancel(func() { canceled = true })
	desktop.lockSensitiveSession("locked during operation")
	if !canceled {
		t.Fatal("lock did not cancel active operation")
	}
}

func TestLockSensitiveSessionClearsVisiblePasswordEntries(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showPage(pageEncrypt)
	password := findEntryByPlaceholder(desktop.content, desktop.tr(textEncryptMessagePassword))
	if password == nil {
		t.Fatal("encrypt message password entry not found")
	}
	password.SetText("visible-session-secret")

	desktop.lockSensitiveSession("locked")

	if password.Text != "" {
		t.Fatalf("visible password entry retained %q after lock", password.Text)
	}
}

func TestSystemLifecycleEventLocksSensitiveSession(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Sign(model.SignRequest{
		Data:              []byte("cached passphrase check"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	}); err != nil {
		t.Fatalf("expected generated key passphrase to be cached: %v", err)
	}

	var systemLock func(systemLifecycleEvent)
	desktop, err := newDesktopWithOptions(service, desktopOptions{
		systemLifecycle: systemLifecycleNotifierFunc(func(lock func(systemLifecycleEvent)) func() {
			systemLock = lock
			return func() {}
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	if systemLock == nil {
		t.Fatal("system lifecycle lock handler was not installed")
	}

	canceled := false
	desktop.setActiveCancel(func() { canceled = true })
	systemLock(systemLifecycleEvent{})

	if !canceled {
		t.Fatal("system lifecycle lock did not cancel active operation")
	}
	if desktop.status.Text != localize(service.Settings().Language, textStatusLockedSystem) {
		t.Fatalf("status = %q", desktop.status.Text)
	}
	_, err = service.Sign(model.SignRequest{
		Data:              []byte("cached passphrase check"),
		SignerFingerprint: alice.Fingerprint,
		Mode:              model.SignatureDetached,
		Armor:             true,
	})
	var required *model.PassphraseRequiredError
	if !errors.As(err, &required) {
		t.Fatalf("expected passphrase prompt after system lifecycle lock, got %v", err)
	}
}

func TestEnteredForegroundRefreshesKeysAndActivePage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageEncrypt)

	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Bob",
		Email:      "bob@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("bob-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}

	lifecycle, ok := desktop.app.Lifecycle().(interface{ OnEnteredForeground() func() })
	if !ok || lifecycle.OnEnteredForeground() == nil {
		t.Fatal("entered-foreground refresh hook is not installed")
	}
	lifecycle.OnEnteredForeground()()

	if len(desktop.keys) != 2 {
		t.Fatalf("desktop keys = %d, want 2 after foreground refresh", len(desktop.keys))
	}
	recipients := findCheckGroup(desktop.content)
	if recipients == nil {
		t.Fatal("encrypt recipients not found")
	}
	if !containsOptionWithPrefix(recipients.Options, "Bob ") {
		t.Fatalf("recipient options = %v, want Bob after foreground refresh", recipients.Options)
	}
}

func TestKeyValidityNotificationRefreshesKeysAndActivePage(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}

	var refresh func()
	desktop, err := newDesktopWithOptions(service, desktopOptions{
		keyValidity: keyValidityNotifierFunc(func(fn func()) func() {
			refresh = fn
			return func() {}
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	desktop.showPage(pageEncrypt)

	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Carol",
		Email:      "carol@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("carol-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	if refresh == nil {
		t.Fatal("key-validity refresh handler was not installed")
	}
	refresh()

	if len(desktop.keys) != 2 {
		t.Fatalf("desktop keys = %d, want 2 after validity refresh", len(desktop.keys))
	}
	recipients := findCheckGroup(desktop.content)
	if recipients == nil {
		t.Fatal("encrypt recipients not found")
	}
	if !containsOptionWithPrefix(recipients.Options, "Carol ") {
		t.Fatalf("recipient options = %v, want Carol after validity refresh", recipients.Options)
	}
}

func TestOpenPathRoutesToFileWorkflow(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	tests := []struct {
		name string
		ext  string
		page pageID
	}{
		{name: "ordinary file", ext: ".txt", page: pageEncrypt},
		{name: "encrypted file", ext: ".gpg", page: pageDecrypt},
		{name: "detached signature", ext: ".sig", page: pageVerify},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sample"+tt.ext)
			if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
				t.Fatal(err)
			}
			desktop.openPath(path)
			if desktop.page != tt.page {
				t.Fatalf("page = %q, want %q", desktop.page, tt.page)
			}
			tabs := findAppTabs(desktop.content)
			if tabs == nil {
				t.Fatal("workflow tabs not found")
			}
			if got := tabs.CurrentTabIndex(); got != 1 {
				t.Fatalf("selected tab = %d, want file tab 1", got)
			}
		})
	}
}

func TestOpenInitialPathsPreservesPlaintextBatch(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	dir := t.TempDir()
	first := filepath.Join(dir, "first.txt")
	second := filepath.Join(dir, "second.md")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("plaintext"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	desktop.openInitialPaths("", first, second)

	if desktop.page != pageEncrypt {
		t.Fatalf("page = %q, want encrypt", desktop.page)
	}
	if desktop.workflow.Encrypt.FileInputPath != first {
		t.Fatalf("file input = %q, want %q", desktop.workflow.Encrypt.FileInputPath, first)
	}
	if got := desktop.workflow.Encrypt.FileInputPaths; len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("file inputs = %v, want [%s %s]", got, first, second)
	}
}

func TestOpenInitialPathsPreservesEncryptedBatch(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	dir := t.TempDir()
	first := filepath.Join(dir, "first.gpg")
	second := filepath.Join(dir, "second.pgp")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte{0x84, 0x01, 0x02}, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	desktop.openInitialPaths("", first, second)

	if desktop.page != pageDecrypt {
		t.Fatalf("page = %q, want decrypt", desktop.page)
	}
	if desktop.workflow.Decrypt.FileInputPath != first {
		t.Fatalf("file input = %q, want %q", desktop.workflow.Decrypt.FileInputPath, first)
	}
	if got := desktop.workflow.Decrypt.FileInputPaths; len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("file inputs = %v, want [%s %s]", got, first, second)
	}
}

func TestNewDesktopDeliversPendingFinderSyncErrors(t *testing.T) {
	originalDrainer := drainPendingFinderSyncErrors
	drained := false
	drainPendingFinderSyncErrors = func() ([]finderSyncErrorEntry, error) {
		drained = true
		return []finderSyncErrorEntry{{
			ID:      "failed-open",
			Title:   "Could not open PGP Client",
			Message: "Open PGP Client, then try the Finder action again.",
		}}, nil
	}
	t.Cleanup(func() {
		drainPendingFinderSyncErrors = originalDrainer
	})

	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}

	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()
	if !drained {
		t.Fatal("pending Finder Sync errors were not drained on startup")
	}
	if desktop.status.Text != "Finder Sync: Could not open PGP Client" {
		t.Fatalf("status = %q", desktop.status.Text)
	}
}

func TestOpenPathAppliesShareExtensionRecipientHandoff(t *testing.T) {
	appGroupDir := filepath.Join(t.TempDir(), "group.com.thalesmms.pgpclientgo.shared")
	t.Setenv("PGP_CLIENT_GO_APP_GROUP_CONTAINER", appGroupDir)
	if err := os.MkdirAll(appGroupDir, 0o700); err != nil {
		t.Fatal(err)
	}

	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	alice, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	})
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
	path := filepath.Join(t.TempDir(), "shared.txt")
	if err := os.WriteFile(path, []byte("shared plaintext"), 0o600); err != nil {
		t.Fatal(err)
	}
	handoff := struct {
		Files      []string `json:"files"`
		Recipients []string `json:"recipients"`
	}{
		Files:      []string{path},
		Recipients: []string{bob.Fingerprint, alice.Fingerprint + "stale"},
	}
	data, err := json.Marshal(handoff)
	if err != nil {
		t.Fatal(err)
	}
	handoffPath := filepath.Join(appGroupDir, "share-handoff.json")
	if err := os.WriteFile(handoffPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.openPath(path)

	if desktop.page != pageEncrypt {
		t.Fatalf("page = %q, want encrypt", desktop.page)
	}
	if desktop.workflow.Encrypt.FileInputPath != path {
		t.Fatalf("file input = %q, want %q", desktop.workflow.Encrypt.FileInputPath, path)
	}
	if got := desktop.workflow.Encrypt.FileRecipientKeys; len(got) != 1 || got[0] != bob.Fingerprint {
		t.Fatalf("file recipients = %v, want Bob %s", got, bob.Fingerprint)
	}
	if _, err := os.Stat(handoffPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("share handoff was not consumed, stat err = %v", err)
	}
}

func TestOpenPathAppliesShareExtensionMultiFileHandoff(t *testing.T) {
	appGroupDir := filepath.Join(t.TempDir(), "group.com.thalesmms.pgpclientgo.shared")
	t.Setenv("PGP_CLIENT_GO_APP_GROUP_CONTAINER", appGroupDir)
	if err := os.MkdirAll(appGroupDir, 0o700); err != nil {
		t.Fatal(err)
	}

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
	sharedDir := t.TempDir()
	first := filepath.Join(sharedDir, "first.txt")
	second := filepath.Join(sharedDir, "second.txt")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("shared plaintext"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	handoff := struct {
		Files      []string `json:"files"`
		Recipients []string `json:"recipients"`
	}{
		Files:      []string{first, second},
		Recipients: []string{bob.Fingerprint},
	}
	data, err := json.Marshal(handoff)
	if err != nil {
		t.Fatal(err)
	}
	handoffPath := filepath.Join(appGroupDir, "share-handoff.json")
	if err := os.WriteFile(handoffPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.openPath(first)

	if desktop.page != pageEncrypt {
		t.Fatalf("page = %q, want encrypt", desktop.page)
	}
	if desktop.workflow.Encrypt.FileInputPath != first {
		t.Fatalf("file input = %q, want %q", desktop.workflow.Encrypt.FileInputPath, first)
	}
	if got := desktop.workflow.Encrypt.FileInputPaths; len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("file inputs = %v, want [%s %s]", got, first, second)
	}
	if got := desktop.workflow.Encrypt.FileRecipientKeys; len(got) != 1 || got[0] != bob.Fingerprint {
		t.Fatalf("file recipients = %v, want Bob %s", got, bob.Fingerprint)
	}
	if _, err := os.Stat(handoffPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("share handoff was not consumed, stat err = %v", err)
	}
}

func TestWorkflowDraftSurvivesPageNavigation(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showPage(pageEncrypt)
	encryptInputPlaceholder := localize(service.Settings().Language, textEncryptPlaintext)
	input := findEntryByPlaceholder(desktop.content, encryptInputPlaceholder)
	if input == nil {
		t.Fatal("encrypt message input not found")
	}
	input.SetText("draft plaintext that should survive navigation")

	desktop.showPage(pageKeyring)
	desktop.showPage(pageEncrypt)

	restored := findEntryByPlaceholder(desktop.content, encryptInputPlaceholder)
	if restored == nil {
		t.Fatal("restored encrypt message input not found")
	}
	if restored.Text != "draft plaintext that should survive navigation" {
		t.Fatalf("restored text = %q", restored.Text)
	}
}

func TestWorkflowSelectionSurvivesPageNavigation(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := pgpcore.NewService(store, storage.NewMemorySecretStore())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GenerateKey(model.KeyGenerationRequest{
		Name:       "Alice",
		Email:      "alice@example.test",
		Bits:       2048,
		ExpiryDays: 30,
		Passphrase: []byte("alice-long-passphrase"),
	}); err != nil {
		t.Fatal(err)
	}
	desktop, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	defer desktop.app.Quit()

	desktop.showPage(pageEncrypt)
	recipients := findCheckGroup(desktop.content)
	if recipients == nil || len(recipients.Options) == 0 {
		t.Fatal("encrypt recipients not found")
	}
	selected := recipients.Options[0]
	recipients.SetSelected([]string{selected})

	desktop.showPage(pageKeyring)
	desktop.showPage(pageEncrypt)

	restored := findCheckGroup(desktop.content)
	if restored == nil {
		t.Fatal("restored encrypt recipients not found")
	}
	if len(restored.Selected) != 1 || restored.Selected[0] != selected {
		t.Fatalf("restored recipients = %v, want %q", restored.Selected, selected)
	}
}

func findAppTabs(object fyne.CanvasObject) *container.AppTabs {
	if tabs, ok := object.(*container.AppTabs); ok {
		return tabs
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			if tabs := findAppTabs(child); tabs != nil {
				return tabs
			}
		}
	}
	return nil
}

func tabLabels(tabs *container.AppTabs) map[string]bool {
	labels := make(map[string]bool, len(tabs.Items))
	for _, item := range tabs.Items {
		labels[item.Text] = true
	}
	return labels
}

func findCheckGroup(object fyne.CanvasObject) *widget.CheckGroup {
	if group, ok := object.(*widget.CheckGroup); ok {
		return group
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			if group := findCheckGroup(item.Content); group != nil {
				return group
			}
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		return findCheckGroup(scroll.Content)
	}
	if split, ok := object.(*container.Split); ok {
		if group := findCheckGroup(split.Leading); group != nil {
			return group
		}
		return findCheckGroup(split.Trailing)
	}
	if container, ok := object.(*fyne.Container); ok {
		for _, child := range container.Objects {
			if group := findCheckGroup(child); group != nil {
				return group
			}
		}
	}
	return nil
}

func containsOptionWithPrefix(options []string, prefix string) bool {
	for _, option := range options {
		if strings.HasPrefix(option, prefix) {
			return true
		}
	}
	return false
}

func ptrTime(value time.Time) *time.Time {
	return &value
}

type recordingBackupReminderScheduler struct {
	decisions []backupReminderSchedule
}

func (s *recordingBackupReminderScheduler) Update(decision backupReminderSchedule) error {
	s.decisions = append(s.decisions, decision)
	return nil
}

func buttonLabels(object fyne.CanvasObject) map[string]bool {
	labels := make(map[string]bool)
	collectButtonLabels(object, labels)
	return labels
}

func textLabels(object fyne.CanvasObject) map[string]bool {
	labels := make(map[string]bool)
	collectTextLabels(object, labels)
	return labels
}

func checkLabels(object fyne.CanvasObject) map[string]bool {
	labels := make(map[string]bool)
	collectCheckLabels(object, labels)
	return labels
}

func selectOptions(object fyne.CanvasObject) map[string]bool {
	options := make(map[string]bool)
	collectSelectOptions(object, options)
	return options
}

func radioOptions(object fyne.CanvasObject) map[string]bool {
	options := make(map[string]bool)
	collectRadioOptions(object, options)
	return options
}

func collectRadioOptions(object fyne.CanvasObject, options map[string]bool) {
	if radio, ok := object.(*widget.RadioGroup); ok {
		for _, option := range radio.Options {
			options[option] = true
		}
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			collectRadioOptions(item.Widget, options)
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			collectRadioOptions(item.Content, options)
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		collectRadioOptions(scroll.Content, options)
	}
	if split, ok := object.(*container.Split); ok {
		collectRadioOptions(split.Leading, options)
		collectRadioOptions(split.Trailing, options)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			collectRadioOptions(child, options)
		}
	}
}

func collectSelectOptions(object fyne.CanvasObject, options map[string]bool) {
	if selectWidget, ok := object.(*widget.Select); ok {
		for _, option := range selectWidget.Options {
			options[option] = true
		}
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			collectSelectOptions(item.Widget, options)
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			collectSelectOptions(item.Content, options)
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		collectSelectOptions(scroll.Content, options)
	}
	if split, ok := object.(*container.Split); ok {
		collectSelectOptions(split.Leading, options)
		collectSelectOptions(split.Trailing, options)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			collectSelectOptions(child, options)
		}
	}
}

func collectCheckLabels(object fyne.CanvasObject, labels map[string]bool) {
	if check, ok := object.(*widget.Check); ok {
		labels[check.Text] = true
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			collectCheckLabels(item.Widget, labels)
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			collectCheckLabels(item.Content, labels)
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		collectCheckLabels(scroll.Content, labels)
	}
	if split, ok := object.(*container.Split); ok {
		collectCheckLabels(split.Leading, labels)
		collectCheckLabels(split.Trailing, labels)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			collectCheckLabels(child, labels)
		}
	}
}

func collectTextLabels(object fyne.CanvasObject, labels map[string]bool) {
	if label, ok := object.(*widget.Label); ok {
		labels[label.Text] = true
	}
	if text, ok := object.(*canvas.Text); ok {
		labels[text.Text] = true
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			labels[item.Text] = true
			collectTextLabels(item.Widget, labels)
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			collectTextLabels(item.Content, labels)
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		collectTextLabels(scroll.Content, labels)
	}
	if split, ok := object.(*container.Split); ok {
		collectTextLabels(split.Leading, labels)
		collectTextLabels(split.Trailing, labels)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			collectTextLabels(child, labels)
		}
	}
}

func collectButtonLabels(object fyne.CanvasObject, labels map[string]bool) {
	if button, ok := object.(*widget.Button); ok {
		labels[button.Text] = true
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			collectButtonLabels(item.Widget, labels)
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			collectButtonLabels(item.Content, labels)
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		collectButtonLabels(scroll.Content, labels)
	}
	if split, ok := object.(*container.Split); ok {
		collectButtonLabels(split.Leading, labels)
		collectButtonLabels(split.Trailing, labels)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			collectButtonLabels(child, labels)
		}
	}
}

func findButtonByLabel(object fyne.CanvasObject, label string) *widget.Button {
	if button, ok := object.(*widget.Button); ok && button.Text == label {
		return button
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			if button := findButtonByLabel(item.Widget, label); button != nil {
				return button
			}
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			if button := findButtonByLabel(item.Content, label); button != nil {
				return button
			}
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		return findButtonByLabel(scroll.Content, label)
	}
	if split, ok := object.(*container.Split); ok {
		if button := findButtonByLabel(split.Leading, label); button != nil {
			return button
		}
		return findButtonByLabel(split.Trailing, label)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			if button := findButtonByLabel(child, label); button != nil {
				return button
			}
		}
	}
	return nil
}

func findEntryByPlaceholder(object fyne.CanvasObject, placeholder string) *widget.Entry {
	if entry, ok := object.(*widget.Entry); ok && entry.PlaceHolder == placeholder {
		return entry
	}
	if form, ok := object.(*widget.Form); ok {
		for _, item := range form.Items {
			if entry := findEntryByPlaceholder(item.Widget, placeholder); entry != nil {
				return entry
			}
		}
	}
	if tabs, ok := object.(*container.AppTabs); ok {
		for _, item := range tabs.Items {
			if entry := findEntryByPlaceholder(item.Content, placeholder); entry != nil {
				return entry
			}
		}
	}
	if scroll, ok := object.(*container.Scroll); ok {
		return findEntryByPlaceholder(scroll.Content, placeholder)
	}
	if split, ok := object.(*container.Split); ok {
		if entry := findEntryByPlaceholder(split.Leading, placeholder); entry != nil {
			return entry
		}
		return findEntryByPlaceholder(split.Trailing, placeholder)
	}
	if group, ok := object.(*fyne.Container); ok {
		for _, child := range group.Objects {
			if entry := findEntryByPlaceholder(child, placeholder); entry != nil {
				return entry
			}
		}
	}
	return nil
}

func findMenuItem(main *fyne.MainMenu, menuLabel, itemLabel string) *fyne.MenuItem {
	if main == nil {
		return nil
	}
	for _, menu := range main.Items {
		if menu.Label != menuLabel {
			continue
		}
		for _, item := range menu.Items {
			if item.Label == itemLabel {
				return item
			}
		}
	}
	return nil
}
