package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

const statusIdentitySeparator = " - "

func (d *Desktop) buildEncryptPage() fyne.CanvasObject {
	hasPendingFile := d.pendingFile != ""
	message := container.NewTabItemWithIcon(d.tr(textTabMessage), theme.MailComposeIcon(), d.buildEncryptText())
	file := container.NewTabItemWithIcon(d.tr(textTabFile), theme.FileIcon(), d.buildEncryptFile())
	tabs := d.buildWorkflowTabs(pageEncrypt, hasPendingFile, message, file)
	return container.NewBorder(pageHeader(d.tr(textNavEncrypt), d.tr(textEncryptSubtitle)), nil, nil, nil, tabs)
}

func (d *Desktop) buildDecryptPage() fyne.CanvasObject {
	hasPendingFile := d.pendingFile != ""
	message := container.NewTabItemWithIcon(d.tr(textTabMessage), theme.MailReplyIcon(), d.buildDecryptText())
	file := container.NewTabItemWithIcon(d.tr(textTabFile), theme.FileIcon(), d.buildDecryptFile())
	tabs := d.buildWorkflowTabs(pageDecrypt, hasPendingFile, message, file)
	return container.NewBorder(pageHeader(d.tr(textNavDecrypt), d.tr(textDecryptSubtitle)), nil, nil, nil, tabs)
}

func (d *Desktop) buildSignPage() fyne.CanvasObject {
	hasPendingFile := d.pendingFile != ""
	message := container.NewTabItemWithIcon(d.tr(textTabMessage), theme.DocumentCreateIcon(), d.buildSignText())
	file := container.NewTabItemWithIcon(d.tr(textTabFile), theme.FileIcon(), d.buildSignFile())
	tabs := d.buildWorkflowTabs(pageSign, hasPendingFile, message, file)
	return container.NewBorder(pageHeader(d.tr(textNavSign), d.tr(textSignSubtitle)), nil, nil, nil, tabs)
}

func (d *Desktop) buildVerifyPage() fyne.CanvasObject {
	hasPendingFile := d.pendingFile != ""
	message := container.NewTabItemWithIcon(d.tr(textTabMessage), theme.ConfirmIcon(), d.buildVerifyText())
	file := container.NewTabItemWithIcon(d.tr(textTabFile), theme.FileIcon(), d.buildVerifyFile())
	tabs := d.buildWorkflowTabs(pageVerify, hasPendingFile, message, file)
	return container.NewBorder(pageHeader(d.tr(textNavVerify), d.tr(textVerifySubtitle)), nil, nil, nil, tabs)
}

func (d *Desktop) recipientSelector() (*widget.CheckGroup, map[string]string) {
	labels := make([]string, 0)
	lookup := make(map[string]string)
	for _, key := range d.keys {
		if !key.CanEncrypt || key.Revoked || key.Expired {
			continue
		}
		label := fmt.Sprintf("%s · %s", key.PrimaryIdentity(), d.visibleKeyID(key))
		labels = append(labels, label)
		lookup[label] = key.Fingerprint
	}
	group := widget.NewCheckGroup(labels, nil)
	return group, lookup
}

func selectedFingerprints(group *widget.CheckGroup, lookup map[string]string) []string {
	result := make([]string, 0, len(group.Selected))
	for _, label := range group.Selected {
		if fingerprint := lookup[label]; fingerprint != "" {
			result = append(result, fingerprint)
		}
	}
	return result
}

func (d *Desktop) signerSelector() (*widget.Select, map[string]string) {
	noSignature := d.tr(textOperationNoSignature)
	options := []string{noSignature}
	lookup := map[string]string{noSignature: ""}
	for _, key := range d.keys {
		if !key.IsPrivate || key.Revoked || key.Expired || !key.CanVerify {
			continue
		}
		label := fmt.Sprintf("%s · %s", key.PrimaryIdentity(), d.visibleKeyID(key))
		options = append(options, label)
		lookup[label] = key.Fingerprint
	}
	selectWidget := widget.NewSelect(options, nil)
	selectWidget.SetSelected(options[0])
	return selectWidget, lookup
}

func (d *Desktop) privateKeySelector() (*widget.Select, map[string]string) {
	options := make([]string, 0)
	lookup := make(map[string]string)
	for _, key := range d.keys {
		if !key.IsPrivate || key.Revoked || key.Expired || !key.CanVerify {
			continue
		}
		label := fmt.Sprintf("%s · %s", key.PrimaryIdentity(), d.visibleKeyID(key))
		options = append(options, label)
		lookup[label] = key.Fingerprint
	}
	if len(options) == 0 {
		options = []string{"No secret keys available"}
		lookup[options[0]] = ""
	}
	selectWidget := widget.NewSelect(options, nil)
	selectWidget.SetSelected(options[0])
	return selectWidget, lookup
}

