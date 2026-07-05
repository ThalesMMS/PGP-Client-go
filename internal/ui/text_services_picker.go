package ui

import (
	"errors"
	"fmt"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

type fyneTextServiceSelectionProvider struct {
	desktop *Desktop
}

type textServicePickerResult struct {
	selection textServiceSelection
	ok        bool
	err       error
}

func newTextServiceSelectionProvider(desktop *Desktop) textServiceSelectionProvider {
	return fyneTextServiceSelectionProvider{desktop: desktop}
}

func (p fyneTextServiceSelectionProvider) SelectTextService(operation textServiceOperation, input string) (textServiceSelection, bool, error) {
	if p.desktop == nil || p.desktop.window == nil || p.desktop.service == nil {
		return textServiceSelection{}, false, errors.New("text Services picker is unavailable")
	}
	keys, err := p.desktop.service.ListKeys()
	if err != nil {
		return textServiceSelection{}, false, err
	}
	switch operation {
	case textServiceEncrypt:
		return p.selectRecipients(keys)
	case textServiceDecrypt:
		return p.selectPrivateKeyPassphrase(keys, operation)
	case textServiceSign:
		return p.selectPrivateKeyPassphrase(keys, operation)
	default:
		return textServiceSelection{}, false, errors.New("unsupported text service operation")
	}
}

func (p fyneTextServiceSelectionProvider) selectRecipients(keys []model.KeyInfo) (textServiceSelection, bool, error) {
	keys = usableTextServiceRecipients(keys)
	if len(keys) == 0 {
		return textServiceSelection{}, false, model.ErrNoRecipients
	}
	results := make(chan textServicePickerResult, 1)
	fyne.Do(func() {
		p.desktop.window.Show()
		p.desktop.window.RequestFocus()
		labels, lookup := p.textServiceKeyOptions(keys)
		group := widget.NewCheckGroup(labels, nil)
		group.SetSelected(labelsForFingerprints(labels, lookup, p.desktop.workflow.Encrypt.TextRecipientKeys))

		var picker dialog.Dialog
		var once sync.Once
		send := func(result textServicePickerResult) {
			once.Do(func() {
				results <- result
			})
		}
		encryptButton := widget.NewButton(p.desktop.tr(textEncryptButton), func() {
			selected := fingerprintsForLabels(group.Selected, lookup)
			if len(selected) == 0 {
				send(textServicePickerResult{err: model.ErrNoRecipients})
				picker.Hide()
				return
			}
			send(textServicePickerResult{
				selection: textServiceSelection{RecipientFingerprints: selected},
				ok:        true,
			})
			picker.Hide()
		})
		if len(group.Selected) == 0 {
			encryptButton.Disable()
		}
		group.OnChanged = func(selected []string) {
			if len(selected) == 0 {
				encryptButton.Disable()
			} else {
				encryptButton.Enable()
			}
		}
		cancelButton := widget.NewButton(p.desktop.tr(textActionCancel), func() {
			send(textServicePickerResult{})
			picker.Hide()
		})
		body := container.NewBorder(
			nil,
			container.NewHBox(layout.NewSpacer(), cancelButton, encryptButton),
			nil,
			nil,
			container.NewVScroll(group),
		)
		picker = dialog.NewCustomWithoutButtons(p.desktop.tr(textRecipientsTitle), body, p.desktop.window)
		picker.SetOnClosed(func() {
			send(textServicePickerResult{})
		})
		picker.Resize(fyne.NewSize(520, 420))
		picker.Show()
	})
	result := <-results
	return result.selection, result.ok, result.err
}

func (p fyneTextServiceSelectionProvider) selectPrivateKeyPassphrase(keys []model.KeyInfo, operation textServiceOperation) (textServiceSelection, bool, error) {
	keys = usableTextServicePrivateKeys(keys)
	if len(keys) == 0 {
		return textServiceSelection{}, false, model.ErrNoPrivateKey
	}
	results := make(chan textServicePickerResult, 1)
	fyne.Do(func() {
		p.desktop.window.Show()
		p.desktop.window.RequestFocus()
		labels, lookup := p.textServiceKeyOptions(keys)
		keySelect := widget.NewSelect(labels, nil)
		selected := ""
		if operation == textServiceSign {
			selected = labelForFingerprint(labels, lookup, p.desktop.workflow.Sign.TextSignerKey)
		}
		if selected == "" {
			selected = labels[0]
		}
		keySelect.SetSelected(selected)

		passphrase := p.desktop.newSensitivePasswordEntry()
		passphrase.SetPlaceHolder(p.desktop.tr(textPassphrasePlaceholder))
		var picker dialog.Dialog
		var once sync.Once
		send := func(result textServicePickerResult) {
			once.Do(func() {
				results <- result
			})
		}
		confirmButton := widget.NewButton(p.textServiceActionLabel(operation), func() {
			fingerprint := lookup[keySelect.Selected]
			if fingerprint == "" || passphrase.Text == "" {
				return
			}
			secret := []byte(passphrase.Text)
			passphrase.SetText("")
			selection := textServiceSelection{
				Passphrases: map[string][]byte{
					fingerprint: secret,
				},
			}
			if operation == textServiceSign {
				selection.SignerFingerprint = fingerprint
				selection.HasSigner = true
			}
			send(textServicePickerResult{selection: selection, ok: true})
			picker.Hide()
		})
		updateConfirm := func() {
			if lookup[keySelect.Selected] == "" || passphrase.Text == "" {
				confirmButton.Disable()
			} else {
				confirmButton.Enable()
			}
		}
		keySelect.OnChanged = func(string) { updateConfirm() }
		passphrase.OnChanged = func(string) { updateConfirm() }
		updateConfirm()

		cancelButton := widget.NewButton(p.desktop.tr(textActionCancel), func() {
			passphrase.SetText("")
			send(textServicePickerResult{})
			picker.Hide()
		})
		form := widget.NewForm(
			widget.NewFormItem(p.textServiceKeyLabel(operation), keySelect),
			widget.NewFormItem(p.desktop.tr(textPassphrasePlaceholder), passphrase),
		)
		body := container.NewBorder(
			nil,
			container.NewHBox(layout.NewSpacer(), cancelButton, confirmButton),
			nil,
			nil,
			form,
		)
		picker = dialog.NewCustomWithoutButtons(p.textServiceActionLabel(operation), body, p.desktop.window)
		picker.SetOnClosed(func() {
			passphrase.SetText("")
			send(textServicePickerResult{})
		})
		picker.Resize(fyne.NewSize(520, 240))
		picker.Show()
	})
	result := <-results
	return result.selection, result.ok, result.err
}

func (p fyneTextServiceSelectionProvider) textServiceKeyOptions(keys []model.KeyInfo) ([]string, map[string]string) {
	labels := make([]string, 0, len(keys))
	lookup := make(map[string]string, len(keys))
	for _, key := range keys {
		label := fmt.Sprintf("%s · %s", key.PrimaryIdentity(), p.desktop.visibleKeyID(key))
		labels = append(labels, label)
		lookup[label] = key.Fingerprint
	}
	return labels, lookup
}

func (p fyneTextServiceSelectionProvider) textServiceActionLabel(operation textServiceOperation) string {
	switch operation {
	case textServiceDecrypt:
		return p.desktop.tr(textDecryptButton)
	case textServiceSign:
		return p.desktop.tr(textSignButton)
	default:
		return p.desktop.tr(textEncryptButton)
	}
}

func (p fyneTextServiceSelectionProvider) textServiceKeyLabel(operation textServiceOperation) string {
	if operation == textServiceSign {
		return p.desktop.tr(textSignSecretKey)
	}
	return p.desktop.tr(textKeyringFilterSecret)
}

func usableTextServiceRecipients(keys []model.KeyInfo) []model.KeyInfo {
	filtered := make([]model.KeyInfo, 0, len(keys))
	for _, key := range keys {
		if !key.CanEncrypt || key.Revoked || key.Expired {
			continue
		}
		filtered = append(filtered, key)
	}
	return filtered
}

func usableTextServicePrivateKeys(keys []model.KeyInfo) []model.KeyInfo {
	filtered := make([]model.KeyInfo, 0, len(keys))
	for _, key := range keys {
		if !key.IsPrivate || key.Revoked || key.Expired || !key.CanVerify {
			continue
		}
		filtered = append(filtered, key)
	}
	return filtered
}
