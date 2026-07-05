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

func (d *Desktop) performTextService(operation textServiceOperation, input string) (string, error) {
	switch operation {
	case textServiceEncrypt:
		return d.encryptClipboardText(input)
	case textServiceDecrypt:
		return d.decryptClipboardText(input, map[string][]byte{})
	case textServiceSign:
		return d.signServiceText(input)
	default:
		return "", errors.New("unsupported text service operation")
	}
}

func (d *Desktop) signServiceText(input string) (string, error) {
	if input == "" {
		return "", errors.New(d.tr(textClipboardEmpty))
	}
	req := model.SignRequest{
		Data:              []byte(input),
		SignerFingerprint: d.workflow.Sign.TextSignerKey,
		Mode:              model.SignatureCleartext,
		Armor:             true,
		UTF8:              true,
	}
	signature, err := d.service.Sign(req)
	if err != nil {
		return "", err
	}
	output := string(signature)
	d.workflow.Sign.TextInput = input
	d.workflow.Sign.TextOutput = output
	d.workflow.Sign.TextMode = model.SignatureCleartext
	return output, nil
}