func (d *Desktop) visibleKeyID(key model.KeyInfo) string {
	if d.service.Settings().ShowFullKeyID {
		return key.KeyID
	}
	return key.ShortKeyID
}

func (d *Desktop) confirmRecipientTrust(fingerprints []string, proceed func()) {
	if proceed == nil {
		return
	}
	if !d.service.Settings().WarnOnUntrustedRecipient || len(fingerprints) == 0 {
		proceed()
		return
	}
	selected := make(map[string]struct{}, len(fingerprints))
	for _, fingerprint := range fingerprints {
		selected[fingerprint] = struct{}{}
	}
	var warnings []string
	for _, key := range d.keys {
		if _, ok := selected[key.Fingerprint]; !ok {
			continue
		}
		trusted := key.Metadata.Trust == model.TrustFull || key.Metadata.Trust == model.TrustUltimate
		if trusted && key.Metadata.Verified {
			continue
		}
		reasons := make([]string, 0, 2)
		if !key.Metadata.Verified {
			reasons = append(reasons, "fingerprint not verified")
		}
		if !trusted {
			reasons = append(reasons, "local trust: "+trustLabel(d.service.Settings().Language, key.Metadata.Trust))
		}
		warnings = append(warnings, fmt.Sprintf("- %s - %s", key.PrimaryIdentity(), strings.Join(reasons, "; ")))
	}
	if len(warnings) == 0 {
		proceed()
		return
	}
	message := "Review recipients before encrypting:\n\n" + strings.Join(warnings, "\n") + "\n\nContinue anyway?"
	dialog.ShowConfirm("Recipients without confirmed trust", message, func(ok bool) {
		if ok {
			proceed()
		}
	}, d.window)
}

func (d *Desktop) recipientPanel(group *widget.CheckGroup) fyne.CanvasObject {
	if len(group.Options) == 0 {
		return card(statusBadge(d.tr(textRecipientsNoKeys), false), muted(d.tr(textRecipientsImportFirst)))
	}
	scroll := container.NewVScroll(group)
	scroll.SetMinSize(fyne.NewSize(380, 150))
	return card(widget.NewLabel(d.tr(textRecipientsTitle)), scroll)
}

func textEditor(placeHolder string) *widget.Entry {
	entry := widget.NewMultiLineEntry()
	entry.SetPlaceHolder(placeHolder)
	entry.Wrapping = fyne.TextWrapWord
	entry.SetMinRowsVisible(9)
	return entry
}

func (d *Desktop) outputActions(output *widget.Entry, defaultName string, mode os.FileMode) fyne.CanvasObject {
	copyButton := widget.NewButtonWithIcon(d.tr(textOperationCopy), theme.ContentCopyIcon(), func() {
		d.window.Clipboard().SetContent(output.Text)
	})
	saveButton := widget.NewButtonWithIcon(d.tr(textOperationSave), theme.DocumentSaveIcon(), func() {
		saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			if writer == nil {
				return
			}
			if err := writeURI(writer, []byte(output.Text), mode); err != nil {
				dialog.ShowError(err, d.window)
			}
		}, d.window)
		saveDialog.SetFileName(defaultName)
		saveDialog.Show()
	})
	return container.NewHBox(copyButton, saveButton)
}

