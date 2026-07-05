package ui

import (
	"errors"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

type textServiceOperation string

const (
	textServiceEncrypt textServiceOperation = "encrypt"
	textServiceDecrypt textServiceOperation = "decrypt"
	textServiceSign    textServiceOperation = "sign"
)

type textServiceSelection struct {
	RecipientFingerprints []string
	SignerFingerprint     string
	HasSigner             bool
	Passphrases           map[string][]byte
}

type textServiceSelectionProvider interface {
	SelectTextService(operation textServiceOperation, input string) (textServiceSelection, bool, error)
}

func (d *Desktop) performTextService(operation textServiceOperation, input string) (string, error) {
	return d.performTextServiceWithSelection(operation, input, textServiceSelection{})
}

func (d *Desktop) performNativeTextService(operation textServiceOperation, input string) (string, bool, error) {
	selection := textServiceSelection{}
	if d.textServices != nil {
		var ok bool
		var err error
		selection, ok, err = d.textServices.SelectTextService(operation, input)
		if err != nil || !ok {
			return "", ok, err
		}
	}
	output, err := d.performTextServiceWithSelection(operation, input, selection)
	return output, true, err
}

func (d *Desktop) performTextServiceWithSelection(operation textServiceOperation, input string, selection textServiceSelection) (string, error) {
	switch operation {
	case textServiceEncrypt:
		return d.encryptServiceText(input, selection)
	case textServiceDecrypt:
		return d.decryptClipboardText(input, cloneTextServicePassphrases(selection.Passphrases))
	case textServiceSign:
		return d.signServiceTextWithSelection(input, selection)
	default:
		return "", errors.New("unsupported text service operation")
	}
}

func (d *Desktop) signServiceText(input string) (string, error) {
	return d.signServiceTextWithSelection(input, textServiceSelection{})
}

func (d *Desktop) encryptServiceText(input string, selection textServiceSelection) (string, error) {
	if input == "" {
		return "", errors.New(d.tr(textClipboardEmpty))
	}
	recipients := append([]string(nil), d.workflow.Encrypt.TextRecipientKeys...)
	if selection.RecipientFingerprints != nil {
		recipients = append([]string(nil), selection.RecipientFingerprints...)
	}
	signer := d.workflow.Encrypt.TextSignerKey
	if selection.HasSigner {
		signer = selection.SignerFingerprint
	}
	req := model.EncryptRequest{
		Plaintext:             []byte(input),
		RecipientFingerprints: recipients,
		SignerFingerprint:     signer,
		Armor:                 true,
		Compress:              d.workflow.Encrypt.TextCompress,
		UTF8:                  true,
	}
	if len(req.RecipientFingerprints) == 0 {
		return "", model.ErrNoRecipients
	}
	if passphrase := textServicePassphraseFor(selection.Passphrases, signer); len(passphrase) > 0 {
		req.SignerPassphrase = passphrase
	}
	encrypted, err := d.service.Encrypt(req)
	if err != nil {
		return "", err
	}
	output := string(encrypted)
	d.workflow.Encrypt.TextRecipientKeys = append([]string(nil), recipients...)
	d.workflow.Encrypt.TextSignerKey = signer
	d.workflow.Encrypt.TextInput = input
	d.workflow.Encrypt.TextOutput = output
	return output, nil
}

func (d *Desktop) signServiceTextWithSelection(input string, selection textServiceSelection) (string, error) {
	if input == "" {
		return "", errors.New(d.tr(textClipboardEmpty))
	}
	signer := d.workflow.Sign.TextSignerKey
	if selection.HasSigner {
		signer = selection.SignerFingerprint
	}
	req := model.SignRequest{
		Data:              []byte(input),
		SignerFingerprint: signer,
		Mode:              model.SignatureCleartext,
		Armor:             true,
		UTF8:              true,
	}
	if passphrase := textServicePassphraseFor(selection.Passphrases, signer); len(passphrase) > 0 {
		req.Passphrase = passphrase
	}
	signature, err := d.service.Sign(req)
	if err != nil {
		return "", err
	}
	output := string(signature)
	d.workflow.Sign.TextSignerKey = signer
	d.workflow.Sign.TextInput = input
	d.workflow.Sign.TextOutput = output
	d.workflow.Sign.TextMode = model.SignatureCleartext
	return output, nil
}

func cloneTextServicePassphrases(passphrases map[string][]byte) map[string][]byte {
	cloned := make(map[string][]byte, len(passphrases))
	for fingerprint, passphrase := range passphrases {
		cloned[fingerprint] = append([]byte(nil), passphrase...)
	}
	return cloned
}

func textServicePassphraseFor(passphrases map[string][]byte, fingerprint string) []byte {
	if fingerprint == "" || len(passphrases) == 0 {
		return nil
	}
	if passphrase, ok := passphrases[fingerprint]; ok {
		return append([]byte(nil), passphrase...)
	}
	return nil
}
