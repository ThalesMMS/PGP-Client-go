package ui

import (
	"errors"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

func (d *Desktop) encryptClipboard() {
	if d == nil || d.window == nil {
		return
	}
	plaintext := d.window.Clipboard().Content()
	start := func() {
		var encrypted string
		d.runPassphraseAware(d.tr(textEncryptRunning), func(fingerprint string, passphrase []byte) error {
			var err error
			encrypted, err = d.encryptClipboardTextWithPassphrase(plaintext, fingerprint, passphrase)
			return err
		}, func() {
			d.window.Clipboard().SetContent(encrypted)
			d.setStatus(d.tr(textClipboardEncrypted))
		})
	}
	d.confirmRecipientTrust(append([]string(nil), d.workflow.Encrypt.TextRecipientKeys...), start)
}

func (d *Desktop) decryptClipboard() {
	if d == nil || d.window == nil {
		return
	}
	ciphertext := d.window.Clipboard().Content()
	passphrases := make(map[string][]byte)
	var plaintext string
	d.runPassphraseAware(d.tr(textDecryptRunning), func(fingerprint string, passphrase []byte) error {
		if fingerprint != "" {
			passphrases[fingerprint] = passphrase
		}
		var err error
		plaintext, err = d.decryptClipboardText(ciphertext, passphrases)
		return err
	}, func() {
		d.window.Clipboard().SetContent(plaintext)
		d.setStatus(d.tr(textClipboardDecrypted))
	})
}

func (d *Desktop) encryptClipboardText(plaintext string) (string, error) {
	return d.encryptClipboardTextWithPassphrase(plaintext, "", nil)
}

func (d *Desktop) encryptClipboardTextWithPassphrase(plaintext, fingerprint string, passphrase []byte) (string, error) {
	if plaintext == "" {
		return "", errors.New(d.tr(textClipboardEmpty))
	}
	req := model.EncryptRequest{
		Plaintext:             []byte(plaintext),
		RecipientFingerprints: append([]string(nil), d.workflow.Encrypt.TextRecipientKeys...),
		SignerFingerprint:     d.workflow.Encrypt.TextSignerKey,
		Armor:                 true,
		Compress:              d.workflow.Encrypt.TextCompress,
		UTF8:                  true,
	}
	if len(req.RecipientFingerprints) == 0 {
		return "", model.ErrNoRecipients
	}
	if fingerprint == req.SignerFingerprint {
		req.SignerPassphrase = passphrase
	}
	encrypted, err := d.service.Encrypt(req)
	if err != nil {
		return "", err
	}
	output := string(encrypted)
	d.workflow.Encrypt.TextInput = plaintext
	d.workflow.Encrypt.TextOutput = output
	return output, nil
}

func (d *Desktop) decryptClipboardText(ciphertext string, passphrases map[string][]byte) (string, error) {
	if ciphertext == "" {
		return "", errors.New(d.tr(textClipboardEmpty))
	}
	decrypted, err := d.service.Decrypt(model.DecryptRequest{
		Ciphertext:  []byte(ciphertext),
		Passphrases: passphrases,
		UTF8:        true,
	})
	if err != nil {
		return "", err
	}
	output := string(decrypted.Plaintext)
	d.workflow.Decrypt.TextInput = ciphertext
	d.workflow.Decrypt.TextOutput = output
	return output, nil
}