func (d *Desktop) buildEncryptText() fyne.CanvasObject {
	recipients, recipientLookup := d.recipientSelector()
	signer, signerLookup := d.signerSelector()
	bindCheckGroupFingerprints(recipients, recipientLookup, &d.workflow.Encrypt.TextRecipientKeys)
	bindSelectFingerprint(signer, signerLookup, &d.workflow.Encrypt.TextSignerKey)
	symmetric := widget.NewCheck(d.tr(textEncryptPasswordMode), nil)
	password := d.newSensitivePasswordEntry()
	password.SetPlaceHolder(d.tr(textEncryptMessagePassword))
	password.Disable()
	bindCheckValue(symmetric, &d.workflow.Encrypt.TextUsePassword, func(checked bool) {
		if checked {
			password.Enable()
			recipients.Disable()
		} else {
			password.Disable()
			recipients.Enable()
		}
	})
	armor := widget.NewCheck(d.tr(textEncryptTextArmor), nil)
	armor.SetChecked(true)
	armor.Disable()
	compress := widget.NewCheck(d.tr(textEncryptCompress), nil)
	bindCheckValue(compress, &d.workflow.Encrypt.TextCompress, nil)
	input := textEditor(d.tr(textEncryptPlaintext))
	bindEntryText(input, &d.workflow.Encrypt.TextInput)
	output := textEditor(d.tr(textEncryptOutput))
	bindEntryText(output, &d.workflow.Encrypt.TextOutput)
	output.Disable()

	var encrypted []byte
	encryptButton := widget.NewButtonWithIcon(d.tr(textEncryptButton), theme.LoginIcon(), func() {
		req := model.EncryptRequest{
			Plaintext:             []byte(input.Text),
			RecipientFingerprints: selectedFingerprints(recipients, recipientLookup),
			SignerFingerprint:     signerLookup[signer.Selected],
			Armor:                 armor.Checked,
			Compress:              compress.Checked,
			UTF8:                  true,
		}
		if symmetric.Checked {
			req.RecipientFingerprints = nil
			req.Password = []byte(password.Text)
		}
		start := func() {
			d.runPassphraseAware(d.tr(textEncryptRunning), func(fingerprint string, passphrase []byte) error {
				if fingerprint == req.SignerFingerprint {
					req.SignerPassphrase = passphrase
				}
				var err error
				encrypted, err = d.service.Encrypt(req)
				return err
			}, func() {
				output.Enable()
				output.SetText(string(encrypted))
				output.Disable()
				d.setStatus(d.tr(textEncryptDone))
			})
		}
		if symmetric.Checked {
			start()
		} else {
			d.confirmRecipientTrust(req.RecipientFingerprints, start)
		}
	})
	encryptButton.Importance = widget.HighImportance

	left := container.NewVBox(
		d.recipientPanel(recipients),
		card(symmetric, password),
		card(widget.NewForm(widget.NewFormItem(d.tr(textEncryptSignWith), signer)), armor, compress),
	)
	right := container.NewVBox(
		section(d.tr(textOperationInput), input),
		container.NewHBox(encryptButton),
		section(d.tr(textOperationOutput), d.outputActions(output, "message.asc", 0o644), output),
	)
	split := container.NewHSplit(container.NewVScroll(container.NewPadded(left)), container.NewVScroll(container.NewPadded(right)))
	split.Offset = 0.35
	return split
}

func (d *Desktop) buildEncryptFile() fyne.CanvasObject {
	recipients, recipientLookup := d.recipientSelector()
	signer, signerLookup := d.signerSelector()
	bindCheckGroupFingerprints(recipients, recipientLookup, &d.workflow.Encrypt.FileRecipientKeys)
	bindSelectFingerprint(signer, signerLookup, &d.workflow.Encrypt.FileSignerKey)
	inputPath := widget.NewEntry()
	outputPath := widget.NewEntry()
	if d.pendingFile != "" {
		d.workflow.Encrypt.FileInputPath = d.pendingFile
		d.workflow.Encrypt.FileOutputPath = ""
		if len(d.workflow.Encrypt.FileInputPaths) == 0 || !containsPath(d.workflow.Encrypt.FileInputPaths, d.pendingFile) {
			d.workflow.Encrypt.FileInputPaths = []string{d.pendingFile}
		}
		d.pendingFile = ""
	}
	batchFiles := encryptBatchFiles(d.workflow.Encrypt.FileInputPaths)
	isBatch := len(batchFiles) > 1
	bindEntryText(inputPath, &d.workflow.Encrypt.FileInputPath)
	bindEntryText(outputPath, &d.workflow.Encrypt.FileOutputPath)
	armor := widget.NewCheck(d.tr(textEncryptFileArmor), nil)
	compress := widget.NewCheck(d.tr(textEncryptFileCompress), nil)
	bindCheckValue(compress, &d.workflow.Encrypt.FileCompress, nil)
	symmetric := widget.NewCheck(d.tr(textEncryptFilePasswordMode), nil)
	password := d.newSensitivePasswordEntry()
	password.Disable()
	bindCheckValue(symmetric, &d.workflow.Encrypt.FileUsePassword, func(checked bool) {
		if checked {
			password.Enable()
			recipients.Disable()
		} else {
			password.Disable()
			recipients.Enable()
		}
	})
	updateOutput := func() {
		if strings.TrimSpace(inputPath.Text) == "" {
			return
		}
		outputPath.SetText(inputPath.Text + extensionForEncrypted(armor.Checked))
	}
	inputPath.OnChanged = func(string) {
		d.workflow.Encrypt.FileInputPath = inputPath.Text
		if !isBatch {
			d.workflow.Encrypt.FileInputPaths = []string{inputPath.Text}
		}
		if strings.TrimSpace(outputPath.Text) == "" {
			updateOutput()
		}
	}
	bindCheckValue(armor, &d.workflow.Encrypt.FileArmor, func(bool) { updateOutput() })
	if inputPath.Text != "" && strings.TrimSpace(outputPath.Text) == "" {
		updateOutput()
	}
	inputRow := filePickerRow(d.window, inputPath, false, "", d.tr(textFilePickerChoose))
	outputRow := filePickerRow(d.window, outputPath, true, "encrypted.gpg", d.tr(textFilePickerChoose))
	buttonLabel := d.tr(textEncryptFileButton)
	if isBatch {
		buttonLabel = d.tr(textEncryptBatchButton)
	}
	button := widget.NewButtonWithIcon(buttonLabel, theme.LoginIcon(), func() {
		inputFile := inputPath.Text
		outputFile := outputPath.Text
		inputFiles := []string{inputFile}
		if isBatch {
			inputFiles = batchFiles
		}
		req := model.EncryptRequest{
			RecipientFingerprints: selectedFingerprints(recipients, recipientLookup),
			SignerFingerprint:     signerLookup[signer.Selected],
			Armor:                 armor.Checked,
			Compress:              compress.Checked,
		}
		if symmetric.Checked {
			req.RecipientFingerprints = nil
			req.Password = []byte(password.Text)
		}
		var outputFiles []string
		start := func() {
			d.runPassphraseAwareCancelable(d.tr(textEncryptFileRunning), func(ctx context.Context, fingerprint string, passphrase []byte) error {
				if fingerprint == req.SignerFingerprint {
					req.SignerPassphrase = passphrase
				}
				if len(inputFiles) > 1 {
					outputFiles = make([]string, 0, len(inputFiles))
					for _, input := range inputFiles {
						output := input + extensionForEncrypted(armor.Checked)
						if err := d.service.EncryptFile(ctx, input, output, req); err != nil {
							return err
						}
						outputFiles = append(outputFiles, output)
					}
					return nil
				}
				return d.service.EncryptFile(ctx, inputFile, outputFile, req)
			}, func() {
				if len(outputFiles) > 1 {
					d.setOutputStatus(fmt.Sprintf(d.tr(textEncryptBatchDone), len(outputFiles)), outputFiles[len(outputFiles)-1])
					return
				}
				d.setOutputStatus(d.tr(textEncryptFileDone)+outputFile, outputFile)
			})
		}
		if symmetric.Checked {
			start()
		} else {
			d.confirmRecipientTrust(req.RecipientFingerprints, start)
		}
	})
	button.Importance = widget.HighImportance
	formItems := []*widget.FormItem{widget.NewFormItem(d.tr(textOperationFile), inputRow)}
	if !isBatch {
		formItems = append(formItems, widget.NewFormItem(d.tr(textOperationDestination), outputRow))
	}
	contentItems := []fyne.CanvasObject{
		card(widget.NewForm(formItems...)),
	}
	if isBatch {
		contentItems = append(contentItems, section(d.tr(textEncryptBatchFiles), batchFileLabels(batchFiles, d.tr(textEncryptBatchDestination))...))
	}
	contentItems = append(contentItems,
		d.recipientPanel(recipients),
		card(symmetric, password),
		card(widget.NewForm(widget.NewFormItem(d.tr(textEncryptSignWith), signer)), armor, compress),
		button,
	)
	content := container.NewVBox(contentItems...)
	return container.NewVScroll(container.NewPadded(content))
}

func encryptBatchFiles(paths []string) []string {
	result := make([]string, 0, len(paths))
	seen := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		cleaned := filepath.Clean(strings.TrimSpace(path))
		if cleaned == "." {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		result = append(result, cleaned)
	}
	return result
}

func containsPath(paths []string, path string) bool {
	target := filepath.Clean(strings.TrimSpace(path))
	for _, candidate := range paths {
		if filepath.Clean(strings.TrimSpace(candidate)) == target {
			return true
		}
	}
	return false
}

func batchFileLabels(paths []string, destinationNote string) []fyne.CanvasObject {
	labels := make([]fyne.CanvasObject, 0, len(paths)+1)
	labels = append(labels, muted(destinationNote))
	for _, path := range paths {
		labels = append(labels, widget.NewLabel(filepath.Base(path)))
	}
	return labels
}

func (d *Desktop) buildDecryptText() fyne.CanvasObject {
	input := textEditor(d.tr(textDecryptInputHelp))
	bindEntryText(input, &d.workflow.Decrypt.TextInput)
	password := d.newSensitivePasswordEntry()
	password.SetPlaceHolder(d.tr(textDecryptPasswordHelp))
	output := textEditor(d.tr(textDecryptOutput))
	bindEntryText(output, &d.workflow.Decrypt.TextOutput)
	output.Disable()
	verification := container.NewMax(muted(d.tr(textOperationNoVerification)))
	var decrypted model.DecryptResult
	button := widget.NewButtonWithIcon(d.tr(textDecryptButton), theme.LogoutIcon(), func() {
		ciphertext := []byte(input.Text)
		symmetricPassword := []byte(password.Text)
		passphrases := make(map[string][]byte)
		d.runPassphraseAware(d.tr(textDecryptRunning), func(fingerprint string, passphrase []byte) error {
			if fingerprint != "" {
				passphrases[fingerprint] = passphrase
			}
			var err error
			decrypted, err = d.service.Decrypt(model.DecryptRequest{
				Ciphertext:  ciphertext,
				Passphrases: passphrases,
				Password:    symmetricPassword,
				UTF8:        true,
			})
			return err
		}, func() {
			output.Enable()
			output.SetText(string(decrypted.Plaintext))
			output.Disable()
			verification.Objects = []fyne.CanvasObject{d.decryptSignatureStatus(decrypted)}
			verification.Refresh()
			d.setStatus(d.tr(textDecryptDone))
		})
	})
	button.Importance = widget.HighImportance
	content := container.NewVBox(
		section(d.tr(textDecryptPGPMessage), input),
		card(widget.NewForm(widget.NewFormItem(d.tr(textDecryptPassword), password))),
		button,
		section(d.tr(textOperationResult), verification, d.outputActions(output, "decrypted.txt", 0o600), output),
	)
	return container.NewVScroll(container.NewPadded(content))
}

func (d *Desktop) decryptSignatureStatus(result model.DecryptResult) fyne.CanvasObject {
	if !result.SignaturePresent {
		return statusBadge(d.tr(textDecryptNoSignature), false)
	}
	if result.SignatureValid {
		text := d.tr(textSignatureValid)
		if result.SignerKeyID != "" {
			text += " · " + result.SignerKeyID
		}
		return statusBadge(text, true)
	}
	return statusBadge(d.tr(textSignatureNotValidated)+result.SignatureError, false)
}

func (d *Desktop) buildDecryptFile() fyne.CanvasObject {
	inputPath := widget.NewEntry()
	outputPath := widget.NewEntry()
	if d.pendingFile != "" {
		d.workflow.Decrypt.FileInputPath = d.pendingFile
		d.workflow.Decrypt.FileOutputPath = suggestedDecryptedPath(d.pendingFile)
		if len(d.workflow.Decrypt.FileInputPaths) == 0 || !containsPath(d.workflow.Decrypt.FileInputPaths, d.pendingFile) {
			d.workflow.Decrypt.FileInputPaths = []string{d.pendingFile}
		}
		d.pendingFile = ""
	}
	batchFiles := decryptBatchFiles(d.workflow.Decrypt.FileInputPaths)
	isBatch := len(batchFiles) > 1
	bindEntryText(inputPath, &d.workflow.Decrypt.FileInputPath)
	bindEntryText(outputPath, &d.workflow.Decrypt.FileOutputPath)
	inputPath.OnChanged = func(value string) {
		d.workflow.Decrypt.FileInputPath = value
		if !isBatch {
			d.workflow.Decrypt.FileInputPaths = []string{value}
		}
		if strings.TrimSpace(outputPath.Text) == "" {
			outputPath.SetText(suggestedDecryptedPath(value))
		}
	}
	password := d.newSensitivePasswordEntry()
	password.SetPlaceHolder(d.tr(textDecryptFilePasswordHelp))
	status := container.NewMax(muted(d.tr(textDecryptFileVerifyHint)))
	var decrypted model.DecryptResult
	buttonLabel := d.tr(textDecryptFileButton)
	if isBatch {
		buttonLabel = d.tr(textDecryptBatchButton)
	}
	button := widget.NewButtonWithIcon(buttonLabel, theme.LogoutIcon(), func() {
		inputFile := inputPath.Text
		outputFile := outputPath.Text
		inputFiles := []string{inputFile}
		if isBatch {
			inputFiles = batchFiles
		}
		symmetricPassword := []byte(password.Text)
		passphrases := make(map[string][]byte)
		var outputFiles []string
		d.runPassphraseAwareCancelable(d.tr(textDecryptFileRunning), func(ctx context.Context, fingerprint string, passphrase []byte) error {
			if fingerprint != "" {
				passphrases[fingerprint] = passphrase
			}
			req := model.DecryptRequest{
				Passphrases: passphrases,
				Password:    symmetricPassword,
			}
			if len(inputFiles) > 1 {
				outputFiles = make([]string, 0, len(inputFiles))
				for _, input := range inputFiles {
					output := suggestedDecryptedPath(input)
					var err error
					decrypted, err = d.service.DecryptFile(ctx, input, output, req)
					if err != nil {
						return err
					}
					outputFiles = append(outputFiles, output)
				}
				return nil
			}
			var err error
			decrypted, err = d.service.DecryptFile(ctx, inputFile, outputFile, req)
			return err
		}, func() {
			status.Objects = []fyne.CanvasObject{d.decryptSignatureStatus(decrypted)}
			status.Refresh()
			if len(outputFiles) > 1 {
				d.setOutputStatus(fmt.Sprintf(d.tr(textDecryptBatchDone), len(outputFiles)), outputFiles[len(outputFiles)-1])
				return
			}
			d.setOutputStatus(d.tr(textDecryptFileDone)+outputFile, outputFile)
		})
	})
	button.Importance = widget.HighImportance
	formItems := []*widget.FormItem{
		widget.NewFormItem(d.tr(textDecryptFilePGP), filePickerRow(d.window, inputPath, false, "", d.tr(textFilePickerChoose))),
	}
	if !isBatch {
		formItems = append(formItems, widget.NewFormItem(d.tr(textOperationDestination), filePickerRow(d.window, outputPath, true, "decrypted.bin", d.tr(textFilePickerChoose))))
	}
	formItems = append(formItems, widget.NewFormItem(d.tr(textDecryptFilePassword), password))
	contentItems := []fyne.CanvasObject{
		card(widget.NewForm(formItems...)),
	}
	if isBatch {
		contentItems = append(contentItems, section(d.tr(textDecryptBatchFiles), batchFileLabels(batchFiles, d.tr(textDecryptBatchDestination))...))
	}
	contentItems = append(contentItems,
		status,
		button,
	)
	content := container.NewVBox(contentItems...)
	return container.NewVScroll(container.NewPadded(content))
}

func decryptBatchFiles(paths []string) []string {
	return encryptBatchFiles(paths)
}

func (d *Desktop) signatureModeSelect() (*widget.Select, map[string]model.SignatureMode) {
	lookup := map[string]model.SignatureMode{
		d.tr(textSignatureDetached):  model.SignatureDetached,
		d.tr(textSignatureInline):    model.SignatureInline,
		d.tr(textSignatureCleartext): model.SignatureCleartext,
	}
	selectWidget := widget.NewSelect([]string{
		d.tr(textSignatureDetached),
		d.tr(textSignatureInline),
		d.tr(textSignatureCleartext),
	}, nil)
	selectWidget.SetSelected(d.tr(textSignatureDetached))
	return selectWidget, lookup
}

func (d *Desktop) buildSignText() fyne.CanvasObject {
	signer, signerLookup := d.privateKeySelector()
	mode, modeLookup := d.signatureModeSelect()
	bindSelectFingerprint(signer, signerLookup, &d.workflow.Sign.TextSignerKey)
	bindSignatureMode(mode, modeLookup, &d.workflow.Sign.TextMode, nil)
	armor := widget.NewCheck(d.tr(textEncryptTextArmor), nil)
	armor.SetChecked(true)
	armor.Disable()
	input := textEditor(d.tr(textSignInputHelp))
	bindEntryText(input, &d.workflow.Sign.TextInput)
	output := textEditor(d.tr(textSignOutputHelp))
	bindEntryText(output, &d.workflow.Sign.TextOutput)
	output.Disable()
	var signature []byte
	button := widget.NewButtonWithIcon(d.tr(textSignButton), theme.DocumentCreateIcon(), func() {
		fingerprint := signerLookup[signer.Selected]
		if fingerprint == "" {
			dialog.ShowError(model.ErrNoPrivateKey, d.window)
			return
		}
		req := model.SignRequest{
			Data:              []byte(input.Text),
			SignerFingerprint: fingerprint,
			Mode:              modeLookup[mode.Selected],
			Armor:             armor.Checked,
			UTF8:              true,
		}
		d.runPassphraseAware(d.tr(textSignRunning), func(requiredFingerprint string, passphrase []byte) error {
			if requiredFingerprint == fingerprint {
				req.Passphrase = passphrase
			}
			var err error
			signature, err = d.service.Sign(req)
			return err
		}, func() {
			output.Enable()
			output.SetText(string(signature))
			output.Disable()
			d.setStatus(d.tr(textSignDone))
		})
	})
	button.Importance = widget.HighImportance
	content := container.NewVBox(
		card(widget.NewForm(
			widget.NewFormItem(d.tr(textSignSecretKey), signer),
			widget.NewFormItem(d.tr(textOperationFormat), mode),
		), armor),
		section(d.tr(textSignContent), input),
		button,
		section(d.tr(textSignSignature), d.outputActions(output, "signature.asc", 0o644), output),
	)
	return container.NewVScroll(container.NewPadded(content))
}

func (d *Desktop) buildSignFile() fyne.CanvasObject {
	signer, signerLookup := d.privateKeySelector()
	mode, modeLookup := d.signatureModeSelect()
	bindSelectFingerprint(signer, signerLookup, &d.workflow.Sign.FileSignerKey)
	armor := widget.NewCheck(d.tr(textSignFileArmor), nil)
	inputPath := widget.NewEntry()
	outputPath := widget.NewEntry()
	if d.pendingFile != "" {
		d.workflow.Sign.FileInputPath = d.pendingFile
		d.workflow.Sign.FileOutputPath = ""
		d.pendingFile = ""
	}
	bindEntryText(inputPath, &d.workflow.Sign.FileInputPath)
	bindEntryText(outputPath, &d.workflow.Sign.FileOutputPath)
	updateOutput := func() {
		if inputPath.Text == "" {
			return
		}
		suffix := ".sig"
		if armor.Checked {
			suffix = ".asc"
		}
		if modeLookup[mode.Selected] == model.SignatureInline {
			suffix = ".signed.pgp"
		} else if modeLookup[mode.Selected] == model.SignatureCleartext {
			suffix = ".signed.asc"
		}
		outputPath.SetText(inputPath.Text + suffix)
	}
	inputPath.OnChanged = func(string) {
		d.workflow.Sign.FileInputPath = inputPath.Text
		if outputPath.Text == "" {
			updateOutput()
		}
	}
	bindSignatureMode(mode, modeLookup, &d.workflow.Sign.FileMode, func(string) { updateOutput() })
	bindCheckValue(armor, &d.workflow.Sign.FileArmor, func(bool) { updateOutput() })
	if inputPath.Text != "" && strings.TrimSpace(outputPath.Text) == "" {
		updateOutput()
	}
	button := widget.NewButtonWithIcon(d.tr(textSignFileButton), theme.DocumentCreateIcon(), func() {
		fingerprint := signerLookup[signer.Selected]
		if fingerprint == "" {
			dialog.ShowError(model.ErrNoPrivateKey, d.window)
			return
		}
		inputFile := inputPath.Text
		outputFile := outputPath.Text
		req := model.SignRequest{
			SignerFingerprint: fingerprint,
			Mode:              modeLookup[mode.Selected],
			Armor:             armor.Checked,
		}
		d.runPassphraseAwareCancelable(d.tr(textSignFileRunning), func(ctx context.Context, requiredFingerprint string, passphrase []byte) error {
			if requiredFingerprint == fingerprint {
				req.Passphrase = passphrase
			}
			return d.service.SignFile(ctx, inputFile, outputFile, req)
		}, func() { d.setOutputStatus(d.tr(textSignFileDone)+outputFile, outputFile) })
	})
	button.Importance = widget.HighImportance
	content := container.NewVBox(
		card(widget.NewForm(
			widget.NewFormItem(d.tr(textOperationFile), filePickerRow(d.window, inputPath, false, "", d.tr(textFilePickerChoose))),
			widget.NewFormItem(d.tr(textOperationDestination), filePickerRow(d.window, outputPath, true, "signature.asc", d.tr(textFilePickerChoose))),
			widget.NewFormItem(d.tr(textSignSecretKey), signer),
			widget.NewFormItem(d.tr(textOperationFormat), mode),
		), armor),
		button,
	)
	return container.NewVScroll(container.NewPadded(content))
}

func (d *Desktop) buildVerifyText() fyne.CanvasObject {
	mode, modeLookup := d.signatureModeSelect()
	data := textEditor(d.tr(textVerifyDataHelp))
	bindEntryText(data, &d.workflow.Verify.DataText)
	signature := textEditor(d.tr(textVerifySignatureHelp))
	bindEntryText(signature, &d.workflow.Verify.SignatureText)
	output := textEditor(d.tr(textVerifyRecoveredOutput))
	bindEntryText(output, &d.workflow.Verify.TextOutput)
	output.Disable()
	status := container.NewMax(muted(d.tr(textOperationNoVerification)))
	bindSignatureMode(mode, modeLookup, &d.workflow.Verify.TextMode, func(value string) {
		if modeLookup[value] == model.SignatureDetached {
			data.Enable()
		} else {
			data.Disable()
		}
	})
	var verified model.VerifyResult
	button := widget.NewButtonWithIcon(d.tr(textVerifyButton), theme.ConfirmIcon(), func() {
		req := model.VerifyRequest{
			Data:      []byte(data.Text),
			Signature: []byte(signature.Text),
			Mode:      modeLookup[mode.Selected],
			UTF8:      true,
		}
		d.runAsync(d.tr(textVerifyRunning), func() error {
			var err error
			verified, err = d.service.Verify(req)
			return err
		}, func() {
			status.Objects = []fyne.CanvasObject{d.verifyStatus(verified)}
			status.Refresh()
			output.Enable()
			output.SetText(string(verified.Data))
			output.Disable()
			if verified.Valid {
				d.setStatus(d.tr(textSignatureValid))
			} else {
				d.setStatus(d.tr(textVerifyInvalid))
			}
		})
	})
	button.Importance = widget.HighImportance
	content := container.NewVBox(
		card(widget.NewForm(widget.NewFormItem(d.tr(textOperationFormat), mode))),
		section(d.tr(textVerifyOriginalMessage), data),
		section(d.tr(textVerifySignatureSection), signature),
		button,
		section(d.tr(textOperationResult), status, d.outputActions(output, "verified.txt", 0o644), output),
	)
	return container.NewVScroll(container.NewPadded(content))
}

func (d *Desktop) verifyStatus(result model.VerifyResult) fyne.CanvasObject {
	if result.Valid {
		identity := strings.TrimSpace(result.SignerName + " <" + result.SignerEmail + ">")
		if identity == "<>" || identity == "" {
			identity = result.SignerKeyID
		}
		return statusBadge(strings.Join([]string{d.tr(textSignatureValid), identity}, statusIdentitySeparator), true)
	}
	message := result.SignatureErr
	if message == "" {
		message = d.tr(textVerifyInvalidMissingKey)
	}
	return statusBadge(message, false)
}

func (d *Desktop) buildVerifyFile() fyne.CanvasObject {
	mode, modeLookup := d.signatureModeSelect()
	dataPath := widget.NewEntry()
	signaturePath := widget.NewEntry()
	outputPath := widget.NewEntry()
	if d.pendingFile != "" {
		lower := strings.ToLower(d.pendingFile)
		if strings.HasSuffix(lower, ".sig") || strings.HasSuffix(lower, ".asc") || strings.HasSuffix(lower, ".pgp") {
			d.workflow.Verify.FileSignaturePath = d.pendingFile
		} else {
			d.workflow.Verify.FileDataPath = d.pendingFile
		}
		d.pendingFile = ""
	}
	bindEntryText(dataPath, &d.workflow.Verify.FileDataPath)
	bindEntryText(signaturePath, &d.workflow.Verify.FileSignaturePath)
	bindEntryText(outputPath, &d.workflow.Verify.FileOutputPath)
	status := container.NewMax(muted(d.tr(textOperationNoVerification)))
	bindSignatureMode(mode, modeLookup, &d.workflow.Verify.FileMode, func(value string) {
		if modeLookup[value] == model.SignatureDetached {
			dataPath.Enable()
		} else {
			dataPath.Disable()
		}
	})
	var verified model.VerifyResult
	button := widget.NewButtonWithIcon(d.tr(textVerifyFileButton), theme.ConfirmIcon(), func() {
		dataFile := dataPath.Text
		signatureFile := signaturePath.Text
		outputFile := outputPath.Text
		req := model.VerifyRequest{Mode: modeLookup[mode.Selected]}
		d.runCancelable(d.tr(textVerifyFileRunning), func(ctx context.Context) error {
			var err error
			verified, err = d.service.VerifyFile(ctx, dataFile, signatureFile, outputFile, req)
			return err
		}, func() {
			status.Objects = []fyne.CanvasObject{d.verifyStatus(verified)}
			status.Refresh()
			if verified.Valid {
				if strings.TrimSpace(outputFile) != "" {
					d.setOutputStatus(d.tr(textVerifyFileValidOutput)+outputFile, outputFile)
				} else {
					d.setStatus(d.tr(textSignatureValid))
				}
			} else {
				d.setStatus(d.tr(textVerifyFileInvalid))
			}
		})
	})
	button.Importance = widget.HighImportance
	content := container.NewVBox(
		card(widget.NewForm(
			widget.NewFormItem(d.tr(textOperationFormat), mode),
			widget.NewFormItem(d.tr(textVerifyFileOriginalData), filePickerRow(d.window, dataPath, false, "", d.tr(textFilePickerChoose))),
			widget.NewFormItem(d.tr(textVerifyFileSignature), filePickerRow(d.window, signaturePath, false, "", d.tr(textFilePickerChoose))),
			widget.NewFormItem(d.tr(textVerifyFileOutput), filePickerRow(d.window, outputPath, true, "verified.bin", d.tr(textFilePickerChoose))),
		)),
		status,
		button,
	)
	return container.NewVScroll(container.NewPadded(content))
}
